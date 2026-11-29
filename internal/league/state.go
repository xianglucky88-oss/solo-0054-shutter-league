package league

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"time"
)

// leagueState is the complete durable league document: the heat currently on the
// table plus every officially settled heat. Saving this document is the only way
// a submission becomes official, so a crash can never produce a half-recorded
// heat: the atomic file store either has the whole document or none of it.
type leagueState struct {
	Version  int        `json:"version"`
	NextHeat int        `json:"nextHeat"`
	NextSeq  int        `json:"nextSeq"`
	Active   *heatState `json:"active,omitempty"`
	Ledger   []Receipt  `json:"ledger"`
}

// heatState is a single heat in progress. Photo numbers are scoped to the heat,
// so opening a new heat may start again at 1.
type heatState struct {
	ID        string   `json:"id"`
	Turn      int      `json:"turn"`
	Frames    int      `json:"frames"`
	Place     Location `json:"place"`
	Photos    []Photo  `json:"photos"`
	Exhibits  []int    `json:"exhibits"`
	Submitted bool     `json:"submitted"`
}

// Receipt is the immutable record of one officially settled heat. It embeds a
// snapshot of the exhibited photographs in exhibition order so that later heats
// reusing photo numbers cannot change what an old receipt points at.
type Receipt struct {
	Heat        string       `json:"heat"`
	Seq         int          `json:"seq"`
	Exhibits    []Photo      `json:"exhibits"`
	Assignments []Assignment `json:"assignments"`
	Result      Result       `json:"result"`
	SettledAt   time.Time    `json:"settledAt"`
}

// Standing is one ranked line in the league table.
type Standing struct {
	Rank    int     `json:"rank"`
	Receipt Receipt `json:"receipt"`
}

// HeatStatus answers "did this heat settle?" after a lost response or restart.
type HeatStatus struct {
	Heat    string   `json:"heat"`
	State   string   `json:"state"`
	Receipt *Receipt `json:"receipt,omitempty"`
}

func initialState() *leagueState {
	return &leagueState{
		Version:  stateVersion,
		NextHeat: 2,
		NextSeq:  0,
		Active:   newHeat("heat-1"),
		Ledger:   []Receipt{},
	}
}

func newHeat(id string) *heatState {
	return &heatState{
		ID:       id,
		Turn:     0,
		Frames:   initialFrames,
		Place:    locations[0],
		Photos:   []Photo{},
		Exhibits: []int{},
	}
}

func (s *leagueState) normalize() {
	if s.Ledger == nil {
		s.Ledger = []Receipt{}
	}
	if s.Active != nil {
		if s.Active.Photos == nil {
			s.Active.Photos = []Photo{}
		}
		if s.Active.Exhibits == nil {
			s.Active.Exhibits = []int{}
		}
	}
}

// clone returns an independent copy so a tentative mutation can be persisted
// before it is adopted in memory.
func (s *leagueState) clone() *leagueState {
	data, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	var out leagueState
	if err := json.Unmarshal(data, &out); err != nil {
		panic(err)
	}
	out.normalize()
	return &out
}

// receipt returns the official record for a heat, if it has settled.
func (s *leagueState) receipt(heat string) (Receipt, bool) {
	for _, record := range s.Ledger {
		if record.Heat == heat {
			return record, true
		}
	}
	return Receipt{}, false
}

// standingsFor ranks every settled heat by total, ties by settlement order.
func standingsFor(ledger []Receipt) []Standing {
	sorted := append([]Receipt(nil), ledger...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Result.Total != sorted[j].Result.Total {
			return sorted[i].Result.Total > sorted[j].Result.Total
		}
		return sorted[i].Seq < sorted[j].Seq
	})
	table := make([]Standing, len(sorted))
	for i, record := range sorted {
		table[i] = Standing{Rank: i + 1, Receipt: record}
	}
	return table
}

// photosByIDs resolves exhibit photo numbers, in order, to their snapshots.
func photosByIDs(photos []Photo, ids []int) []Photo {
	selected := make([]Photo, 0, len(ids))
	for _, id := range ids {
		if id >= 1 && id <= len(photos) {
			selected = append(selected, photos[id-1])
		}
	}
	return selected
}

func sameIDs(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// exhibitsMatch compares an official receipt's snapshot with a client's
// confirmed photo list.
func exhibitsMatch(photos []Photo, ids []int) bool {
	if len(photos) != len(ids) {
		return false
	}
	for i, photo := range photos {
		if photo.ID != ids[i] {
			return false
		}
	}
	return true
}

// validateExhibits checks a confirmed list against the heat's photographs.
func validateExhibits(ids []int, photos []Photo) error {
	if len(ids) == 0 {
		return errNoExhibits
	}
	if len(ids) > exhibitionSlots {
		return errTooManyExhibits
	}
	seenPhoto := make(map[int]bool, len(ids))
	seenSubject := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id < 1 || id > len(photos) {
			return errNoSuchPhoto
		}
		if seenPhoto[id] {
			return errDuplicateExhibit
		}
		seenPhoto[id] = true
		subject := photos[id-1].Subject.Subject.ID
		if seenSubject[subject] {
			return errRepeatedSubject
		}
		seenSubject[subject] = true
	}
	return nil
}

// heatNumber extracts N from "heat-N" for ordering checks. It returns 0 for
// anything that is not a heat identifier.
func heatNumber(id string) int {
	if !strings.HasPrefix(id, "heat-") {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimPrefix(id, "heat-"))
	if err != nil || n < 1 {
		return 0
	}
	return n
}
