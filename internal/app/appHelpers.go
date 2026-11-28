package app

import (
	"database/sql"
	"fmt"
	"log/slog"

	_ "github.com/mattn/go-sqlite3"
)

// withDB opens a database connection, executes the provided function, and ensures cleanup
func (a *App) withDB(fn func(*sql.DB) error) error {
	db, err := sql.Open("sqlite3", a.dbFilePath)
	if err != nil {
		slog.Error(fmt.Sprintf("Error opening database: %s", err))
		return err
	}
	defer db.Close()
	return fn(db)
}

// readStatus returns a snapshot of the current status.
func (a *App) readStatus() AppStatus {
	a.statusMu.RLock()
	defer a.statusMu.RUnlock()
	return a.status
}

// withStatus applies fn to the status while holding the write lock.
func (a *App) withStatus(fn func(*AppStatus)) {
	a.statusMu.Lock()
	defer a.statusMu.Unlock()
	fn(&a.status)
}

// updateProgress updates the progress message and percentage, then saves status
func (a *App) updateProgress(message string, percent int) {
	a.withStatus(func(s *AppStatus) {
		s.ProgressMessage = message
		s.ProgressKey = ""
		s.ProgressCurrent = 0
		s.ProgressTotal = 0
		s.ProgressPercent = percent
	})
	a.saveStatus()
}

// updateProgressKey updates progress using a localization key and optional counts.
func (a *App) updateProgressKey(key string, percent int, current int, total int) {
	a.withStatus(func(s *AppStatus) {
		s.ProgressMessage = ""
		s.ProgressKey = key
		s.ProgressCurrent = current
		s.ProgressTotal = total
		s.ProgressPercent = percent
	})
	a.saveStatus()
}

// clearProgress resets all progress indicators and saves status
func (a *App) clearProgress() {
	a.withStatus(func(s *AppStatus) {
		s.IsProgress = false
		s.ProgressMessage = ""
		s.ProgressKey = ""
		s.ProgressCurrent = 0
		s.ProgressTotal = 0
		s.ProgressPercent = 0
	})
	a.saveStatus()
}

// startProgress sets the IsProgress flag and initializes progress tracking
func (a *App) startProgress(message string) {
	a.withStatus(func(s *AppStatus) { s.IsProgress = true })
	a.updateProgress(message, 0)
}

// startProgressKey sets IsProgress and initializes localized progress tracking.
func (a *App) startProgressKey(key string) {
	a.withStatus(func(s *AppStatus) { s.IsProgress = true })
	a.updateProgressKey(key, 0, 0, 0)
}
