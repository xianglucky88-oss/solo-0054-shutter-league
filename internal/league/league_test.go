package league

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

// memStore is an in-memory Store for tests. It records how many saves happened
// and can be told to fail the next save.
type memStore struct {
	mu    sync.Mutex
	data  *leagueState
	saves int
	fail  error
}

func newMemStore() *memStore { return &memStore{} }

func (m *memStore) Load() (*leagueState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.data == nil {
		return nil, nil
	}
	return m.data.clone(), nil
}

func (m *memStore) Save(state *leagueState) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail != nil {
		err := m.fail
		m.fail = nil
		return err
	}
	m.data = state.clone()
	m.saves++
	return nil
}

func newTestGame(t *testing.T) (*Game, *memStore) {
	t.Helper()
	store := newMemStore()
	game, err := NewGame(store)
	if err != nil {
		t.Fatalf("NewGame: %v", err)
	}
	return game, store
}

// shootFirst captures the first visible subject each turn until n photos exist.
func shootFirst(t *testing.T, g *Game, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		view := g.View()
		if view.Frames == 0 || len(view.Encounters) == 0 {
			// Move to a location that has a subject this turn.
			for _, loc := range view.Locations {
				if loc.ID == view.Place.ID {
					continue
				}
				if _, _, err := g.Act(Action{Kind: "move", Target: loc.ID, Heat: view.Heat}); err == nil {
					view = g.View()
					if len(view.Encounters) > 0 {
						break
					}
				}
			}
		}
		view = g.View()
		if len(view.Encounters) == 0 {
			if _, _, err := g.Act(Action{Kind: "wait", Heat: view.Heat}); err != nil {
				t.Fatalf("wait: %v", err)
			}
			continue
		}
		subject := view.Encounters[0].Subject.ID
		camera := Settings{Lens: "normal", Shutter: 3, Gain: 1}
		if _, _, err := g.Act(Action{Kind: "shoot", Target: subject, Camera: camera, Heat: view.Heat}); err != nil {
			t.Fatalf("shoot: %v", err)
		}
	}
}

func exhibit(t *testing.T, g *Game, ids ...int) {
	t.Helper()
	for _, id := range ids {
		if _, _, err := g.Act(Action{Kind: "exhibit", Photo: id}); err != nil {
			t.Fatalf("exhibit %d: %v", id, err)
		}
	}
}

func submit(t *testing.T, g *Game, heat string, ids []int) (*Submission, error) {
	t.Helper()
	_, sub, err := g.Act(Action{Kind: "submit", Heat: heat, Exhibits: ids})
	return sub, err
}

func TestSubmitSettlesOnceAndRepeatsReceipt(t *testing.T) {
	g, _ := newTestGame(t)
	shootFirst(t, g, 2)
	exhibit(t, g, 1, 2)
	view := g.View()

	sub, err := submit(t, g, view.Heat, []int{1, 2})
	if err != nil {
		t.Fatalf("first submit: %v", err)
	}
	if sub == nil || sub.Status != StatusSettled {
		t.Fatalf("expected settled, got %+v", sub)
	}
	first := sub.Receipt
	if len(first.Exhibits) != 2 || first.Exhibits[0].ID != 1 || first.Exhibits[1].ID != 2 {
		t.Fatalf("receipt exhibits wrong or out of order: %+v", first.Exhibits)
	}

	// The same list resent returns the identical receipt and succeeds.
	again, err := submit(t, g, view.Heat, []int{1, 2})
	if err != nil {
		t.Fatalf("same-list resend should return the original receipt: %v", err)
	}
	if again == nil || again.Status != StatusSettled {
		t.Fatalf("expected settled resend, got %+v", again)
	}
	if again.Receipt.Seq != first.Seq || again.Receipt.Result != first.Result || again.Receipt.Heat != first.Heat {
		t.Fatalf("resend changed the receipt: %+v vs %+v", again.Receipt, first)
	}

	// A different list is refused and points at the official exhibition.
	other, err := submit(t, g, view.Heat, []int{1})
	if err == nil {
		t.Fatalf("expected error for different list")
	}
	if other == nil || other.Status != StatusAlreadySettled {
		t.Fatalf("expected already-settled, got %+v", other)
	}
	if len(other.Receipt.Exhibits) != 2 {
		t.Fatalf("refusal should carry the official receipt: %+v", other.Receipt)
	}

	// Only one receipt exists.
	if got := len(g.View().Standings); got != 1 {
		t.Fatalf("expected 1 standing, got %d", got)
	}
}

