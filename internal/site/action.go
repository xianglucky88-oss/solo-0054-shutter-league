package site

import (
	"encoding/json"
	"io"
	"net/http"

	"shutterleague/internal/league"
)

// actionEnvelope carries an optional submission outcome alongside the view. The
// outcome lets the page render a receipt or a review prompt without guessing.
type actionEnvelope struct {
	league.View
	Submission *league.Submission `json:"submission,omitempty"`
}

// actionResponse is what the transport returns on success or on a domain error.
// Errors still carry the view so the client can show the official exhibition.
type actionResponse struct {
	actionEnvelope
	Error string `json:"error,omitempty"`
}

func actionHandler(game *league.Game) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var action league.Action
		body := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		body.DisallowUnknownFields()
		if body.Decode(&action) != nil || body.Decode(new(any)) != io.EOF {
			send(w, http.StatusBadRequest, map[string]string{"error": "invalid action document"})
			return
		}
		view, submission, err := game.Act(action)
		envelope := actionEnvelope{View: view, Submission: submission}
		if err != nil {
			send(w, http.StatusUnprocessableEntity, actionResponse{actionEnvelope: envelope, Error: err.Error()})
			return
		}
		send(w, http.StatusOK, envelope)
	}
}
