package triggers

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"path/filepath"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// DatabasePollRunner manages database poll triggers.
type DatabasePollRunner struct {
	mu          sync.RWMutex
	manager     *Manager
	pollers     map[string]*dbPoller // TriggerID -> Poller
	connections map[string]*sql.DB   // DB path -> Connection
	ctx         context.Context
	cancel      context.CancelFunc
	condEval    *ConditionEvaluator
}

// dbPoller polls a database for new records.
type dbPoller struct {
	triggerID      string
	database       string
	query          string
	pollInterval   time.Duration
	markProcessed  bool
	updateQuery    string
	maxRowsPerPoll int
	lastRowID      int64
	done           chan struct{}
}

// NewDatabasePollRunner creates a new database poll runner.
func NewDatabasePollRunner(manager *Manager) *DatabasePollRunner {
	ctx, cancel := context.WithCancel(context.Background())
	return &DatabasePollRunner{
		manager:     manager,
		pollers:     make(map[string]*dbPoller),
		connections: make(map[string]*sql.DB),
		ctx:         ctx,
		cancel:      cancel,
		condEval:    NewConditionEvaluator(),
	}
}

// Start starts the database poll runner.
func (dpr *DatabasePollRunner) Start() error {
	dpr.mu.Lock()
	defer dpr.mu.Unlock()

	triggers := dpr.manager.GetTriggers()
	for triggerID, trigger := range triggers {
		if trigger.Type != TriggerTypeDatabasePoll {
			continue
		}

		config, ok := trigger.Config.(*DatabasePollConfig)
		if !ok {
			continue
		}

		maxRows := config.MaxRowsPerPoll
		if maxRows <= 0 {
			maxRows = 10
		}

		poller := &dbPoller{
			triggerID:      triggerID,
			database:       dpr.manager.resolvePath(config.Database),
			query:          config.Query,
			pollInterval:   time.Duration(config.PollInterval) * time.Second,
			markProcessed:  config.MarkProcessed,
			updateQuery:    config.UpdateQuery,
			maxRowsPerPoll: maxRows,
			lastRowID:      0,
			done:           make(chan struct{}),
		}

		dpr.pollers[triggerID] = poller

		// Start polling in a goroutine
		go dpr.pollDatabase(poller)
	}

	return nil
}

// Stop stops the database poll runner.
func (dpr *DatabasePollRunner) Stop() {
	dpr.mu.Lock()
	defer dpr.mu.Unlock()

	dpr.cancel()

	for _, poller := range dpr.pollers {
		close(poller.done)
	}

	for _, db := range dpr.connections {
		db.Close()
	}
}

// getConnection gets or creates a database connection.
func (dpr *DatabasePollRunner) getConnection(dbPath string) (*sql.DB, error) {
	dpr.mu.Lock()
	defer dpr.mu.Unlock()
	if dpr.ctx.Err() != nil {
		return nil, dpr.ctx.Err()
	}
	if db, exists := dpr.connections[dbPath]; exists {
		return db, nil
	}

	dsn := dbPath
	if dbPath != ":memory:" {
		// Never create a missing database, even if it disappears after Stat.
		path, err := filepath.Abs(dbPath)
		if err != nil {
			return nil, err
		}
		path = filepath.ToSlash(path)
		if path[0] != '/' {
			path = "/" + path
		}
		dsn = (&url.URL{Scheme: "file", Path: path, RawQuery: "mode=rw"}).String()
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database %s: %w", dbPath, err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database %s: %w", dbPath, err)
	}

	dpr.connections[dbPath] = db
	return db, nil
}

// pollDatabase polls a database for new records.
func (dpr *DatabasePollRunner) pollDatabase(poller *dbPoller) {
	ticker := time.NewTicker(poller.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-dpr.ctx.Done():
			return
		case <-poller.done:
			return
		case <-ticker.C:
			dpr.checkDatabase(poller)
		}
	}
}

// checkDatabase checks the database for new records.
func (dpr *DatabasePollRunner) checkDatabase(poller *dbPoller) {
	if t := dpr.manager.GetTrigger(poller.triggerID); t == nil || !t.IsEnabled() || t.Status == StatusInactive {
		return
	}
	if message := checkPath(poller.database, false); message != "" {
		dpr.CloseConnection(poller.database)
		dpr.manager.setPollError(poller.triggerID, message)
		return
	}
	db, err := dpr.getConnection(poller.database)
	if err != nil {
		dpr.manager.setPollError(poller.triggerID, "Cannot open database: "+poller.database)
		return
	}
	rows, err := db.QueryContext(dpr.ctx, poller.query)
	if err != nil {
		dpr.manager.setPollError(poller.triggerID, "Database query failed; check schema and query for "+poller.database)
		return
	}
	defer rows.Close()

	rowCount := 0
	for rows.Next() && rowCount < poller.maxRowsPerPoll {
		rowCount++

		// Scan row into map
		cols, err := rows.Columns()
		if err != nil {
			continue
		}

		values := make([]interface{}, len(cols))
		valuePtrs := make([]interface{}, len(cols))
		for i := range cols {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			continue
		}

		// Convert to map
		rowData := make(map[string]interface{})
		for i, col := range cols {
			val := values[i]
			b, ok := val.([]byte)
			if ok {
				rowData[col] = string(b)
			} else {
				rowData[col] = val
			}
		}

		// Fire trigger with row data
		dpr.fireDatabasePoll(poller, rowData)

		// Mark as processed if configured
		if poller.markProcessed && poller.updateQuery != "" {
			dpr.markRowProcessed(db, poller, rowData)
		}
	}
	if rows.Err() != nil {
		dpr.manager.setPollError(poller.triggerID, "Cannot read rows from "+poller.database)
		return
	}
	dpr.manager.setPollError(poller.triggerID, "")
}

