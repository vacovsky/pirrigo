package pirri

import "time"

// Metadata is for tracking certain elements relating to the environment and application
type Metadata struct {
	FirstRunComplete bool
	// SnoozeUntil is a calendar date ("2006-01-02") that pauses all *scheduled*
	// watering; empty = no snooze. Watering resumes ON the date (local midnight).
	// Manual runs are never blocked.
	SnoozeUntil string
}

// snoozeActive is the pure decision logic (unit-tested in meta_test.go).
// Unparseable values read as "off": the setter validates the format, so this
// only guards hand-edited DB rows, and fail-open matches the rain-skip posture.
func snoozeActive(untilStr string, now time.Time) bool {
	if untilStr == "" {
		return false
	}
	until, err := time.ParseInLocation("2006-01-02", untilStr, now.Location())
	if err != nil {
		return false
	}
	return now.Before(until)
}
