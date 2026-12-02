package uiapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"shuntie/internal/store"
)

func TestGetAPIListInjectedItems(t *testing.T) {
	dir := t.TempDir()
	s, err := store.Open(filepath.Join(dir, "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for i := 0; i < 3; i++ {
		if _, err := s.AddText("shuntie-api-unit-"+string(rune('A'+i)), 20); err != nil {
			t.Fatal(err)
		}
	}
	var apiErrs []string
	mux := http.NewServeMux()
	Hooks{
		List: func(q string) (ListResult, error) {
			items, err := s.List(q, 100)
			if err != nil {
				return ListResult{}, err
			}
			return BuildList(items, "Ctrl+Shift+V"), nil
		},
		LogError: func(format string, args ...any) {
			apiErrs = append(apiErrs, format)
		},
	}.Register(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/list?q=")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body ListResult
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if !body.OK || len(body.Items) != 3 {
		t.Fatalf("ok=%v n=%d", body.OK, len(body.Items))
	}
	if body.Hotkey != "Ctrl+Shift+V" {
		t.Fatalf("hotkey %q", body.Hotkey)
	}
}

func TestAPIListErrorIsLoggedWithoutItems(t *testing.T) {
	var logs []string
	mux := http.NewServeMux()
	Hooks{
		List: func(q string) (ListResult, error) {
			return ListResult{}, errListFailed
		},
		LogError: func(format string, args ...any) {
			logs = append(logs, format)
		},
	}.Register(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/list")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 500 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if len(logs) == 0 {
		t.Fatal("expected API error to be logged")
	}
}

type staticError string

func (e staticError) Error() string { return string(e) }

const errListFailed staticError = "synthetic list failure"

func TestSaveSettingsAndUILogRoutes(t *testing.T) {
	var saved json.RawMessage
	var uiMsg string
	mux := http.NewServeMux()
	Hooks{
		SaveSettings: func(raw json.RawMessage) error {
			saved = raw
			return nil
		},
		UILog: func(message string) { uiMsg = message },
	}.Register(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/settings", "application/json", bytes.NewBufferString(`{"historyLimit":50}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 || !bytes.Contains(saved, []byte("historyLimit")) {
		t.Fatalf("save failed status=%d saved=%s", resp.StatusCode, saved)
	}

	resp, err = http.Post(srv.URL+"/api/ui-log", "application/json", bytes.NewBufferString(`{"message":"fetch /api/list 失败: 超时"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if uiMsg != "fetch /api/list 失败: 超时" {
		t.Fatalf("ui log %q", uiMsg)
	}
}
