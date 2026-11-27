package league

type Subject struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Color   string `json:"color"`
	Habitat string `json:"habitat"`
	Rarity  int    `json:"rarity"`
	Motion  int    `json:"motion"`
}

var subjects = []Subject{
	{"tern", "Glasswing tern", "#d7edea", "ridge", 8, 3},
	{"fox", "Redbank fox", "#e6a16c", "meadow", 6, 2},
	{"heron", "Silver heron", "#96c2df", "reed", 5, 1},
	{"moth", "Moon atlas moth", "#dfabd2", "meadow", 9, 2},
	{"kite", "Copper kite", "#f2ba72", "ridge", 7, 3},
	{"otter", "Pool otter", "#a78678", "reed", 7, 3},
}
