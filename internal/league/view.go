package league

type View struct {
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
}

func (g *Game) View() View {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.view()
}

func (g *Game) view() View {
	visible := []Appearance{}
	if g.turn < maxTurns && !g.submitted {
		visible = encounters(g.turn, g.place)
	}
	selected := make([]Photo, 0, len(g.exhibits))
	for _, id := range g.exhibits {
		selected = append(selected, g.photos[id-1])
	}
	view := View{g.turn, maxTurns, g.frames, daylight(g.turn, g.place), g.place, weatherAt(g.turn), locations, lenses, visible, append([]Photo{}, g.photos...), append([]int{}, g.exhibits...), evaluateAssignments(selected), nil}
	if g.submitted {
		result := judge(selected, view.Assignments)
		view.Result = &result
	}
	return view
}
