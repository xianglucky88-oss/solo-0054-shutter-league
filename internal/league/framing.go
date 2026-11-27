package league

func framing(lens Lens, subject Appearance, haze int) int {
	distancePenalty := 3 * abs(lens.Distance-subject.Distance)
	contrastPenalty := haze * (subject.Distance / 2)
	return max(0, 12-distancePenalty-contrastPenalty)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
