package league

func posePoints(pose string) int {
	switch pose {
	case "Frontal":
		return 4
	case "Side-on":
		return 2
	default:
		return 0
	}
}
