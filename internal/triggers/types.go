// Package triggers manages trigger-based pipeline execution.
package triggers

import (
	"time"
)

// TriggerType defines the kind of trigger.
type TriggerType string

const (
	TriggerTypeSchedule     TriggerType = "schedule"
	TriggerTypeFileWatcher  TriggerType = "watch_directory"
	TriggerTypeDatabasePoll TriggerType = "database_poll"
	TriggerTypeAPIPoll      TriggerType = "api_poll"
	TriggerTypeManual       TriggerType = "manual"
	TriggerTypeKafka        TriggerType = "kafka"
)

// Status represents the current state of a trigger.
type Status string

const (
	StatusActive   Status = "active"
	StatusInactive Status = "inactive"
	StatusError    Status = "error"
)

// Trigger is the base configuration for any trigger type.
type Trigger struct {
	ID            string                 `yaml:"id"`
	Type          TriggerType            `yaml:"type"`
	Pipeline      string                 `yaml:"pipeline"`
	InputMapping  map[string]interface{} `yaml:"input_mapping,omitempty"`
	Enabled       *bool                  `yaml:"enabled,omitempty"` // Default: true (nil = enabled)
	Status        Status                 `yaml:"-"`
	LastExecution *TriggerExecution      `yaml:"-"`
	NextExecution *time.Time             `yaml:"-"`
	LastError     string                 `yaml:"-"`
	Config        interface{}            `yaml:"-"` // Type-specific config
	CreatedAt     time.Time              `yaml:"-"`
	UpdatedAt     time.Time              `yaml:"-"`
}

// ScheduleConfig is the configuration for schedule-based triggers.
type ScheduleConfig struct {
	Cron     string `yaml:"cron"`
	Timezone string `yaml:"timezone,omitempty"` // Default: UTC
}

// FileWatcherConfig is the configuration for file watcher triggers.
type FileWatcherConfig struct {
	Directory    string `yaml:"directory"`
	Pattern      string `yaml:"pattern"`          // Glob pattern (e.g., "*.pdf")
	PollInterval int    `yaml:"poll_interval"`    // Seconds
	Action       string `yaml:"action,omitempty"` // "none", "move", "delete"
	ActionDir    string `yaml:"action_dir,omitempty"`
}

// DatabasePollConfig is the configuration for database poll triggers.
type DatabasePollConfig struct {
	Database       string `yaml:"database"`
	Query          string `yaml:"query"`
	PollInterval   int    `yaml:"poll_interval"` // Seconds
	MarkProcessed  bool   `yaml:"mark_processed,omitempty"`
	UpdateQuery    string `yaml:"update_query,omitempty"`
	MaxRowsPerPoll int    `yaml:"max_rows_per_poll,omitempty"` // Default 10
	Condition      string `yaml:"condition,omitempty"`         // e.g., "count > 0", "status == 'active'"
}

// APIPollerConfig is the configuration for API poll triggers.
type APIPollerConfig struct {
	URL          string            `yaml:"url"`
	Method       string            `yaml:"method,omitempty"` // Default: GET
	PollInterval int               `yaml:"poll_interval"`    // Seconds
	Headers      map[string]string `yaml:"headers,omitempty"`
	Body         string            `yaml:"body,omitempty"`         // For POST/PUT requests
	JSONPath     string            `yaml:"json_path,omitempty"`    // Path to array in response (e.g., "data.items")
	SuccessCode  int               `yaml:"success_code,omitempty"` // Default: 200
	Timeout      int               `yaml:"timeout,omitempty"`      // Seconds, default 30
	Condition    string            `yaml:"condition,omitempty"`    // e.g., "length > 0", "status == 'ready'"
}

// KafkaConfig is the configuration for Kafka triggers (Phase 2).
type KafkaConfig struct {
	Brokers       []string `yaml:"brokers"`
	Topic         string   `yaml:"topic"`
	ConsumerGroup string   `yaml:"group"`
	Offset        string   `yaml:"offset,omitempty"` // "latest", "earliest"
}

// TriggerExecution records one execution fired by a trigger.
type TriggerExecution struct {
	ID        string                 `json:"id"`
	TriggerID string                 `json:"trigger_id"`
	Status    string                 `json:"status"` // "queued", "success", "failed"
	Input     map[string]interface{} `json:"input"`  // Result of input_mapping
	Output    string                 `json:"output,omitempty"`
	Error     string                 `json:"error,omitempty"`
	StartedAt time.Time              `json:"started_at"`
	EndedAt   *time.Time             `json:"ended_at,omitempty"`
	Duration  float64                `json:"duration,omitempty"` // Seconds
}

// IsEnabled checks if a trigger is enabled (defaults to true if not specified).
func (t *Trigger) IsEnabled() bool {
	if t.Enabled == nil {
		return true // Default to enabled
	}
	return *t.Enabled
}

// ParsedTriggers holds parsed trigger definitions.
type ParsedTriggers struct {
	Schedule      map[string]*ScheduleConfig
	FileWatcher   map[string]*FileWatcherConfig
	DatabasePoll  map[string]*DatabasePollConfig
	APIPoll       map[string]*APIPollerConfig
	Kafka         map[string]*KafkaConfig
	InputMappings map[string]map[string]interface{}
	Pipelines     map[string]string // TriggerID -> PipelineID
	Order         []string          // Order of trigger definitions
}
