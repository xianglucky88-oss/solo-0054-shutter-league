package league

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestConcurrentSubmitsSettleOnce(t *testing.T) {
	g, _ := newTestGame(t)
	shootFirst(t, g, 2)
	exhibit(t, g, 1, 2)
	heat := g.View().Heat

	var wg sync.WaitGroup
	results := make(chan *Submission, 8)
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sub, err := submit(t, g, heat, []int{1, 2})
			results <- sub
			errs <- err
		}()
	}
	wg.Wait()
	close(results)
	close(errs)

	settled := 0
	for sub := range results {
		if sub != nil && sub.Status == StatusSettled {
			settled++
		}
	}
	if settled != 8 {
		t.Fatalf("every concurrent same-list submit should return a settled receipt, got %d", settled)
	}
	if got := len(g.View().Standings); got != 1 {
		t.Fatalf("a heat must settle exactly once, got %d standings", got)
	}
}

func TestCorruptFileIsNotSilentlyDiscarded(t *testing.T) {
	path := filepath.Join(t.TempDir(), "league.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	if _, err := NewGame(store); err == nil {
		t.Fatalf("an unreadable results file must be reported, not replaced")
	}
	// The original file is left intact for recovery.
	if data, err := os.ReadFile(path); err != nil || string(data) != "{not json" {
		t.Fatalf("corrupt file should be preserved, got %q (%v)", data, err)
	}
}

func TestFileSaveIsAtomic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "league.json")
	store, _ := NewFileStore(path)
	g, err := NewGame(store)
	if err != nil {
		t.Fatalf("NewGame: %v", err)
	}
	shootFirst(t, g, 1)
	exhibit(t, g, 1)
	if _, err := submit(t, g, g.View().Heat, []int{1}); err != nil {
		t.Fatalf("submit: %v", err)
	}
	// No temporary files are left behind.
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() != "league.json" {
			t.Fatalf("unexpected leftover file %q", entry.Name())
		}
	}
}
