package config

import (
	"fmt"
	"net"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Budget struct {
	MaxCalls   int64   `yaml:"max_calls,omitempty" json:"max_calls,omitempty"`
	MaxTokens  int64   `yaml:"max_tokens,omitempty" json:"max_tokens,omitempty"`
	MaxCostUSD float64 `yaml:"max_cost_usd,omitempty" json:"max_cost_usd,omitempty"`
	MaxRuntime string  `yaml:"max_runtime,omitempty" json:"max_runtime,omitempty"`
	OnExceeded string  `yaml:"on_exceeded,omitempty" json:"on_exceeded,omitempty"`
}

// A misspelled or zero limit must not silently become an unlimited budget.
func (b *Budget) UnmarshalYAML(node *yaml.Node) error {
	type raw Budget
	if err := node.Decode((*raw)(b)); err != nil {
		return err
	}
	for i := 0; i < len(node.Content); i += 2 {
		key := node.Content[i].Value
		switch key {
		case "max_calls":
			if node.Content[i+1].ShortTag() != "!!int" || b.MaxCalls <= 0 {
				return fmt.Errorf("budget.max_calls must be a positive integer")
			}
		case "max_tokens":
			if node.Content[i+1].ShortTag() != "!!int" || b.MaxTokens <= 0 {
				return fmt.Errorf("budget.max_tokens must be a positive integer")
			}
		case "max_cost_usd":
			if !(b.MaxCostUSD >= 1e-9 && b.MaxCostUSD <= 1e9) {
				return fmt.Errorf("budget.max_cost_usd must be positive and between 0.000000001 and 1000000000")
			}
		case "max_runtime":
			if d, err := time.ParseDuration(b.MaxRuntime); err != nil || d <= 0 {
				return fmt.Errorf("budget.max_runtime must be a positive duration such as 30m")
			}
		case "on_exceeded":
			if b.OnExceeded != "fail" && b.OnExceeded != "approval" {
				return fmt.Errorf("budget.on_exceeded must be fail or approval")
			}
		default:
			return fmt.Errorf("unknown budget field %q", key)
		}
	}
	return nil
}

func (b Budget) WithDefaults(d Budget) Budget {
	if b.MaxCalls == 0 {
		b.MaxCalls = d.MaxCalls
	}
	if b.MaxTokens == 0 {
		b.MaxTokens = d.MaxTokens
	}
	if b.MaxCostUSD == 0 {
		b.MaxCostUSD = d.MaxCostUSD
	}
	if b.MaxRuntime == "" {
		b.MaxRuntime = d.MaxRuntime
	}
	if b.OnExceeded == "" {
		b.OnExceeded = d.OnExceeded
	}
	if b.OnExceeded == "" {
		b.OnExceeded = "fail"
	}
	return b
}

func (b Budget) Limited() bool {
	return b.MaxCalls > 0 || b.Metered() || b.MaxRuntime != ""
}

func (b Budget) Metered() bool { return b.MaxTokens > 0 || b.MaxCostUSD > 0 }

type ModelPrice struct {
	Input  float64  `yaml:"input_per_million" json:"input_per_million"`
	Output float64  `yaml:"output_per_million" json:"output_per_million"`
	Cached *float64 `yaml:"cached_input_per_million,omitempty" json:"cached_input_per_million,omitempty"`
}

func (p *ModelPrice) UnmarshalYAML(n *yaml.Node) error {
	type raw ModelPrice
	p.Input, p.Output = -1, -1
	if err := n.Decode((*raw)(p)); err != nil {
		return err
	}
	valid := func(v float64) bool { return v >= 0 && v <= 1e6 }
	if !valid(p.Input) || !valid(p.Output) || (p.Cached != nil && !valid(*p.Cached)) {
		return fmt.Errorf("pricing requires input_per_million and output_per_million; rates must be between 0 and 1000000")
	}
	return nil
}

// Notification rules carry references, never transport details, into execution history.
type Notification struct {
	Event       string `yaml:"event" json:"event"`
	Channel     string `yaml:"channel" json:"channel"`
	Destination string `yaml:"destination,omitempty" json:"destination,omitempty"`
	Pipeline    string `yaml:"pipeline,omitempty" json:"pipeline,omitempty"`
}

type Destination struct {
	Channel     string   `yaml:"channel"`
	URLEnv      string   `yaml:"url_env,omitempty"`
	SMTPAddr    string   `yaml:"smtp_addr,omitempty"`
	From        string   `yaml:"from,omitempty"`
	To          []string `yaml:"to,omitempty"`
	Username    string   `yaml:"username,omitempty"`
	PasswordEnv string   `yaml:"password_env,omitempty"`
}

func (d Destination) validate() error {
	switch d.Channel {
	case "webhook", "teams", "slack":
		if !envNamePattern.MatchString(d.URLEnv) {
			return fmt.Errorf("url_env must name an environment variable")
		}
	case "email":
		if host, port, err := net.SplitHostPort(d.SMTPAddr); err != nil || host == "" || port == "" || len(d.To) == 0 {
			return fmt.Errorf("email requires smtp_addr (host:port), from and a non-empty to list")
		}
		for _, address := range append([]string{d.From}, d.To...) {
			a, err := mail.ParseAddress(address)
			if err != nil || a.Address != address || strings.ContainsAny(address, "\r\n") {
				return fmt.Errorf("email requires plain sender and recipient addresses")
			}
		}
		if (d.Username != "" || d.PasswordEnv != "") && (d.Username == "" || !envNamePattern.MatchString(d.PasswordEnv)) {
			return fmt.Errorf("email authentication requires username and password_env")
		}
	default:
		return fmt.Errorf("channel must be webhook, teams, slack or email")
	}
	return nil
}

func ValidateNotifications(rules []Notification, project bool) error {
	for i, r := range rules {
		switch r.Event {
		case "execution_started", "execution_completed", "execution_failed", "execution_interrupted",
			"waiting_approval", "waiting_manual_edit", "waiting_retry", "budget_exceeded", "llm_gate_escalated":
		default:
			return fmt.Errorf("notifications[%d]: unknown event %q", i, r.Event)
		}
		if !project && r.Pipeline != "" {
			return fmt.Errorf("notifications[%d]: pipeline filters belong in signalbox.yaml", i)
		}
		switch r.Channel {
		case "desktop":
			if r.Destination != "" {
				return fmt.Errorf("desktop notifications do not use a destination")
			}
		case "webhook", "teams", "slack", "email":
			if !mcpNamePattern.MatchString(r.Destination) {
				return fmt.Errorf("notifications[%d]: a named destination is required", i)
			}
		default:
			return fmt.Errorf("notifications[%d]: unknown channel %q", i, r.Channel)
		}
	}
	return nil
}

func (c *Config) ValidateDestinations(rules []Notification) error {
	for _, r := range rules {
		if r.Channel != "desktop" && c.NotificationDestinations[r.Destination].Channel != r.Channel {
			return fmt.Errorf("notifications: missing %s destination %q in notification_destinations", r.Channel, r.Destination)
		}
	}
	return nil
}

func (c *Config) validateOperations() error {
	for model := range c.Pricing {
		if strings.TrimSpace(model) == "" {
			return fmt.Errorf("pricing requires a model name")
		}
	}
	if err := ValidateNotifications(c.Notifications, true); err != nil {
		return err
	}
	for name, d := range c.NotificationDestinations {
		if !mcpNamePattern.MatchString(name) {
			return fmt.Errorf("invalid notification destination name %q", name)
		}
		if err := d.validate(); err != nil {
			return fmt.Errorf("notification_destinations.%s: %w", name, err)
		}
	}
	if c.NotificationBaseURL != "" {
		u, err := url.Parse(c.NotificationBaseURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return fmt.Errorf("notification_base_url must be an HTTP(S) URL without credentials, query or fragment")
		}
	}
	return c.ValidateDestinations(c.Notifications)
}
