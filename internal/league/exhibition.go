package league

const exhibitionSlots = 3

func toggleExhibit(ids []int, photos []Photo, id int) ([]int, error) {
	for i, existing := range ids {
		if id == existing {
			return append(ids[:i], ids[i+1:]...), nil
		}
	}
	if id < 1 || id > len(photos) {
		return ids, errNoSuchPhoto
	}
	if len(ids) >= exhibitionSlots {
		return ids, errTooManyExhibits
	}
	for _, existing := range ids {
		if photos[existing-1].Subject.Subject.ID == photos[id-1].Subject.Subject.ID {
			return ids, errRepeatedSubject
		}
	}
	return append(ids, id), nil
}
