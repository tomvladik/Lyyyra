package app

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"time"
)

func toLocalFilePath(parsedURL *url.URL) (string, error) {
	if parsedURL == nil {
		return "", fmt.Errorf("nil URL")
	}

	pathValue := parsedURL.Path
	if parsedURL.Host != "" && parsedURL.Host != "localhost" {
		pathValue = "//" + parsedURL.Host + parsedURL.Path
	}

	unescapedPath, err := url.PathUnescape(pathValue)
	if err != nil {
		return "", err
	}

	if len(unescapedPath) >= 4 && unescapedPath[0] == '/' && unescapedPath[2] == ':' {
		driveLetter := unescapedPath[1]
		if (driveLetter >= 'a' && driveLetter <= 'z') || (driveLetter >= 'A' && driveLetter <= 'Z') {
			unescapedPath = unescapedPath[1:]
		}
	}

	return filepath.FromSlash(unescapedPath), nil
}

func (a *App) downloadFile(fileUrl, fileName string) (string, error) {
	// Create or truncate the file in the app directory
	fullPath := filepath.Join(a.appDir, fileName)
	if err := os.MkdirAll(filepath.Dir(fullPath), os.ModePerm); err != nil {
		return "", err
	}
	destFile, err := os.Create(fullPath)
	if err != nil {
		return "", err
	}
	defer destFile.Close()

	parsedURL, err := url.Parse(fileUrl)
	if err != nil {
		return "", err
	}

	if parsedURL.Scheme == "file" {
		sourcePath, err := toLocalFilePath(parsedURL)
		if err != nil {
			return "", err
		}
		sourceFile, err := os.Open(sourcePath)
		if err != nil {
			return "", err
		}
		defer sourceFile.Close()
		_, err = io.Copy(destFile, sourceFile)
		if err != nil {
			return "", err
		}
	} else {
		requestCtx := a.ctx
		if requestCtx == nil {
			requestCtx = context.Background()
		}

		downloadCtx, cancel := context.WithTimeout(requestCtx, 2*time.Minute)
		defer cancel()

		req, err := http.NewRequestWithContext(downloadCtx, http.MethodGet, fileUrl, nil)
		if err != nil {
			return "", err
		}

		response, err := http.DefaultClient.Do(req)
		if err != nil {
			return "", err
		}
		defer response.Body.Close()

		// Check if the request was successful (status code 200)
		if response.StatusCode != http.StatusOK {
			return "", fmt.Errorf("HTTP request failed with status %d", response.StatusCode)
		}

		// Copy the content from the response body to the file
		_, err = io.Copy(destFile, response.Body)
		if err != nil {
			return "", err
		}
	}
	slog.Info("Downloaded file", "fileUrl", fileUrl, "fullPath", fullPath)
	return fullPath, nil
}

func (a *App) downloadParts() {
	// Iterate over the nodes and fill the slice
	for i, node := range a.pdfFiles.Items {

		downloadUrl := fmt.Sprintf("%s://%s/%s", a.pdfFiles.UrlScheme, a.pdfFiles.Domain, node.Href)
		localFileName := fmt.Sprintf("%s.PDF", node.Title)
		fullFilePtah, err := a.downloadFile(downloadUrl, localFileName)
		if err != nil {
			slog.Error(err.Error())
		}
		slog.Info("Downloaded to " + fullFilePtah)
		a.pdfFiles.Items[i].LocalFileName = localFileName
		//parsePdf(fullFilePtah)
	}

}

