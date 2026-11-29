package league

import "time"

// Submission statuses describe what happened to a submit request. Only
// StatusSettled means an official result exists.
const (
	// StatusSettled: the heat is officially settled and Receipt is its record.
	StatusSettled = "settled"
	// StatusAlreadySettled: the heat settled earlier, but the client presented a
	// different exhibit list, so it must review the official receipt instead.
	StatusAlreadySettled = "already-settled"
	// StatusConfirm: the open heat's exhibit list differs from the one the
	// client confirmed, so nothing settled; Exhibits is the current official
	// list to review.
	StatusConfirm = "confirm"
)

// Submission is the outcome of a submit request. It is never itself the
// authority on whether a heat settled; only a Receipt returned with
// StatusSettled is.
type Submission struct {
	Status   string  `json:"status"`
	Heat     string  `json:"heat,omitempty"`
	Receipt  Receipt `json:"receipt,omitempty"`
	Exhibits []Photo `json:"exhibits,omitempty"`
	Proposed []int   `json:"proposed,omitempty"`
}

// now is the settlement clock. It is a variable so tests can make settlement
// order deterministic.
var now = time.Now
