package triggers

import "time"

// ParseDuration parses a duration string (e.g., "5s", "1m", "2h").
func ParseDuration(s string) (time.Duration, error) {
	return time.ParseDuration(s)
}

// SecondsToTime converts seconds to Duration.
func SecondsToTime(seconds int) time.Duration {
	return time.Duration(seconds) * time.Second
}
