package site

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"shutterleague/internal/league"
)

func post(t *testing.T, handler http.Handler, action map[string]any) (int, map[string]any) {
	t.Helper()
	body, _ := json.Marshal(action)
	request := httptest.NewRequest(http.MethodPost, "/api/actions", bytes.NewReader(body))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	decoded := map[string]any{}
	if err := json.Unmarshal(recorder.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("decode %q: %v", recorder.Body.String(), err)
	}
	return recorder.Code, decoded
}

func TestDiptychAndPreviewOverHTTP(t *testing.T) {
	handler := Handler(league.NewGame())
	camera := map[string]any{"lens": "normal", "shutter": 3, "gain": 1}
	if status, body := post(t, handler, map[string]any{"kind": "shoot", "target": "heron", "camera": camera}); status != http.StatusOK {
		t.Fatalf("shoot: %d %v", status, body)
	}
	status, body := post(t, handler, map[string]any{"kind": "wait"})
	if status != http.StatusOK {
		t.Fatalf("wait: %d %v", status, body)
	}
	status, body = post(t, handler, map[string]any{"kind": "shoot", "target": "heron", "camera": camera})
	if status != http.StatusOK {
		t.Fatalf("second shoot: %d %v", status, body)
	}
	status, body = post(t, handler, map[string]any{"kind": "diptych", "photos": []int{1, 2}})
	if status != http.StatusOK {
		t.Fatalf("diptych: %d %v", status, body)
	}
	works, ok := body["works"].([]any)
	if !ok || len(works) != 1 {
		t.Fatalf("expected one work, got %v", body["works"])
	}
	work := works[0].(map[string]any)
	if work["kind"] != "diptych" {
		t.Fatalf("expected diptych, got %v", work)
	}
	if _, ok := work["photos"].([]any); !ok {
		t.Fatalf("diptych should expose both photographs: %v", work)
	}
	status, body = post(t, handler, map[string]any{"kind": "preview"})
	if status != http.StatusOK {
		t.Fatalf("preview: %d %v", status, body)
	}
	preview, ok := body["preview"].(map[string]any)
	if !ok {
		t.Fatalf("expected a preview: %v", body)
	}
	signature, _ := preview["signature"].(string)
	status, body = post(t, handler, map[string]any{"kind": "accept", "signature": signature})
	if status != http.StatusOK {
		t.Fatalf("accept: %d %v", status, body)
	}
	if _, ok := body["result"]; ok {
		t.Fatal("no result before submit")
	}
	status, body = post(t, handler, map[string]any{"kind": "submit"})
	if status != http.StatusOK {
		t.Fatalf("submit: %d %v", status, body)
	}
	result, ok := body["result"].(map[string]any)
	if !ok {
		t.Fatalf("expected a result: %v", body)
	}
	if result["total"] != result["photoPoints"].(float64)+result["bonus"].(float64) {
		t.Fatalf("total should be photo points plus bonus: %v", result)
	}
}
