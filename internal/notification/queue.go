// Package notification delivers persisted lifecycle events, never agent payloads.
package notification

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/kaladinstorm84/SignalBox/internal/config"
)

type Event struct {
	ID        string    `json:"id"`
	Event     string    `json:"event"`
	Execution string    `json:"execution"`
	Pipeline  string    `json:"pipeline"`
	RunID     string    `json:"run_id,omitempty"`
	NodeID    string    `json:"node_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	URL       string    `json:"url,omitempty"`
	Retry     int       `json:"retry,omitempty"`
}

type Delivery struct {
	Event
	Channel     string `json:"channel"`
	Destination string `json:"destination,omitempty"`
	Status      string `json:"status"`
	Attempts    int    `json:"attempts"`
	Error       string `json:"error,omitempty"`
}

type Queue struct{ db *sql.DB }

func Open(db *sql.DB) (*Queue, error) {
	for _, stmt := range []string{
		`CREATE TABLE IF NOT EXISTS notification_deliveries (
			id TEXT PRIMARY KEY, execution TEXT NOT NULL, pipeline TEXT NOT NULL,
			event TEXT NOT NULL, run_id TEXT NOT NULL, node_id TEXT NOT NULL, retry INTEGER NOT NULL,
			channel TEXT NOT NULL, destination TEXT NOT NULL, created INTEGER NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending', attempts INTEGER NOT NULL DEFAULT 0,
			available INTEGER NOT NULL DEFAULT 0, error TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS notification_history ON notification_deliveries(execution,created)`,
		`CREATE INDEX IF NOT EXISTS notification_available ON notification_deliveries(status,available)`,
		`CREATE TRIGGER IF NOT EXISTS notification_cleanup AFTER DELETE ON executions BEGIN
			DELETE FROM notification_deliveries WHERE execution=OLD.id; END`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			return nil, fmt.Errorf("initializing notifications: %w", err)
		}
	}
	return &Queue{db: db}, nil
}

// Enqueue shares the execution write transaction. Streaming saves, repeated
// recovery scans and overlapping rules must not create new deliveries.
func Enqueue(tx *sql.Tx, rules []config.Notification, e Event) error {
	for _, r := range rules {
		if r.Event != e.Event || (r.Pipeline != "" && r.Pipeline != e.Pipeline) {
			continue
		}
		key := fmt.Sprintf("%s:%s:%s:%d:%s:%s", e.Execution, e.Event, e.RunID, e.Retry, r.Channel, r.Destination)
		id := fmt.Sprintf("%x", sha256.Sum256([]byte(key)))
		_, err := tx.Exec(`INSERT INTO notification_deliveries
			(id,execution,pipeline,event,run_id,node_id,retry,channel,destination,created)
			VALUES(?,?,?,?,?,?,?,?,?,?) ON CONFLICT(id) DO NOTHING`,
			id, e.Execution, e.Pipeline, e.Event, e.RunID, e.NodeID, e.Retry, r.Channel, r.Destination, e.CreatedAt.UnixNano())
		if err != nil {
			return err
		}
	}
	return nil
}

const columns = `id,execution,pipeline,event,run_id,node_id,retry,channel,destination,created,status,attempts,error`

func scan(row interface{ Scan(...any) error }) (*Delivery, error) {
	var d Delivery
	var at int64
	if err := row.Scan(&d.ID, &d.Execution, &d.Pipeline, &d.Event.Event, &d.RunID, &d.NodeID, &d.Retry,
		&d.Channel, &d.Destination, &at, &d.Status, &d.Attempts, &d.Error); err != nil {
		return nil, err
	}
	d.CreatedAt = time.Unix(0, at).UTC()
	return &d, nil
}

func (q *Queue) History(execution string) ([]Delivery, error) {
	rows, err := q.db.Query(`SELECT `+columns+` FROM notification_deliveries WHERE execution=? ORDER BY created,id`, execution)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Delivery{}
	for rows.Next() {
		d, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	return out, rows.Err()
}

const maxAttempts = 3

// Claim leases one event atomically across browser tabs, foreground runs and
// servers. A lost acknowledgement can be retried using the same delivery ID.
func (q *Queue) Claim(desktop bool) (*Delivery, error) {
	now := time.Now()
	if _, err := q.db.Exec(`UPDATE notification_deliveries SET status='failed',error='delivery acknowledgement timed out'
		WHERE status='delivering' AND available<=? AND attempts>=?`, now.UnixNano(), maxAttempts); err != nil {
		return nil, err
	}
	d, err := scan(q.db.QueryRow(`UPDATE notification_deliveries SET status='delivering', attempts=attempts+1, available=?
		WHERE id=(SELECT id FROM notification_deliveries WHERE (channel='desktop')=?
		AND status IN ('pending','delivering') AND available<=? AND attempts<? ORDER BY created,id LIMIT 1)
		RETURNING `+columns, now.Add(30*time.Second).UnixNano(), desktop, now.UnixNano(), maxAttempts))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return d, err
}

func (q *Queue) complete(id string, attempt int, desktop bool, failure string) error {
	state := "delivered"
	if failure != "" {
		state = "pending"
		if attempt >= maxAttempts {
			state = "failed"
		}
	}
	delay := time.Second
	if attempt > 1 {
		delay = 4 * time.Second
	}
	result, err := q.db.Exec(`UPDATE notification_deliveries SET status=?,error=?,available=?
		WHERE id=? AND status='delivering' AND attempts=? AND (channel='desktop')=?`,
		state, failure, time.Now().Add(delay).UnixNano(), id, attempt, desktop)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return fmt.Errorf("delivery is no longer pending")
	}
	return nil
}

func (q *Queue) DesktopResult(id string, attempt int, delivered bool) error {
	failure := ""
	if !delivered {
		failure = "browser could not display notification"
	}
	return q.complete(id, attempt, true, failure)
}

func (q *Queue) dispatch(ctx context.Context, cfg *config.Config) (bool, error) {
	d, err := q.Claim(false)
	if err != nil || d == nil {
		return false, err
	}
	failure := ""
	if err := send(ctx, cfg, d); err != nil {
		failure = err.Error()
	}
	return true, q.complete(d.ID, d.Attempts, false, failure)
}

// Start runs transport I/O outside worker locks. The foreground CLI gives
// already-queued results a short final chance before closing the database.
func (q *Queue) Start(cfg *config.Config, foreground bool) func() {
	if len(cfg.NotificationDestinations) == 0 {
		return func() {}
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	stopping := make(chan struct{})
	drain := func(ctx context.Context) {
		for ctx.Err() == nil {
			more, err := q.dispatch(ctx, cfg)
			if err != nil {
				log.Printf("notification queue: %v", err)
				return
			}
			if !more {
				return
			}
		}
	}
	go func() {
		defer close(done)
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			drain(ctx)
			select {
			case <-stopping:
				return
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
	return func() {
		close(stopping)
		if !foreground {
			cancel()
			<-done
			return
		}
		// Let a just-started foreground delivery finish rather than turning
		// a normal CLI exit into a failed attempt.
		timer := time.AfterFunc(3*time.Second, cancel)
		defer timer.Stop()
		defer cancel()
		<-done
		drain(ctx)
	}
}
