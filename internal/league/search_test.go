package league

import (
	"fmt"
	"math/rand"
	"testing"
)

// bruteForceBest enumerates every legal set of new works (up to the open
// slots) and applies the same ordering rules, giving an independent check on
// the branch-and-bound style search.
func bruteForceBest(existing []Work, photos []Photo) proposal {
	candidates := candidateWorks(existing, photos)
	open := exhibitionSlots - len(existing)
	baseBonus := bonusPoints(evaluateAssignments(photosForWorks(existing, photos)))
	var best proposal
	bestBonus := baseBonus
	found := false
	var walk func(start int, picked []Work, score int)
	walk = func(start int, picked []Work, score int) {
		all := append(cloneWorks(existing), picked...)
		bonus := bonusPoints(evaluateAssignments(photosForWorks(all, photos)))
		candidate := proposal{works: cloneWorks(picked), score: score}
		if !found || betterProposal(candidate, best, bonus, bestBonus) {
			best, bestBonus, found = candidate, bonus, true
		}
		if len(picked) >= open {
			return
		}
		for i := start; i < len(candidates); i++ {
			work := candidates[i]
			used := map[int]bool{}
			subjects := map[string]bool{}
			for _, id := range work.Photos {
				used[id] = true
			}
			for _, id := range work.Photos {
				photo, _ := photograph(photos, id)
				subjects[photo.Subject.Subject.ID] = true
			}
			clash := false
			for _, previous := range picked {
				for _, id := range previous.Photos {
					if used[id] {
						clash = true
					}
					photo, _ := photograph(photos, id)
					if subjects[photo.Subject.Subject.ID] {
						clash = true
					}
				}
			}
			for _, work2 := range existing {
				for _, id := range work2.Photos {
					if used[id] {
						clash = true
					}
					photo, _ := photograph(photos, id)
					if subjects[photo.Subject.Subject.ID] {
						clash = true
					}
				}
			}
			if clash {
				continue
			}
			picked = append(picked, work)
			walk(i+1, picked, score+scoreWork(work, photos))
			picked = picked[:len(picked)-1]
		}
	}
	walk(0, []Work{}, 0)
	return best
}

func randomPhotos(rng *rand.Rand, count int) []Photo {
	pool := []struct{ subject, pose string }{
		{"heron", "Frontal"}, {"heron", "Departing"}, {"heron", "Side-on"},
		{"fox", "Frontal"}, {"fox", "Departing"}, {"fox", "Side-on"},
		{"otter", "Frontal"}, {"otter", "Departing"},
		{"tern", "Frontal"}, {"tern", "Departing"},
	}
	rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	photos := make([]Photo, 0, count)
	for i := 0; i < count && i < len(pool); i++ {
		photo := testPhoto(i+1, pool[i].subject, pool[i].pose, rng.Intn(20))
		photo.Location = locations[rng.Intn(len(locations))]
		if rng.Intn(3) == 0 {
			photo.Score.Exposure = 8
		}
		photos = append(photos, photo)
	}
	return photos
}

func TestSearchMatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for round := 0; round < 200; round++ {
		photos := randomPhotos(rng, 6+rng.Intn(4))
		game := gameWith(photos...)
		// Give some searches a pre-hung hand-picked work.
		if rng.Intn(2) == 0 && len(photos) > 0 {
			id := 1 + rng.Intn(len(photos))
			if err := game.applyExhibit(Action{Kind: "exhibit", Photo: id}); err != nil {
				t.Fatal(err)
			}
		}
		want := bruteForceBest(game.exhibits, game.photos)
		got := bestProposal(game.exhibits, game.photos)
		if fmt.Sprint(got.score) != fmt.Sprint(want.score) || fmt.Sprint(proposalPhotos(got.works)) != fmt.Sprint(proposalPhotos(want.works)) {
			t.Fatalf("round %d: got %+v (bonus search) want %+v", round, got, want)
		}
	}
}
