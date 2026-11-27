package league

func daylight(turn int, location Location) int {
	hourLight := [...]int{0, 1, 2, 2, 1, 0, -1, -2}
	return location.BaseLight + hourLight[turn%len(hourLight)] + weatherAt(turn).Light
}