// fireDatabasePoll fires a trigger for a database record.
func (dpr *DatabasePollRunner) fireDatabasePoll(poller *dbPoller, rowData map[string]interface{}) {
	trigger := dpr.manager.GetTrigger(poller.triggerID)
	if trigger == nil {
		return
	}

	if trigger.Status == StatusInactive || !trigger.IsEnabled() {
		return
	}

	// Check condition if set
	config, ok := trigger.Config.(*DatabasePollConfig)
	if ok && config.Condition != "" {
		passes, err := dpr.condEval.Evaluate(config.Condition, rowData)
		if err != nil {
			// Log the condition evaluation error in execution
			exec := &TriggerExecution{
				ID:        generateExecutionID(),
				TriggerID: poller.triggerID,
				Status:    "failed",
				Error:     fmt.Sprintf("condition evaluation failed: %v", err),
				StartedAt: time.Now().UTC(),
			}
			dpr.manager.QueueExecution(exec)
			return
		}
		if !passes {
			return // Condition not met, don't fire
		}
	}

	// Create execution
	exec := &TriggerExecution{
		ID:        generateExecutionID(),
		TriggerID: poller.triggerID,
		Status:    "queued",
		StartedAt: time.Now().UTC(),
	}

	// Evaluate input mapping with row data
	input, err := dpr.manager.EvaluateInputMapping(poller.triggerID, rowData, make(map[string]interface{}))
	if err != nil {
		exec.Status = "failed"
		exec.Error = err.Error()
	} else {
		exec.Input = input
	}

	// Queue execution
	dpr.manager.QueueExecution(exec)
}

// markRowProcessed marks a row as processed using the update query.
func (dpr *DatabasePollRunner) markRowProcessed(db *sql.DB, poller *dbPoller, rowData map[string]interface{}) {
	// This is a simplified implementation.
	// In practice, the updateQuery should contain placeholders for the row's primary key or unique identifier.
	// For now, we'll just log and not execute.

	// TODO: Implement dynamic query parameter binding based on rowData
	// This requires parsing the updateQuery for placeholders and matching them with rowData keys
}

// AddPoller adds a new database poller at runtime.
func (dpr *DatabasePollRunner) AddPoller(triggerID string, config *DatabasePollConfig) error {
	dpr.mu.Lock()
	defer dpr.mu.Unlock()

	maxRows := config.MaxRowsPerPoll
	if maxRows <= 0 {
		maxRows = 10
	}

	poller := &dbPoller{
		triggerID:      triggerID,
		database:       dpr.manager.resolvePath(config.Database),
		query:          config.Query,
		pollInterval:   time.Duration(config.PollInterval) * time.Second,
		markProcessed:  config.MarkProcessed,
		updateQuery:    config.UpdateQuery,
		maxRowsPerPoll: maxRows,
		done:           make(chan struct{}),
	}

	dpr.pollers[triggerID] = poller

	// Start polling in a goroutine
	go dpr.pollDatabase(poller)
	return nil
}

// RemovePoller removes a database poller at runtime.
func (dpr *DatabasePollRunner) RemovePoller(triggerID string) {
	dpr.mu.Lock()
	defer dpr.mu.Unlock()

	if poller, exists := dpr.pollers[triggerID]; exists {
		close(poller.done)
		delete(dpr.pollers, triggerID)
	}
}

// CloseConnection closes a database connection.
func (dpr *DatabasePollRunner) CloseConnection(dbPath string) error {
	dpr.mu.Lock()
	defer dpr.mu.Unlock()

	if db, exists := dpr.connections[dbPath]; exists {
		delete(dpr.connections, dbPath)
		return db.Close()
	}

	return nil
}

// TriggerNow immediately triggers a poll for the given trigger.
func (dpr *DatabasePollRunner) TriggerNow(triggerID string) {
	dpr.mu.RLock()
	poller, exists := dpr.pollers[triggerID]
	dpr.mu.RUnlock()

	if !exists {
		return
	}

	dpr.checkDatabase(poller)
}
