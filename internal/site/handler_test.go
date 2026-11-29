package site

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"shutterleague/internal/league"
)

func newGame(t *testing.T) *league.Game {
	t.Helper()
	game, err := league.NewGame(league.NewMemoryStore())
	if err != nil {
		t.Fatalf("NewGame: %v", err)
	}
	return game
}

func post(t *testing.T, handler http.Handler, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/actions", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v (%s)", err, rec.Body.String())
	}
	return rec.Code, payload
}

func TestActionErrorCarriesView(t *testing.T) {
	handler := Handler(newGame(t))
	code, payload := post(t, handler, `{"kind":"submit","heat":"heat-1","exhibits":[]}`)
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", code)
	}
	if payload["error"] == nil {
		t.Fatalf("expected an error message")
	}
	if _, ok := payload["standings"]; !ok {
		t.Fatalf("error response should still carry the view: %v", payload)
	}
	if _, ok := payload["heat"]; !ok {
		t.Fatalf("error response should identify the heat")
	}
}

func TestHeatStatusEndpoint(t *testing.T) {
	handler := Handler(newGame(t))
	req := httptest.NewRequest(http.MethodGet, "/api/heats/heat-1", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var status map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if status["state"] != "open" {
		t.Fatalf("expected open, got %v", status["state"])
	}
}
