package league

type Result struct {
	PhotoPoints int    `json:"photoPoints"`
	Bonus       int    `json:"bonus"`
	Total       int    `json:"total"`
	Award       string `json:"award"`
}

func judge(photos []Photo, assignments []Assignment) Result {
	result := Result{}
	for _, photo := range photos {
		result.PhotoPoints += photo.Score.Total
	}
	for _, assignment := range assignments {
		if assignment.Earned {
			result.Bonus += assignment.Bonus
		}
	}
	result.Total = result.PhotoPoints + result.Bonus
	result.Award = award(result.Total)
	return result
}
