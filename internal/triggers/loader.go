package triggers

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// Loader loads and parses triggers configuration.
type Loader struct {
	projectRoot string
	triggersDir string
}

// NewLoader creates a new trigger loader.
func NewLoader(projectRoot, triggersDir string) *Loader {
	if triggersDir == "" {
		triggersDir = "triggers.yaml"
	}
	return &Loader{
		projectRoot: projectRoot,
		triggersDir: triggersDir,
	}
}

// RawTriggerNode represents a raw trigger from the YAML file
type RawTriggerNode map[string]interface{}

// TriggersYAML represents the top-level structure
type TriggersYAML struct {
	Triggers []RawTriggerNode `yaml:"triggers"`
}

// Load loads and parses all triggers from triggers.yaml.
func (l *Loader) Load() (map[string]*Trigger, error) {
	triggersPath := filepath.Join(l.projectRoot, l.triggersDir)

	// Check if file exists; if not, return empty map (triggers are optional)
	if _, err := os.Stat(triggersPath); os.IsNotExist(err) {
		return make(map[string]*Trigger), nil
	}

	data, err := os.ReadFile(triggersPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read triggers file: %w", err)
	}

	var config TriggersYAML
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse triggers.yaml: %w", err)
	}

	triggers := make(map[string]*Trigger)
	triggersByID := make(map[string]bool)

	for _, rawTrigger := range config.Triggers {
		trigger, err := l.parseTriggerNode(rawTrigger)
		if err != nil {
			return nil, fmt.Errorf("failed to parse trigger: %w", err)
		}

		if trigger.ID == "" {
			return nil, fmt.Errorf("trigger missing 'id' field")
		}

		if _, exists := triggersByID[trigger.ID]; exists {
			return nil, fmt.Errorf("duplicate trigger id: %s", trigger.ID)
		}

		triggersByID[trigger.ID] = true
		triggers[trigger.ID] = trigger
	}

	return triggers, nil
}

// parseTriggerNode converts a raw trigger map into a Trigger.
func (l *Loader) parseTriggerNode(rawTrigger RawTriggerNode) (*Trigger, error) {
	trigger := &Trigger{
		Status:    StatusActive,
		CreatedAt: now(),
		UpdatedAt: now(),
	}

	// Extract basic fields
	if id, ok := rawTrigger["id"].(string); ok {
		trigger.ID = id
	}

	typeStr := ""
	if typeVal, ok := rawTrigger["type"].(string); ok {
		typeStr = typeVal
		trigger.Type = TriggerType(typeVal)
	}

	if pipeline, ok := rawTrigger["pipeline"].(string); ok {
		trigger.Pipeline = pipeline
	}

	// Extract input_mapping
	if mappingVal, exists := rawTrigger["input_mapping"]; exists {
		switch m := mappingVal.(type) {
		case map[string]interface{}:
			trigger.InputMapping = m
		case RawTriggerNode:
			// RawTriggerNode is a type alias for map[string]interface{}
			trigger.InputMapping = map[string]interface{}(m)
		}
	}

	// Parse type-specific configuration
	var err error
	switch trigger.Type {
	case TriggerTypeSchedule:
		trigger.Config, err = l.parseScheduleConfig(rawTrigger)
	case TriggerTypeFileWatcher:
		trigger.Config, err = l.parseFileWatcherConfig(rawTrigger)
	case TriggerTypeDatabasePoll:
		trigger.Config, err = l.parseDatabasePollConfig(rawTrigger)
	case TriggerTypeKafka:
		trigger.Config, err = l.parseKafkaConfig(rawTrigger)
	case TriggerTypeManual:
		// Manual triggers need no additional config
		trigger.Config = &struct{}{}
	default:
		return nil, fmt.Errorf("unknown trigger type: %s", typeStr)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to parse %s config: %w", trigger.Type, err)
	}

	return trigger, nil
}

func (l *Loader) parseScheduleConfig(raw RawTriggerNode) (*ScheduleConfig, error) {
	config := &ScheduleConfig{}

	if cron, ok := raw["cron"].(string); ok {
		config.Cron = cron
	} else {
		return nil, fmt.Errorf("schedule trigger missing 'cron' field")
	}

	if tz, ok := raw["timezone"].(string); ok {
		config.Timezone = tz
	} else {
		config.Timezone = "UTC"
	}

	return config, nil
}

func (l *Loader) parseFileWatcherConfig(raw RawTriggerNode) (*FileWatcherConfig, error) {
	config := &FileWatcherConfig{}

	if dir, ok := raw["directory"].(string); ok {
		config.Directory = dir
	} else {
		return nil, fmt.Errorf("file_watcher trigger missing 'directory' field")
	}

	if pattern, ok := raw["pattern"].(string); ok {
		config.Pattern = pattern
	} else {
		return nil, fmt.Errorf("file_watcher trigger missing 'pattern' field")
	}

	if pollInterval, ok := raw["poll_interval"].(int); ok {
		config.PollInterval = pollInterval
	} else if pollInterval, ok := raw["poll_interval"].(float64); ok {
		config.PollInterval = int(pollInterval)
	} else {
		config.PollInterval = 5 // Default
	}

	if action, ok := raw["action"].(string); ok {
		config.Action = action
	}

	if actionDir, ok := raw["action_dir"].(string); ok {
		config.ActionDir = actionDir
	}

	return config, nil
}

func (l *Loader) parseDatabasePollConfig(raw RawTriggerNode) (*DatabasePollConfig, error) {
	config := &DatabasePollConfig{}

	if db, ok := raw["database"].(string); ok {
		config.Database = db
	} else {
		return nil, fmt.Errorf("database_poll trigger missing 'database' field")
	}

	if query, ok := raw["query"].(string); ok {
		config.Query = query
	} else {
		return nil, fmt.Errorf("database_poll trigger missing 'query' field")
	}

	if pollInterval, ok := raw["poll_interval"].(int); ok {
		config.PollInterval = pollInterval
	} else if pollInterval, ok := raw["poll_interval"].(float64); ok {
		config.PollInterval = int(pollInterval)
	} else {
		config.PollInterval = 60 // Default
	}

	if markProcessed, ok := raw["mark_processed"].(bool); ok {
		config.MarkProcessed = markProcessed
	}

	if updateQuery, ok := raw["update_query"].(string); ok {
		config.UpdateQuery = updateQuery
	}

	if maxRows, ok := raw["max_rows_per_poll"].(int); ok {
		config.MaxRowsPerPoll = maxRows
	} else if maxRows, ok := raw["max_rows_per_poll"].(float64); ok {
		config.MaxRowsPerPoll = int(maxRows)
	}

	return config, nil
}

func (l *Loader) parseKafkaConfig(raw RawTriggerNode) (*KafkaConfig, error) {
	config := &KafkaConfig{}

	if brokers, ok := raw["brokers"].([]interface{}); ok {
		for _, b := range brokers {
			if broker, ok := b.(string); ok {
				config.Brokers = append(config.Brokers, broker)
			}
		}
	} else {
		return nil, fmt.Errorf("kafka trigger missing 'brokers' field")
	}

	if topic, ok := raw["topic"].(string); ok {
		config.Topic = topic
	} else {
		return nil, fmt.Errorf("kafka trigger missing 'topic' field")
	}

	if group, ok := raw["group"].(string); ok {
		config.ConsumerGroup = group
	} else {
		return nil, fmt.Errorf("kafka trigger missing 'group' field")
	}

	if offset, ok := raw["offset"].(string); ok {
		config.Offset = offset
	} else {
		config.Offset = "latest"
	}

	return config, nil
}

func now() time.Time {
	return time.Now().UTC()
}
