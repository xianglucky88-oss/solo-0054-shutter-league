package league

import "sort"

// Preview is a suggestion for the empty slots of the exhibition. The hand-
// picked works stay untouched; the proposed works are added as a set.
type Preview struct {
	Signature      string       `json:"signature"`
	Works          []Work       `json:"works"`
	PhotoPoints    int          `json:"photoPoints"`
	ExistingPoints int          `json:"existingPoints"`
	Bonus          int          `json:"bonus"`
	ExistingBonus  int          `json:"existingBonus"`
	AddedBonus     int          `json:"addedBonus"`
	Total          int          `json:"total"`
	Award          string       `json:"award"`
	Assignments    []Assignment `json:"assignments"`
}

type proposal struct {
	works []Work
	score int
}

// candidateWorks lists every work that can still be hung: each remaining
// photograph on its own, and every pairing of one subject's two different
// poses as a diptych.
func candidateWorks(works []Work, photos []Photo) []Work {
	used := make(map[int]bool)
	usedSubjects := make(map[string]bool)
	for _, work := range works {
		for _, id := range work.Photos {
			used[id] = true
		}
		if len(work.Photos) > 0 {
			if photo, ok := photograph(photos, work.Photos[0]); ok {
				usedSubjects[photo.Subject.Subject.ID] = true
			}
		}
	}

	remaining := []Photo{}
	for _, photo := range photos {
		if used[photo.ID] || usedSubjects[photo.Subject.Subject.ID] {
			continue
		}
		remaining = append(remaining, photo)
	}

	candidates := []Work{}
	for _, photo := range remaining {
		candidates = append(candidates, Work{Kind: workSingle, Photos: []int{photo.ID}})
	}
	for i, first := range remaining {
		for _, second := range remaining[i+1:] {
			appearance := first.Subject
			other := second.Subject
			if appearance.Subject.ID != other.Subject.ID || appearance.Pose == other.Pose {
				continue
			}
			ids := sortedIDs([]int{first.ID, second.ID})
			candidates = append(candidates, Work{Kind: workDiptych, Photos: ids})
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		return photosBefore(candidates[i].Photos, candidates[j].Photos)
	})
	return candidates
}

// photosBefore compares two proposals by their photograph numbers from
// earliest to latest. The first place that differs decides; if one proposal is
// a prefix of the other, the shorter proposal comes first.
func photosBefore(a, b []int) bool {
	left, right := sortedIDs(a), sortedIDs(b)
	for i := 0; i < len(left) && i < len(right); i++ {
		if left[i] != right[i] {
			return left[i] < right[i]
		}
	}
	return len(left) < len(right)
}

func proposalPhotos(works []Work) []int {
	ids := []int{}
	for _, work := range works {
		ids = append(ids, work.Photos...)
	}
	return sortedIDs(ids)
}

func betterProposal(candidate, best proposal, candidateBonus, bestBonus int) bool {
	candidateTotal := candidate.score + candidateBonus
	bestTotal := best.score + bestBonus
	if candidateTotal != bestTotal {
		return candidateTotal > bestTotal
	}
	if len(candidate.works) != len(best.works) {
		return len(candidate.works) < len(best.works)
	}
	return photosBefore(proposalPhotos(candidate.works), proposalPhotos(best.works))
}

