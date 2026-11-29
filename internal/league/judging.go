package league

type Result struct {
	PhotoPoints int    `json:"photoPoints"`
	Bonus       int    `json:"bonus"`
	Total       int    `json:"total"`
	Award       string `json:"award"`
}

func bonusPoints(assignments []Assignment) int {
	bonus := 0
	for _, assignment := range assignments {
		if assignment.Earned {
			bonus += assignment.Bonus
		}
	}
	return bonus
}

// judge remains the single-photograph scorer used before diptychs existed.
func judge(photos []Photo, assignments []Assignment) Result {
	result := Result{}
	for _, photo := range photos {
		result.PhotoPoints += photo.Score.Total
	}
	result.Bonus = bonusPoints(assignments)
	result.Total = result.PhotoPoints + result.Bonus
	result.Award = award(result.Total)
	return result
}

// judgeWorks settles the exhibition exactly as it hangs: one score per slot,
// with a diptych contributing the floored average of its two photographs.
func judgeWorks(works []Work, photos []Photo, assignments []Assignment) Result {
	result := Result{}
	for _, work := range works {
		result.PhotoPoints += scoreWork(work, photos)
	}
	result.Bonus = bonusPoints(assignments)
	result.Total = result.PhotoPoints + result.Bonus
	result.Award = award(result.Total)
	return result
}
