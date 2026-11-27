package league

type Location struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	BaseLight int    `json:"baseLight"`
}

var locations = []Location{{"reed", "Reed bank", 2}, {"meadow", "Amber meadow", 3}, {"ridge", "Wind ridge", 4}}

func findLocation(id string) (Location, bool) {
	for _, location := range locations {
		if location.ID == id {
			return location, true
		}
	}
	return Location{}, false
}