func TestSubmitRequiresConfirmedMatchingList(t *testing.T) {
	g, _ := newTestGame(t)
	shootFirst(t, g, 2)
	exhibit(t, g, 1)
	view := g.View()

	// Client claims it submitted a list that differs from what the page holds.
	sub, err := submit(t, g, view.Heat, []int{1, 2})
	if err == nil {
		t.Fatalf("expected confirmation required")
	}
	if sub == nil || sub.Status != StatusConfirm {
		t.Fatalf("expected confirm status, got %+v", sub)
	}
	if len(sub.Exhibits) != 1 || sub.Exhibits[0].ID != 1 {
		t.Fatalf("confirm should return current list, got %+v", sub.Exhibits)
	}
	if len(g.View().Standings) != 0 {
		t.Fatalf("nothing should have settled")
	}
	if g.View().Result != nil {
		t.Fatalf("a confirm step must not lock the exhibition")
	}
}

func TestResetAbandonsUnsavedHeatAndLateSubmitCannotSettle(t *testing.T) {
	g, _ := newTestGame(t)
	shootFirst(t, g, 2)
	exhibit(t, g, 1, 2)
	oldHeat := g.View().Heat

	// Reopen (abandon) the heat without submitting.
	if _, _, err := g.Act(Action{Kind: "reset", Heat: oldHeat}); err != nil {
		t.Fatalf("reset: %v", err)
	}
	newHeat := g.View().Heat
	if newHeat == oldHeat {
		t.Fatalf("reset should open a new heat")
	}

	// A late submit for the abandoned heat must not settle into the new heat.
	sub, err := submit(t, g, oldHeat, []int{1, 2})
	if err == nil {
		t.Fatalf("late submit for abandoned heat should fail")
	}
	if sub != nil {
		t.Fatalf("abandoned heat must not return a receipt: %+v", sub)
	}
	if len(g.View().Standings) != 0 {
		t.Fatalf("abandoned heat must not enter the standings")
	}
	if g.View().Heat != newHeat {
		t.Fatalf("active heat changed unexpectedly")
	}
}

func TestPhotoNumbersAreHeatScopedInReceipts(t *testing.T) {
	g, _ := newTestGame(t)
	shootFirst(t, g, 2)
	exhibit(t, g, 1, 2)
	firstHeat := g.View().Heat
	firstPhotos := g.View().Photos
	sub, err := submit(t, g, firstHeat, []int{1, 2})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	firstReceipt := sub.Receipt

	// Open the next heat; photo numbering restarts at 1.
	if _, _, err := g.Act(Action{Kind: "reset", Heat: firstHeat}); err != nil {
		t.Fatalf("reset: %v", err)
	}
	shootFirst(t, g, 1)
	if g.View().Photos[0].ID != 1 {
		t.Fatalf("new heat should number photos from 1, got %d", g.View().Photos[0].ID)
	}

	// The old receipt still points at the old heat's photos.
	ledger := g.View().Standings
	if len(ledger) != 1 {
		t.Fatalf("expected one standing")
	}
	record := ledger[0].Receipt
	for i := range firstReceipt.Exhibits {
		if record.Exhibits[i].Subject.Subject.ID != firstPhotos[firstReceipt.Exhibits[i].ID-1].Subject.Subject.ID {
			t.Fatalf("receipt photo %d does not match original heat photo", i)
		}
	}
	// And a resend naming the old heat still returns that old receipt.
	late, err := submit(t, g, firstHeat, []int{1, 2})
	if err != nil {
		t.Fatalf("late resend for settled heat: %v", err)
	}
	if late.Receipt.Seq != firstReceipt.Seq {
		t.Fatalf("late resend should return original receipt")
	}
}

func TestStandingsRankByTotalThenSettlementOrder(t *testing.T) {
	g, _ := newTestGame(t)

	settleHeat := func(ids ...int) Receipt {
		g.Act(Action{Kind: "reset"})
		shootFirst(t, g, len(ids))
		exhibit(t, g, ids...)
		sub, err := submit(t, g, g.View().Heat, ids)
		if err != nil {
			t.Fatalf("submit: %v", err)
		}
		return sub.Receipt
	}

	r1 := settleHeat(1)
	r2 := settleHeat(1)
	r3 := settleHeat(1)

	table := g.View().Standings
	if len(table) != 3 {
		t.Fatalf("expected 3 standings, got %d", len(table))
	}
	// Ranks are 1..3 and ties keep settlement order.
	for i, standing := range table {
		if standing.Rank != i+1 {
			t.Fatalf("rank %d at position %d", standing.Rank, i)
		}
	}
	seqs := []int{table[0].Receipt.Seq, table[1].Receipt.Seq, table[2].Receipt.Seq}
	for i := 1; i < len(table); i++ {
		if table[i-1].Receipt.Result.Total < table[i].Receipt.Result.Total {
			t.Fatalf("standings not sorted by total: %+v", table)
		}
		if table[i-1].Receipt.Result.Total == table[i].Receipt.Result.Total && table[i-1].Receipt.Seq > table[i].Receipt.Seq {
			t.Fatalf("ties not ordered by settlement: %v", seqs)
		}
	}
	_ = r1
	_ = r2
	_ = r3
}

