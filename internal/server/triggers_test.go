package server

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kaladinstorm84/SignalBox/internal/triggers"
)

func TestTriggerDisplayFields(t *testing.T) {
	root := t.TempDir()
	const config = `triggers:
  - {id: timer, type: schedule, pipeline: default, cron: "0 9 * * *", timezone: UTC}
  - {id: files, type: watch_directory, pipeline: default, directory: inbox, pattern: "*.pdf", poll_interval: 7}
  - {id: db, type: database_poll, pipeline: default, database: items.db, query: "SELECT secret", poll_interval: 13}
  - id: web
    type: api_poll
    pipeline: default
    enabled: false
    url: "https://user:secret@example.org/api/executions?token=secret#secret"
    method: POST
    headers: {Authorization: secret}
    body: secret
    input_mapping: {x: secret}
    poll_interval: 17
`
	if err := os.WriteFile(filepath.Join(root, "triggers.yaml"), []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	m := triggers.NewManager(root, "")
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	s := &Server{triggerManager: m}
	get := func(id string, dest any) {
		t.Helper()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/api/triggers", nil)
		if id == "" {
			s.handleGetTriggers(w, r)
		} else {
			r.SetPathValue("id", id)
			s.handleGetTrigger(w, r)
		}
		if w.Code != 200 || strings.Contains(w.Body.String(), "secret") {
			t.Fatalf("unexpected response for %q: %d or sensitive config included", id, w.Code)
		}
		if err := json.Unmarshal(w.Body.Bytes(), dest); err != nil {
			t.Fatal(err)
		}
	}
	var list struct{ Triggers []map[string]any }
	get("", &list)
	want := map[string]map[string]any{
		"timer": {"cron": "0 9 * * *", "timezone": "UTC"},
		"files": {"directory": "inbox", "pattern": "*.pdf", "poll_interval": 7.0, "status": "error"},
		"db":    {"database": "items.db", "poll_interval": 13.0, "status": "error"},
		"web":   {"method": "POST", "url": "https://example.org/api/executions", "poll_interval": 17.0, "enabled": false, "status": "inactive"},
	}
	if len(list.Triggers) != len(want) {
		t.Fatalf("got %d triggers", len(list.Triggers))
	}
	for _, item := range list.Triggers {
		id := item["id"].(string)
		var detail map[string]any
		get(id, &detail)
		if !reflect.DeepEqual(item, detail) {
			t.Fatalf("%s: list and detail differ", id)
		}
		for key, value := range want[id] {
			if item[key] != value {
				t.Errorf("%s.%s: got %v, want %v", id, key, item[key], value)
			}
		}
	}
}