// bestProposal searches the empty slots for the highest-scoring set of new
// works while the hand-picked works stay hung. Ties prefer fewer new works,
// then the earliest photograph numbers.
func bestProposal(existing []Work, photos []Photo) proposal {
	candidates := candidateWorks(existing, photos)
	open := exhibitionSlots - len(existing)
	if open < 0 {
		open = 0
	}

	best := proposal{}
	bestBonus := bonusPoints(evaluateAssignments(photosForWorks(existing, photos)))

	usedPhotos := make(map[int]bool)
	usedSubjects := make(map[string]bool)
	for _, work := range existing {
		for _, id := range work.Photos {
			usedPhotos[id] = true
		}
		if len(work.Photos) > 0 {
			if photo, ok := photograph(photos, work.Photos[0]); ok {
				usedSubjects[photo.Subject.Subject.ID] = true
			}
		}
	}

	var search func(start int, picked []Work, score int)
	search = func(start int, picked []Work, score int) {
		all := append(cloneWorks(existing), picked...)
		bonus := bonusPoints(evaluateAssignments(photosForWorks(all, photos)))
		candidate := proposal{works: cloneWorks(picked), score: score}
		if betterProposal(candidate, best, bonus, bestBonus) {
			best, bestBonus = candidate, bonus
		}
		if len(picked) >= open {
			return
		}
		for i := start; i < len(candidates); i++ {
			candidate := candidates[i]
			subjectID := ""
			clash := false
			for _, id := range candidate.Photos {
				photo, ok := photograph(photos, id)
				if !ok || usedPhotos[id] {
					clash = true
					break
				}
				if subjectID == "" {
					subjectID = photo.Subject.Subject.ID
				}
			}
			if clash || usedSubjects[subjectID] {
				continue
			}
			for _, id := range candidate.Photos {
				usedPhotos[id] = true
			}
			usedSubjects[subjectID] = true
			picked = append(picked, candidate)
			search(i+1, picked, score+scoreWork(candidate, photos))
			picked = picked[:len(picked)-1]
			usedSubjects[subjectID] = false
			for _, id := range candidate.Photos {
				delete(usedPhotos, id)
			}
		}
	}

	search(0, []Work{}, 0)
	return best
}

func buildPreview(existing []Work, photos []Photo) Preview {
	existingPhotos := photosForWorks(existing, photos)
	existingAssignments := evaluateAssignments(existingPhotos)
	existingPoints := 0
	for _, work := range existing {
		existingPoints += scoreWork(work, photos)
	}
	best := bestProposal(existing, photos)
	decorated := decorateWorks(best.works, photos)
	all := append(cloneWorks(existing), best.works...)
	bonus := bonusPoints(evaluateAssignments(photosForWorks(all, photos)))
	photoPoints := 0
	for _, work := range decorated {
		photoPoints += work.Score
	}
	existingBonus := bonusPoints(existingAssignments)
	total := existingPoints + photoPoints + bonus
	return Preview{
		Signature:      exhibitSignature(existing),
		Works:          decorated,
		PhotoPoints:    photoPoints,
		ExistingPoints: existingPoints,
		Bonus:          bonus,
		ExistingBonus:  existingBonus,
		AddedBonus:     bonus - existingBonus,
		Total:          total,
		Award:          award(total),
		Assignments:    evaluateAssignments(photosForWorks(all, photos)),
	}
}

// PreviewExhibition suggests how to fill the remaining slots. It does not
// change the hanging works; the suggestion waits for acceptance.
func (g *Game) PreviewExhibition() (Preview, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.previewExhibition()
}

func (g *Game) previewExhibition() (Preview, error) {
	if g.submitted {
		return Preview{}, errSubmitted
	}
	preview := buildPreview(g.exhibits, g.photos)
	g.preview = &preview
	return preview, nil
}

// acceptPreview hangs every suggested work as one set. It refuses a preview
// that was made for a different hand-picked exhibition; nothing is changed in
// that case and the photographer must preview again.
func (g *Game) acceptPreview(signature string) error {
	if g.preview == nil {
		return errPreviewRequired
	}
	if (signature != "" && signature != g.preview.Signature) || exhibitSignature(g.exhibits) != g.preview.Signature {
		// The hand-picked works moved since the preview. Apply nothing and
		// keep the current selection; the photographer previews again.
		g.preview = nil
		return errPreviewStale
	}
	next := cloneWorks(g.exhibits)
	for _, work := range g.preview.Works {
		var err error
		next, err = appendWork(next, g.photos, work)
		if err != nil {
			return err
		}
	}
	g.exhibits = next
	g.preview = nil
	return nil
}