func TestSaveFailureSettlesNothingAndUnlocksExhibition(t *testing.T) {
	g, store := newTestGame(t)
	shootFirst(t, g, 2)
	exhibit(t, g, 1, 2)
	view := g.View()
	before := len(store.data.Ledger)

	store.fail = errors.New("disk full")
	sub, err := submit(t, g, view.Heat, []int{1, 2})
	if err == nil {
		t.Fatalf("expected save failure to be reported")
	}
	if sub != nil && sub.Status == StatusSettled {
		t.Fatalf("must not report success when it could not be saved")
	}
	if len(g.View().Standings) != 0 || len(store.data.Ledger) != before {
		t.Fatalf("no standing should be created on failure")
	}
	// The heat is still open and can be resubmitted; it is not locked.
	if g.View().Result != nil {
		t.Fatalf("a failed submit must not lock the exhibition with a result")
	}
	exhibit(t, g, 2) // still editable
	exhibit(t, g, 2) // toggle back on
	sub, err = submit(t, g, view.Heat, []int{1, 2})
	if err != nil {
		t.Fatalf("retry submit: %v", err)
	}
	if sub.Status != StatusSettled {
		t.Fatalf("retry should settle")
	}
	if len(g.View().Standings) != 1 {
		t.Fatalf("exactly one standing expected")
	}
}

func TestRestartRestoresLedgerAndLateResend(t *testing.T) {
	store := newMemStore()
	g, err := NewGame(store)
	if err != nil {
		t.Fatalf("NewGame: %v", err)
	}
	shootFirst(t, g, 2)
	exhibit(t, g, 1, 2)
	heat := g.View().Heat
	sub, err := submit(t, g, heat, []int{1, 2})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	seq := sub.Receipt.Seq

	// Simulate a process restart by loading a fresh Game from the same store.
	restarted, err := NewGame(store)
	if err != nil {
		t.Fatalf("restart NewGame: %v", err)
	}
	if got := len(restarted.View().Standings); got != 1 {
		t.Fatalf("ledger not restored: %d", got)
	}
	// A late resend only confirms the original result.
	late, err := submit(t, restarted, heat, []int{1, 2})
	if err != nil {
		t.Fatalf("late resend after restart: %v", err)
	}
	if late.Receipt.Seq != seq {
		t.Fatalf("resend produced a new settlement")
	}
}

func TestUnsettledHeatResumesAfterRestart(t *testing.T) {
	store := newMemStore()
	g, _ := NewGame(store)
	shootFirst(t, g, 2)
	exhibit(t, g, 1, 2)
	heat := g.View().Heat

	restarted, err := NewGame(store)
	if err != nil {
		t.Fatalf("restart: %v", err)
	}
	if restarted.View().Heat != heat {
		t.Fatalf("open heat not restored")
	}
	// It can still be settled with its original photos and list.
	sub, err := submit(t, restarted, heat, []int{1, 2})
	if err != nil {
		t.Fatalf("resume submit: %v", err)
	}
	if sub.Status != StatusSettled {
		t.Fatalf("resumed heat should settle")
	}
}

func TestStatusReportsSettlement(t *testing.T) {
	g, _ := newTestGame(t)
	shootFirst(t, g, 1)
	exhibit(t, g, 1)
	heat := g.View().Heat
	if status, _ := g.Status(heat); status.State != "open" {
		t.Fatalf("expected open, got %q", status.State)
	}
	if _, err := submit(t, g, heat, []int{1}); err != nil {
		t.Fatalf("submit: %v", err)
	}
	status, _ := g.Status(heat)
	if status.State != "settled" || status.Receipt == nil {
		t.Fatalf("expected settled with receipt, got %+v", status)
	}
}

func TestFileStoreSurvivesReopen(t *testing.T) {
	dir := t.TempDir()
	path := fmt.Sprintf("%s/league.json", dir)
	store, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	g, err := NewGame(store)
	if err != nil {
		t.Fatalf("NewGame: %v", err)
	}
	shootFirst(t, g, 1)
	exhibit(t, g, 1)
	heat := g.View().Heat
	if _, err := submit(t, g, heat, []int{1}); err != nil {
		t.Fatalf("submit: %v", err)
	}

	store2, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	g2, err := NewGame(store2)
	if err != nil {
		t.Fatalf("NewGame on reopened store: %v", err)
	}
	if len(g2.View().Standings) != 1 {
		t.Fatalf("receipt not restored from disk")
	}
}
