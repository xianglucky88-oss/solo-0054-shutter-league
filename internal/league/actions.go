package league

import "errors"

// Action is a single client request. Photo numbers in exhibits are always
// interpreted within the heat the client says it acted on, never within
// whatever heat happens to be open now. For a submit, Exhibits is the exact
// list the client has confirmed on the exhibition page.
type Action struct {
	Kind     string   `json:"kind"`
	Target   string   `json:"target"`
	Photo    int      `json:"photo"`
	Camera   Settings `json:"camera"`
	Heat     string   `json:"heat"`
	Exhibits []int    `json:"exhibits"`
}

var (
	errNoExhibits        = errors.New("select at least one exhibit")
	errTooManyExhibits   = errors.New("the exhibition has only three slots")
	errNoSuchPhoto       = errors.New("photograph does not exist")
	errDuplicateExhibit  = errors.New("each photograph may be exhibited only once")
	errRepeatedSubject   = errors.New("each exhibit must feature a different subject")
	errHeatChanged       = errors.New("the league has moved on to a different heat")
	errAlreadySubmitted  = errors.New("this heat has already been submitted")
	errNothingInProgress = errors.New("there is no heat in progress")
	errConfirmRequired   = errors.New("review and confirm the exhibition list before submitting")
	errUnknownHeat       = errors.New("submit the heat that is currently open")
)

// Act applies an action and returns the resulting view. It also returns the
// submission outcome (if the action was a submit) so the transport can render a
// receipt or a review prompt.
func (g *Game) Act(a Action) (View, *Submission, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	outcome, err := g.apply(a)
	return g.view(), outcome, err
}

func (g *Game) apply(a Action) (*Submission, error) {
	switch a.Kind {
	case "reset":
		if a.Heat != "" && (g.active() == nil || a.Heat != g.active().ID) {
			return nil, errHeatChanged
		}
		if err := g.resetHeat(); err != nil {
			return nil, err
		}
		return nil, nil
	case "submit":
		return g.submit(a)
	}
	if g.active() == nil {
		return nil, errNothingInProgress
	}
	if g.active().Submitted {
		return nil, errAlreadySubmitted
	}
	if err := g.checkHeat(a.Heat); err != nil {
		return nil, err
	}
	var err error
	switch a.Kind {
	case "move":
		err = g.move(a.Target)
	case "wait":
		err = g.wait()
	case "shoot":
		err = g.shoot(a.Target, a.Camera)
	case "exhibit":
		err = g.exhibit(a.Photo)
	default:
		err = errors.New("unknown action")
	}
	return nil, err
}

// checkHeat rejects a request aimed at a heat that is no longer open, so an
// action meant for an abandoned heat can never land on its replacement.
func (g *Game) checkHeat(heat string) error {
	if heat == "" {
		return nil
	}
	if heat != g.active().ID {
		return errHeatChanged
	}
	return nil
}

