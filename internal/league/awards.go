package league

func award(total int) string {
	switch {
	case total >= 125:
		return "Gold exhibition"
	case total >= 100:
		return "Silver exhibition"
	case total >= 70:
		return "Bronze exhibition"
	default:
		return "Reserve entry"
	}
}
