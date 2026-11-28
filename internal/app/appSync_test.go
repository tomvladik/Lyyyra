package app

import (
	"fmt"
	"sync"
	"testing"
)

// TestSaveStatusConcurrent verifies that concurrent progress updates, sorting
// changes, and reads keep status.yaml valid and consistent with memory.
func TestSaveStatusConcurrent(t *testing.T) {
	app := &App{appDir: t.TempDir(), status: AppStatus{Sorting: Title}}

	const (
		writers    = 8
		iterations = 5
	)

	var wg sync.WaitGroup
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				app.updateProgress(fmt.Sprintf("writer-%d-%d", id, j), (id*iterations+j)%100)
				app.GetStatus()
			}
		}(i)

		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			sorting := Title
			if id%2 == 0 {
				sorting = Entry
			}
			for j := 0; j < iterations; j++ {
				app.SaveSorting(sorting)
			}
		}(i)
	}
	wg.Wait()

	var loaded AppStatus
	if err := app.deserializeFromYaml(&loaded, "status.yaml"); err != nil {
		t.Fatalf("status.yaml invalid after concurrent saves: %v", err)
	}

	snapshot := app.GetStatus()
	if loaded.LastSave == "" || loaded.LastSave != snapshot.LastSave {
		t.Errorf("LastSave mismatch: file=%q memory=%q", loaded.LastSave, snapshot.LastSave)
	}
	if loaded.ProgressMessage != snapshot.ProgressMessage || loaded.ProgressPercent != snapshot.ProgressPercent {
		t.Errorf("progress mismatch: file=(%q, %d) memory=(%q, %d)",
			loaded.ProgressMessage, loaded.ProgressPercent, snapshot.ProgressMessage, snapshot.ProgressPercent)
	}
	if loaded.Sorting != snapshot.Sorting {
		t.Errorf("sorting mismatch: file=%q memory=%q", loaded.Sorting, snapshot.Sorting)
	}
}
