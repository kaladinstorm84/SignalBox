package notification

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kaladinstorm84/SignalBox/internal/config"
	_ "modernc.org/sqlite"
)

func TestDurableQueue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notify.db")
	open := func() *Queue {
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec("CREATE TABLE IF NOT EXISTS executions (id TEXT PRIMARY KEY)"); err != nil {
			t.Fatal(err)
		}
		q, err := Open(db)
		if err != nil {
			t.Fatal(err)
		}
		return q
	}
	q := open()
	cfg := &config.Config{
		NotificationDestinations: map[string]config.Destination{"ops": {Channel: "webhook", URLEnv: "SB_TEST_HOOK"}},
	}
	tx, err := q.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	event := Event{Execution: "abc", Event: "execution_completed", CreatedAt: time.Now()}
	rules := []config.Notification{{Event: event.Event, Channel: "webhook", Destination: "ops"}, {Event: event.Event, Channel: "desktop"}}
	for i := 0; i < 2; i++ {
		if err := Enqueue(tx, rules, event); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	q.db.Close()
	q = open()
	defer q.db.Close()
	d, err := q.Claim(true)
	if err != nil || d == nil || d.Channel != "desktop" {
		t.Fatalf("desktop delivery: %+v %v", d, err)
	}
	if next, err := q.Claim(true); err != nil || next != nil {
		t.Fatal("two tabs received the same notification")
	}
	if err := q.DesktopResult(d.ID, d.Attempts, true); err != nil {
		t.Fatal(err)
	}
	if err := q.DesktopResult(d.ID, d.Attempts, true); err == nil {
		t.Fatal("duplicate ack succeeded")
	}
	calls := make(chan string, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls <- r.Header.Get("Idempotency-Key")
		http.Error(w, "private response", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	t.Setenv("SB_TEST_HOOK", srv.URL+"/private-destination")
	for i := 0; i < 3; i++ {
		if more, err := q.dispatch(context.Background(), cfg); err != nil || !more {
			t.Fatalf("attempt %d: more=%v, err=%v", i, more, err)
		}
		if more, err := q.dispatch(context.Background(), cfg); more || err != nil {
			t.Fatalf("retried without backoff: %v", err)
		}
		if _, err := q.db.Exec(`UPDATE notification_deliveries SET available=0`); err != nil {
			t.Fatal(err)
		}
	}
	if more, err := q.dispatch(context.Background(), cfg); more || err != nil || len(calls) != 3 {
		t.Fatal("unbounded retries")
	}
	if first := <-calls; first == "" || <-calls != first || <-calls != first {
		t.Fatal("missing or unstable delivery id")
	}
	history, err := q.History("abc")
	if err != nil || len(history) != 2 {
		t.Fatalf("history=%+v err=%v", history, err)
	}
	for _, d := range history {
		if d.Channel == "webhook" && (d.Status != "failed" || d.Attempts != 3 || d.Error != "webhook returned HTTP 503") {
			t.Fatalf("failure detail: %+v", d)
		}
	}
}

func TestWebhookPayloads(t *testing.T) {
	for _, channel := range []string{"webhook", "teams", "slack"} {
		t.Run(channel, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var payload map[string]any
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Error(err)
				}
				switch channel {
				case "webhook":
					if payload["execution"] != "abc" || payload["url"] != "https://example.org/#/exec/abc" || payload["event"] != "waiting_approval" {
						t.Errorf("event: %#v", payload)
					}
				case "slack":
					if !strings.Contains(fmt.Sprint(payload["text"]), "waiting approval") {
						t.Errorf("Slack message: %#v", payload)
					}
				case "teams":
					if payload["type"] != "message" || !strings.Contains(fmt.Sprint(payload["attachments"]), "AdaptiveCard") {
						t.Errorf("Teams message: %#v", payload)
					}
				}
			}))
			defer srv.Close()
			t.Setenv("SB_TEST_HOOK", srv.URL)
			cfg := &config.Config{NotificationBaseURL: "https://example.org", NotificationDestinations: map[string]config.Destination{
				"ops": {Channel: channel, URLEnv: "SB_TEST_HOOK"},
			}}
			if err := send(context.Background(), cfg, &Delivery{Event: Event{Event: "waiting_approval", Execution: "abc"}, Destination: "ops", Channel: channel}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestMailDelivery(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	result := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		io.WriteString(conn, "220 test\r\n")
		r := bufio.NewReader(conn)
		for {
			cmd, err := r.ReadString('\n')
			if err != nil {
				return
			}
			if strings.TrimSpace(cmd) == "DATA" {
				io.WriteString(conn, "354 send\r\n")
				var body strings.Builder
				for {
					line, err := r.ReadString('\n')
					if err != nil {
						return
					}
					if line == ".\r\n" {
						break
					}
					body.WriteString(line)
				}
				result <- body.String()
				io.WriteString(conn, "250 accepted\r\n")
				return
			}
			io.WriteString(conn, "250 ok\r\n")
		}
	}()
	cfg := &config.Config{NotificationDestinations: map[string]config.Destination{
		"mail": {Channel: "email", SMTPAddr: listener.Addr().String(), From: "from@example.org", To: []string{"to@example.org"}},
	}}
	if err := send(context.Background(), cfg, &Delivery{Event: Event{ID: "id", Execution: "abc", Event: "execution_failed"}, Channel: "email", Destination: "mail"}); err != nil {
		t.Fatal(err)
	}
	if body := <-result; !strings.Contains(body, "Subject: SignalBox: execution failed") || !strings.Contains(body, "Execution: abc") {
		t.Fatalf("mail: %q", body)
	}
}
