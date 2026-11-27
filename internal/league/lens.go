package league

type Lens struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Distance int    `json:"distance"`
	Aperture int    `json:"aperture"`
}

var lenses = []Lens{{"wide", "Wide", 1, 1}, {"normal", "Standard", 3, 2}, {"tele", "Telephoto", 5, 0}}

func findLens(id string) (Lens, bool) {
	for _, lens := range lenses {
		if lens.ID == id {
			return lens, true
		}
	}
	return Lens{}, false
}
