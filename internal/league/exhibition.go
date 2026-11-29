package league

import (
	"errors"
	"sort"
	"strconv"
	"strings"
)

const exhibitionSlots = 3

const (
	workSingle  = "single"
	workDiptych = "diptych"
)

// Work is one slot in the exhibition. A single holds one photograph; a
// diptych holds two photographs of the same subject in two different poses.
// Score is the exhibition score for the work: the photograph total for a
// single, or the floored average of the two totals for a diptych.
type Work struct {
	Kind   string `json:"kind"`
	Photos []int  `json:"photos"`
	Score  int    `json:"score"`
}

func cloneWork(work Work) Work {
	return Work{Kind: work.Kind, Photos: append([]int{}, work.Photos...), Score: work.Score}
}

func cloneWorks(works []Work) []Work {
	out := make([]Work, len(works))
	for i, work := range works {
		out[i] = cloneWork(work)
	}
	return out
}

func sortedIDs(ids []int) []int {
	out := append([]int{}, ids...)
	sort.Ints(out)
	return out
}

func samePhotoSet(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	left, right := sortedIDs(a), sortedIDs(b)
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func photograph(photos []Photo, id int) (Photo, bool) {
	if id < 1 || id > len(photos) {
		return Photo{}, false
	}
	return photos[id-1], true
}

// validateWork checks a new work against the works that are already hung.
func validateWork(work Work, works []Work, photos []Photo) error {
	if len(works) >= exhibitionSlots {
		return errors.New("the exhibition has only three slots")
	}
	switch work.Kind {
	case workSingle:
		if len(work.Photos) != 1 {
			return errors.New("a single exhibit needs one photograph")
		}
	case workDiptych:
		if len(work.Photos) != 2 {
			return errors.New("a diptych needs two photographs")
		}
	default:
		return errors.New("unknown exhibit kind")
	}

	seenPhotos := make(map[int]bool)
	seenPoses := make(map[string]bool)
	var subject Subject
	for i, id := range work.Photos {
		photo, ok := photograph(photos, id)
		if !ok {
			return errors.New("photograph does not exist")
		}
		if seenPhotos[id] {
			return errors.New("a photograph cannot occupy two places")
		}
		seenPhotos[id] = true
		if i == 0 {
			subject = photo.Subject.Subject
		} else if photo.Subject.Subject.ID != subject.ID {
			return errors.New("a diptych must feature one subject")
		}
		if seenPoses[photo.Subject.Pose] {
			return errors.New("a diptych needs two different poses")
		}
		seenPoses[photo.Subject.Pose] = true
	}

	for _, existing := range works {
		for _, id := range existing.Photos {
			if seenPhotos[id] {
				return errors.New("that photograph is already in the exhibition")
			}
		}
		if len(existing.Photos) == 0 {
			continue
		}
		first, ok := photograph(photos, existing.Photos[0])
		if ok && first.Subject.Subject.ID == subject.ID {
			return errors.New("each exhibit must feature a different subject")
		}
	}
	return nil
}

func appendWork(works []Work, photos []Photo, work Work) ([]Work, error) {
	if err := validateWork(work, works, photos); err != nil {
		return works, err
	}
	next := cloneWorks(works)
	next = append(next, cloneWork(work))
	return next, nil
}

func (g *Game) workIndexByPhoto(id int) (int, bool) {
	for i, work := range g.exhibits {
		for _, photoID := range work.Photos {
			if photoID == id {
				return i, true
			}
		}
	}
	return 0, false
}

func (g *Game) workIndexByPhotos(ids []int) (int, bool) {
	for i, work := range g.exhibits {
		if samePhotoSet(work.Photos, ids) {
			return i, true
		}
	}
	return 0, false
}

func (g *Game) removeWorkAt(index int) {
	g.exhibits = append(g.exhibits[:index], g.exhibits[index+1:]...)
}

func (g *Game) toggleSingle(id int) error {
	if index, ok := g.workIndexByPhoto(id); ok {
		if g.exhibits[index].Kind == workSingle {
			g.removeWorkAt(index)
			return nil
		}
		return errors.New("that photograph is part of a diptych; remove the diptych instead")
	}
	next, err := appendWork(g.exhibits, g.photos, Work{Kind: workSingle, Photos: []int{id}})
	if err != nil {
		return err
	}
	g.exhibits = next
	return nil
}

func (g *Game) toggleDiptych(ids []int) error {
	ids = sortedIDs(ids)
	if index, ok := g.workIndexByPhotos(ids); ok {
		g.removeWorkAt(index)
		return nil
	}
	next, err := appendWork(g.exhibits, g.photos, Work{Kind: workDiptych, Photos: ids})
	if err != nil {
		return err
	}
	g.exhibits = next
	return nil
}

func (g *Game) removeWork(ids []int) error {
	if len(ids) == 0 {
		return errors.New("choose an exhibit to remove")
	}
	if index, ok := g.workIndexByPhotos(ids); ok {
		g.removeWorkAt(index)
		return nil
	}
	if len(ids) == 1 {
		for i, work := range g.exhibits {
			if work.Kind == workSingle && len(work.Photos) == 1 && work.Photos[0] == ids[0] {
				g.removeWorkAt(i)
				return nil
			}
		}
	}
	return errors.New("that exhibit is not hanging")
}

func scoreWork(work Work, photos []Photo) int {
	switch work.Kind {
	case workDiptych:
		if len(work.Photos) != 2 {
			return 0
		}
		first, okFirst := photograph(photos, work.Photos[0])
		second, okSecond := photograph(photos, work.Photos[1])
		if !okFirst || !okSecond {
			return 0
		}
		return (first.Score.Total + second.Score.Total) / 2
	case workSingle:
		if len(work.Photos) != 1 {
			return 0
		}
		photo, ok := photograph(photos, work.Photos[0])
		if !ok {
			return 0
		}
		return photo.Score.Total
	default:
		return 0
	}
}

func decorateWorks(works []Work, photos []Photo) []Work {
	out := make([]Work, len(works))
	for i, work := range works {
		out[i] = cloneWork(work)
		out[i].Score = scoreWork(work, photos)
	}
	return out
}

// photosForWorks returns every photograph hanging in the exhibition, without
// duplicates. Assignment checks are made photograph by photograph.
func photosForWorks(works []Work, photos []Photo) []Photo {
	selected := []Photo{}
	seen := make(map[int]bool)
	for _, work := range works {
		for _, id := range work.Photos {
			if seen[id] {
				continue
			}
			photo, ok := photograph(photos, id)
			if !ok {
				continue
			}
			seen[id] = true
			selected = append(selected, photo)
		}
	}
	return selected
}

func exhibitPhotoIDs(works []Work) []int {
	out := []int{}
	for _, work := range works {
		out = append(out, work.Photos...)
	}
	return out
}

// exhibitSignature identifies the exact hand-picked exhibition. A preview is
// only valid while this signature is unchanged.
func exhibitSignature(works []Work) string {
	var builder strings.Builder
	for _, work := range works {
		builder.WriteString(work.Kind)
		builder.WriteByte(':')
		for i, id := range work.Photos {
			if i > 0 {
				builder.WriteByte(',')
			}
			builder.WriteString(strconv.Itoa(id))
		}
		builder.WriteByte('|')
	}
	return builder.String()
}
