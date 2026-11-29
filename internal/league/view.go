package league

type View struct {
	Heat        string       `json:"heat"`
	HeatNumber  int          `json:"heatNumber"`
	Turn        int          `json:"turn"`
	Turns       int          `json:"turns"`
	Frames      int          `json:"frames"`
	Light       int          `json:"light"`
	Place       Location     `json:"place"`
	Weather     Weather      `json:"weather"`
	Locations   []Location   `json:"locations"`
	Lenses      []Lens       `json:"lenses"`
	Encounters  []Appearance `json:"encounters"`
	Photos      []Photo      `json:"photos"`
	Exhibits    []int        `json:"exhibits"`
	Assignments []Assignment `json:"assignments"`
	Result      *Result      `json:"result,omitempty"`
	Receipt     *Receipt     `json:"receipt,omitempty"`
	Standings   []Standing   `json:"standings"`
}

func (g *Game) View() View {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.view()
}

// Status answers "did heat N settle?" for a client recovering after a lost
// response or a restart.
func (g *Game) Status(heat string) (HeatStatus, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if record, ok := g.state.receipt(heat); ok {
		return HeatStatus{Heat: heat, State: "settled", Receipt: &record}, true
	}
	if g.active() != nil && g.active().ID == heat {
		state := "open"
		if g.active().Submitted {
			state = "submitted"
		}
		return HeatStatus{Heat: heat, State: state}, true
	}
	// Neither in the ledger nor open: it was abandoned.
	return HeatStatus{Heat: heat, State: "abandoned"}, true
}

func (g *Game) view() View {
	heat := g.state.Active
	view := View{
		Turns:     maxTurns,
		Locations: locations,
		Lenses:    lenses,
		Standings: standingsFor(g.state.Ledger),
	}
	if heat == nil {
		return view
	}
	visible := []Appearance{}
	if heat.Turn < maxTurns && !heat.Submitted {
		visible = encounters(heat.Turn, heat.Place)
	}
	selected := photosByIDs(heat.Photos, heat.Exhibits)
	receipt, settled := g.state.receipt(heat.ID)
	view.Heat = heat.ID
	view.HeatNumber = heatNumber(heat.ID)
	view.Turn = heat.Turn
	view.Frames = heat.Frames
	view.Light = daylight(heat.Turn, heat.Place)
	view.Place = heat.Place
	view.Weather = weatherAt(heat.Turn)
	view.Encounters = visible
	view.Photos = append([]Photo{}, heat.Photos...)
	view.Exhibits = append([]int{}, heat.Exhibits...)
	view.Assignments = evaluateAssignments(selected)
	if heat.Submitted && settled {
		result := receipt.Result
		view.Result = &result
		record := receipt
		view.Receipt = &record
	}
	return view
}