func (a *App) downloadSupplementalPDFs() error {
	if len(SupplementalPDFs) == 0 || a.testRun {
		return nil
	}

	storageDir := a.pdfDir
	if storageDir == "" {
		storageDir = filepath.Join(a.appDir, "PdfSources")
	}

	if err := os.MkdirAll(storageDir, os.ModePerm); err != nil {
		return err
	}

	for _, pdf := range SupplementalPDFs {
		fileName := pdf.FileName
		if fileName == "" {
			fileName = path.Base(pdf.URL)
		}

		targetPath := filepath.Join(storageDir, fileName)
		if _, err := os.Stat(targetPath); err == nil {
			slog.Info("Supplemental PDF already present", "file", targetPath)
			continue
		}

		relativePath, err := filepath.Rel(a.appDir, targetPath)
		if err != nil {
			relativePath = fileName
		}

		if _, err := a.downloadFile(pdf.URL, relativePath); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) startSupplementalDownload() <-chan error {
	if a.readStatus().WebResourcesReady || len(SupplementalPDFs) == 0 {
		return nil
	}

	a.supplementalMu.Lock()
	defer a.supplementalMu.Unlock()
	if a.supplementalErrCh != nil {
		return a.supplementalErrCh
	}

	ch := make(chan error, 1)
	a.supplementalErrCh = ch

	go func() {
		err := a.downloadSupplementalPDFs()
		ch <- err
		close(ch)

		a.supplementalMu.Lock()
		a.supplementalErrCh = nil
		a.supplementalMu.Unlock()
	}()

	return ch
}

func (a *App) ensureBackgroundSupplementalDownload() {
	if a.testRun {
		return
	}
	ch := a.startSupplementalDownload()
	if ch == nil {
		return
	}

	go func() {
		if err := <-ch; err != nil {
			slog.Warn("Background supplemental PDF download failed", "error", err)
			return
		}
		a.withStatus(func(s *AppStatus) { s.WebResourcesReady = true })
		a.saveStatus()
	}()
}

func (a *App) DownloadSongBase() error {
	if err := os.MkdirAll(a.songBookDir, os.ModePerm); err != nil {
		return err
	}
	a.updateProgressKey("progress.downloadingXml", 0, 0, 0)

	fileName, err := a.downloadFile(a.xmlUrl, "Songs.zip")
	if err != nil {
		slog.Error(err.Error())
		return err
	}
	a.updateProgressKey("progress.extractingFiles", 50, 0, 0)

	ezDir := filepath.Join(a.songBookDir, "EZ")
	if err := os.MkdirAll(ezDir, os.ModePerm); err != nil {
		slog.Error("Failed to create EZ directory", "dir", ezDir, "error", err)
		return err
	}

	if err := unzip(fileName, ezDir); err != nil {
		slog.Error("Failed to unzip EZ song base", "error", err)
		return err
	}

	if err := os.Remove(fileName); err != nil {
		slog.Error("Failed to remove file", "path", fileName, "error", err)
	}
	return nil
}

func (a *App) DownloadKK() error {
	if err := os.MkdirAll(a.songBookDir, os.ModePerm); err != nil {
		return err
	}

	a.updateProgressKey("progress.downloadingKkXml", 0, 0, 0)

	fileName, err := a.downloadFile(XMLUrl_KK, "SongsKK.zip")
	if err != nil {
		slog.Error(err.Error())
		return err
	}
	defer func() {
		err := os.Remove(fileName)
		if err != nil {
			slog.Error(err.Error())
		}
	}()
	a.updateProgressKey("progress.extractingKkFiles", 50, 0, 0)

	kkDir := filepath.Join(a.songBookDir, "KK")
	if err := os.MkdirAll(kkDir, os.ModePerm); err != nil {
		slog.Error("Failed to create KK directory", "dir", kkDir, "error", err)
		return err
	}

	if err := unzip(fileName, kkDir); err != nil {
		slog.Error("Failed to unzip KK song base", "error", err)
		return err
	}

	return nil
}

func (a *App) DownloadInternal() error {

	slog.Info(fmt.Sprintf("Processing from %s://%s", a.pdfFiles.UrlScheme, a.pdfFiles.Domain))

	if err := os.MkdirAll(a.appDir, os.ModePerm); err != nil {
		return err
	}

	fileName, err := a.downloadFile(a.pdfFiles.Url, "INDEX")
	if err != nil {
		slog.Error(err.Error())
		return err
	}

	a.pdfFiles.Items = a.parseHtml(fileName)
	if !a.testRun {
		a.downloadParts()
	}

	a.serializeToYaml("data.yaml", a.pdfFiles)
	return nil
}

func (a *App) DownloadEz() error {

	var err error
	// Set progress flag at the start
	a.startProgressKey("progress.startingPreparation")

	supplementalErrCh := a.startSupplementalDownload()

	// Download EZ songbook
	if !a.readStatus().SongsReady && !a.testRun {
		err = a.DownloadSongBase()
		if err != nil {
			a.clearProgress()
			return err
		}

		// Download KK songbook after EZ
		if err := a.DownloadKK(); err != nil {
			slog.Warn("Failed to download KK songbook (continuing)", "error", err)
			// Don't fail the whole process if KK download fails
		}

		a.withStatus(func(s *AppStatus) {
			s.SongsReady = true
			s.DatabaseReady = false
		})
		a.saveStatus()
	}

	if !a.readStatus().DatabaseReady {
		a.updateProgressKey("progress.fillingDatabase", 0, 0, 0)

		a.FillDatabase()
		a.withStatus(func(s *AppStatus) { s.DatabaseReady = true })
		a.saveStatus()
	}

	if supplementalErrCh != nil {
		if err := <-supplementalErrCh; err != nil {
			a.clearProgress()
			return err
		}
		a.withStatus(func(s *AppStatus) { s.WebResourcesReady = true })
		a.saveStatus()

		// Process PDF files after download
		a.updateProgressKey("progress.processingPdfs", 85, 0, 0)
		if err := a.ProcessKytaraPDF(); err != nil {
			slog.Warn("Error processing kytara.pdf", "error", err)
			// Don't fail the whole process if PDF splitting fails
		}
		a.updateProgressKey("progress.downloadingOrganSheets", 90, 0, 0)
		if err := a.ProcessVarhanyPDFs(); err != nil {
			slog.Warn("Error processing varhany PDFs", "error", err)
		}
	} else if a.readStatus().WebResourcesReady {
		// Ensure optional sheet files are processed for existing installations.
		a.updateProgressKey("progress.downloadingOrganSheets", 90, 0, 0)
		if err := a.ProcessVarhanyPDFs(); err != nil {
			slog.Warn("Error processing varhany PDFs", "error", err)
		}
	}

	// Clear progress flag at the end
	a.clearProgress()

	return nil
}