// submit settles a heat at most once. It distinguishes three cases:
//   - the heat is still open and the confirmed list matches its exhibition:
//     settle it and return the receipt;
//   - the heat is still open but the confirmed list differs from the exhibition
//     on the page: settle nothing and hand back the current list to review;
//   - the heat settled earlier: return the original receipt for the same list,
//     or refuse a different list and point at the official exhibition.
func (g *Game) submit(a Action) (*Submission, error) {
	if g.active() == nil {
		return nil, errNothingInProgress
	}
	if a.Heat == "" {
		return nil, errUnknownHeat
	}
	heat := g.active()

	// A resend aimed at a heat that is no longer open: answer from the ledger.
	if a.Heat != heat.ID {
		return g.lateResend(a)
	}

	if heat.Submitted {
		return g.settledResend(a, heat)
	}

	if err := validateExhibits(a.Exhibits, heat.Photos); err != nil {
		return nil, err
	}
	if !sameIDs(a.Exhibits, heat.Exhibits) {
		// The confirmed list is not what the exhibition page currently holds.
		// Settle nothing; return the official list so it can be reviewed first.
		return &Submission{Status: StatusConfirm, Heat: heat.ID, Exhibits: append([]Photo{}, photosByIDs(heat.Photos, heat.Exhibits)...), Proposed: append([]int{}, a.Exhibits...)}, errConfirmRequired
	}

	var settled *Submission
	err := g.commit(func(s *leagueState) error {
		current := s.Active
		if current == nil || current.ID != heat.ID || current.Submitted {
			return errHeatChanged
		}
		if _, exists := s.receipt(current.ID); exists {
			// A heat settles at most once, even if state ever drifted.
			return errAlreadySubmitted
		}
		if err := validateExhibits(a.Exhibits, current.Photos); err != nil {
			return err
		}
		if !sameIDs(a.Exhibits, current.Exhibits) {
			return errConfirmRequired
		}
		selected := photosByIDs(current.Photos, current.Exhibits)
		receipt := Receipt{
			Heat:        current.ID,
			Seq:         s.NextSeq,
			Exhibits:    selected,
			Assignments: evaluateAssignments(selected),
			SettledAt:   now(),
		}
		receipt.Result = judge(selected, receipt.Assignments)
		s.Ledger = append(s.Ledger, receipt)
		s.NextSeq++
		current.Submitted = true
		settled = &Submission{Status: StatusSettled, Receipt: receipt}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return settled, nil
}

// settledResend handles another submit for a heat that is already settled while
// it is still the open heat.
func (g *Game) settledResend(a Action, heat *heatState) (*Submission, error) {
	record, ok := g.state.receipt(heat.ID)
	if !ok {
		return nil, errAlreadySubmitted
	}
	if exhibitsMatch(record.Exhibits, a.Exhibits) {
		return &Submission{Status: StatusSettled, Receipt: record}, nil
	}
	return &Submission{Status: StatusAlreadySettled, Receipt: record}, errAlreadySubmitted
}

// lateResend handles a submit whose heat is not the open one. If that heat
// settled, confirm the original result (or refuse a different list); if it never
// settled it was abandoned and must not settle now.
func (g *Game) lateResend(a Action) (*Submission, error) {
	record, ok := g.state.receipt(a.Heat)
	if !ok {
		return nil, errHeatChanged
	}
	if exhibitsMatch(record.Exhibits, a.Exhibits) {
		return &Submission{Status: StatusSettled, Receipt: record}, nil
	}
	return &Submission{Status: StatusAlreadySettled, Receipt: record}, errAlreadySubmitted
}

func (g *Game) move(target string) error {
	if err := g.fieldOpen(); err != nil {
		return err
	}
	place, exists := findLocation(target)
	if !exists || place.ID == g.active().Place.ID {
		return errors.New("choose a different location")
	}
	return g.commit(func(s *leagueState) error {
		if s.Active.ID != g.active().ID {
			return errHeatChanged
		}
		s.Active.Place = place
		s.Active.Turn++
		return nil
	})
}

func (g *Game) wait() error {
	if err := g.fieldOpen(); err != nil {
		return err
	}
	return g.commit(func(s *leagueState) error {
		if s.Active.Turn >= maxTurns {
			return errors.New("field hours have ended")
		}
		s.Active.Turn++
		return nil
	})
}

func (g *Game) shoot(target string, camera Settings) error {
	if err := g.fieldOpen(); err != nil {
		return err
	}
	heat := g.active()
	if heat.Frames == 0 {
		return errors.New("there are no exposures left")
	}
	lens, err := camera.validatedLens()
	if err != nil {
		return err
	}
	var match Appearance
	found := false
	for _, appearance := range encounters(heat.Turn, heat.Place) {
		if appearance.Subject.ID == target {
			match, found = appearance, true
			break
		}
	}
	if !found {
		return errors.New("the selected subject is no longer visible")
	}
	return g.commit(func(s *leagueState) error {
		if s.Active.Turn >= maxTurns {
			return errors.New("field hours have ended")
		}
		if s.Active.Frames == 0 {
			return errors.New("there are no exposures left")
		}
		photo := makePhoto(len(s.Active.Photos)+1, s.Active.Turn, s.Active.Place, match, lens, camera)
		s.Active.Photos = append(s.Active.Photos, photo)
		s.Active.Frames--
		s.Active.Turn++
		return nil
	})
}

func (g *Game) exhibit(id int) error {
	return g.commit(func(s *leagueState) error {
		ids, err := toggleExhibit(s.Active.Exhibits, s.Active.Photos, id)
		if err != nil {
			return err
		}
		s.Active.Exhibits = ids
		return nil
	})
}
