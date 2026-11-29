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
	Works       []Work       `json:"works"`
	Slots       int          `json:"slots"`
	Assignments []Assignment `json:"assignments"`
	Preview     *Preview     `json:"preview,omitempty"`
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
	selected := photosForWorks(g.exhibits, g.photos)
	assignments := evaluateAssignments(selected)
	var preview *Preview
	if g.preview != nil {
		copied := *g.preview
		preview = &copied
	}
	view := View{
		Turn:        g.turn,
		Turns:       maxTurns,
		Frames:      g.frames,
		Light:       daylight(g.turn, g.place),
		Place:       g.place,
		Weather:     weatherAt(g.turn),
		Locations:   locations,
		Lenses:      lenses,
		Encounters:  visible,
		Photos:      append([]Photo{}, g.photos...),
		Exhibits:    exhibitPhotoIDs(g.exhibits),
		Works:       decorateWorks(g.exhibits, g.photos),
		Slots:       exhibitionSlots,
		Assignments: assignments,
		Preview:     preview,
	}
	if g.submitted {
		result := judgeWorks(g.exhibits, g.photos, assignments)
		view.Result = &result
	}
	return view
}
