package site

import (
	"encoding/json"
	"io"
	"net/http"

	"shutterleague/internal/league"
)

func actionHandler(game *league.Game) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var action league.Action
		body := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
		body.DisallowUnknownFields()
		if body.Decode(&action) != nil || body.Decode(new(any)) != io.EOF {
			send(w, http.StatusBadRequest, map[string]string{"error": "invalid action document"})
			return
		}
		view, err := game.Act(action)
		if err != nil {
			send(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
			return
		}
		send(w, http.StatusOK, view)
	}
}
