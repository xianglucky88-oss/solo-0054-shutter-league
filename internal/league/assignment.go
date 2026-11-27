package league

type Assignment struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Bonus       int    `json:"bonus"`
	Earned      bool   `json:"earned"`
}

func evaluateAssignments(photos []Photo) []Assignment {
	habitats := make(map[string]bool)
	lowLight, fastMotion := false, false
	for _, photo := range photos {
		habitats[photo.Location.ID] = true
		lowLight = lowLight || (daylight(photo.Turn, photo.Location) <= 3 && photo.Score.Exposure >= 7)
		fastMotion = fastMotion || (photo.Subject.Subject.Motion == 3 && photo.Score.Sharpness == 10)
	}
	return []Assignment{{"Across the reserve", "Exhibit a photograph from each of the three locations.", 12, len(habitats) == 3}, {"Low light", "Exhibit a photo taken at light level 3 or below with exposure score 7 or higher.", 8, lowLight}, {"Frozen motion", "Exhibit a perfectly sharp photo of a subject with motion 3.", 8, fastMotion}}
}
