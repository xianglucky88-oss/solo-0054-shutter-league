package league

type Score struct {
	Framing     int     `json:"framing"`
	Exposure    int     `json:"exposure"`
	Sharpness   int     `json:"sharpness"`
	Pose        int     `json:"pose"`
	Rarity      int     `json:"rarity"`
	Visible     float64 `json:"visible"`
	BaseFraming int     `json:"baseFraming"`
	Total       int     `json:"total"`
}

func scorePhoto(turn int, place Location, appearance Appearance, lens Lens, camera Settings) Score {
	_, foreground := sceneAt(turn, place)
	visibility := visibilityFor(appearance, lens, foreground, weatherAt(turn).Haze)
	score := Score{
		Framing:     visibility.Framing,
		Exposure:    exposure(daylight(turn, place), lens, camera.Shutter, camera.Gain),
		Sharpness:   sharpness(appearance, lens, camera.Shutter),
		Pose:        posePoints(appearance.Pose),
		Rarity:      appearance.Subject.Rarity,
		Visible:     visibility.Ratio,
		BaseFraming: framing(lens, appearance, weatherAt(turn).Haze),
	}
	score.Total = score.Framing + score.Exposure + score.Sharpness + score.Pose + score.Rarity
	return score
}
