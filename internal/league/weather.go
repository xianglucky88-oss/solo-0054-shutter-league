package league

type Weather struct {
	Name  string `json:"name"`
	Light int    `json:"light"`
	Haze  int    `json:"haze"`
}

func weatherAt(turn int) Weather {
	cycle := [...]Weather{{"Clear", 0, 0}, {"High cloud", -1, 0}, {"Mist", -1, 2}, {"Clear", 0, 0}, {"Bright breaks", 1, 0}, {"Low cloud", -2, 1}}
	return cycle[turn%len(cycle)]
}
