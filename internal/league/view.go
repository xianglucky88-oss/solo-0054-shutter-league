package league

// SubjectView is what the current field of view looks like through any lens: the
// full scene, the near-camera foreground and per-lens visibility of the outline.
type SubjectView struct {
	Subject      Subject               `json:"subject"`
	Distance     int                   `json:"distance"`
	Pose         string                `json:"pose"`
	Background   []Shape               `json:"background"`
	Foreground   []Shape               `json:"foreground"`
	Visibilities map[string]Visibility `json:"visibilities"`
}

func (g *Game) subjectsView() []SubjectView {
	views := []SubjectView{}
	if g.turn >= maxTurns || g.submitted {
		return views
	}
	_, foreground := sceneAt(g.turn, g.place)
	haze := weatherAt(g.turn).Haze
	for _, appearance := range encounters(g.turn, g.place) {
		views = append(views, SubjectView{
			Subject:      appearance.Subject,
			Distance:     appearance.Distance,
			Pose:         appearance.Pose,
			Background:   backgroundAt(g.place),
			Foreground:   foreground,
			Visibilities: lensVisibilities(appearance, foreground, haze),
		})
	}
	return views
}

type View struct {
	Turn        int           `json:"turn"`
	Turns       int           `json:"turns"`
	Frames      int           `json:"frames"`
	Light       int           `json:"light"`
	Place       Location      `json:"place"`
	Weather     Weather       `json:"weather"`
	Locations   []Location    `json:"locations"`
	Lenses      []Lens        `json:"lenses"`
	Subjects    []SubjectView `json:"subjects"`
	Photos      []Photo       `json:"photos"`
	Exhibits    []int         `json:"exhibits"`
	Assignments []Assignment  `json:"assignments"`
	Result      *Result       `json:"result,omitempty"`
}

func (g *Game) View() View {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.view()
}

func (g *Game) view() View {
	selected := make([]Photo, 0, len(g.exhibits))
	for _, id := range g.exhibits {
		selected = append(selected, g.photos[id-1])
	}
	view := View{g.turn, maxTurns, g.frames, daylight(g.turn, g.place), g.place, weatherAt(g.turn), locations, lenses, g.subjectsView(), append([]Photo{}, g.photos...), append([]int{}, g.exhibits...), evaluateAssignments(selected), nil}
	if g.submitted {
		result := judge(selected, view.Assignments)
		view.Result = &result
	}
	return view
}
