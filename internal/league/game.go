package league

import (
	"errors"
	"strconv"
	"sync"
)

const maxTurns = 12
const initialFrames = 6

// Game owns the league document and serialises every action. Mutations are made
// tentative, written through the Store and only then adopted in memory, so an
// action either takes full effect (including on disk) or leaves the previous
// state untouched.
type Game struct {
	mu    sync.Mutex
	store Store
	state *leagueState
}

// NewGame opens the league behind store. A missing document starts a fresh
// league; an unreadable one is reported rather than silently discarded so that
// settled heats and their receipts can never be lost by accident.
func NewGame(store Store) (*Game, error) {
	state, err := store.Load()
	if err != nil {
		return nil, err
	}
	if state == nil {
		state = initialState()
		if err := store.Save(state); err != nil {
			return nil, err
		}
	}
	return &Game{store: store, state: state}, nil
}

// commit clones the document, applies mutate and persists the result before it
// becomes visible. If mutate or the save fails the old document is kept.
func (g *Game) commit(mutate func(*leagueState) error) error {
	next := g.state.clone()
	if err := mutate(next); err != nil {
		return err
	}
	if err := g.store.Save(next); err != nil {
		return errors.New("the league results could not be saved, so nothing was changed")
	}
	g.state = next
	return nil
}

func itoa(n int) string { return strconv.Itoa(n) }

func (g *Game) active() *heatState { return g.state.Active }

func (g *Game) fieldOpen() error {
	if g.active() == nil {
		return errors.New("there is no heat in progress")
	}
	if g.active().Turn >= maxTurns {
		return errors.New("field hours have ended")
	}
	return nil
}

// resetHeat abandons the current heat and opens the next one. An unsettled heat
// is simply dropped: it never enters the ledger and can never be settled later.
func (g *Game) resetHeat() error {
	return g.commit(func(s *leagueState) error {
		s.Active = newHeat("heat-" + itoa(s.NextHeat))
		s.NextHeat++
		return nil
	})
}
