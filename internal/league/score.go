package league

type Score struct {
	Framing   int `json:"framing"`
	Exposure  int `json:"exposure"`
	Sharpness int `json:"sharpness"`
	Pose      int `json:"pose"`
	Rarity    int `json:"rarity"`
	Total     int `json:"total"`
}

func scorePhoto(turn int, place Location, appearance Appearance, lens Lens, camera Settings) Score {
	score := Score{Framing: framing(lens, appearance, weatherAt(turn).Haze), Exposure: exposure(daylight(turn, place), lens, camera.Shutter, camera.Gain), Sharpness: sharpness(appearance, lens, camera.Shutter), Pose: posePoints(appearance.Pose), Rarity: appearance.Subject.Rarity}
	score.Total = score.Framing + score.Exposure + score.Sharpness + score.Pose + score.Rarity
	return score
}
