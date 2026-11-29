package league

type Photo struct {
	ID         int        `json:"id"`
	Turn       int        `json:"turn"`
	Subject    Appearance `json:"appearance"`
	Location   Location   `json:"location"`
	Camera     Settings   `json:"camera"`
	Score      Score      `json:"score"`
	Viewport   Viewport   `json:"viewport"`
	Background []Shape    `json:"background"`
	Foreground []Shape    `json:"foreground"`
}

func makePhoto(id, turn int, place Location, appearance Appearance, lens Lens, camera Settings) Photo {
	background, foreground := sceneAt(turn, place)
	return Photo{
		ID:         id,
		Turn:       turn,
		Subject:    appearance,
		Location:   place,
		Camera:     camera,
		Score:      scorePhoto(turn, place, appearance, lens, camera),
		Viewport:   lens.Viewport,
		Background: background,
		Foreground: foreground,
	}
}
