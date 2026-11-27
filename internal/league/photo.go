package league

type Photo struct {
	ID       int        `json:"id"`
	Turn     int        `json:"turn"`
	Subject  Appearance `json:"appearance"`
	Location Location   `json:"location"`
	Camera   Settings   `json:"camera"`
	Score    Score      `json:"score"`
}

func makePhoto(id, turn int, place Location, appearance Appearance, lens Lens, camera Settings) Photo {
	return Photo{id, turn, appearance, place, camera, scorePhoto(turn, place, appearance, lens, camera)}
}
