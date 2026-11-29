package league

type Lens struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Distance int      `json:"distance"`
	Aperture int      `json:"aperture"`
	Viewport Viewport `json:"viewport"`
}

// Viewports are in original 180x64 frame pixels. Wide takes the whole frame,
// and each step toward telephoto narrows what the lens can see.
var lenses = []Lens{
	{"wide", "Wide", 1, 1, Viewport{X: 0, Y: 0, W: 180, H: 64}},
	{"normal", "Standard", 3, 2, Viewport{X: 54, Y: 16, W: 72, H: 42}},
	{"tele", "Telephoto", 5, 0, Viewport{X: 68, Y: 24, W: 44, H: 28}},
}

func findLens(id string) (Lens, bool) {
	for _, lens := range lenses {
		if lens.ID == id {
			return lens, true
		}
	}
	return Lens{}, false
}
