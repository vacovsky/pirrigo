package pirri

import (
	"testing"
	"time"
)

func TestSnoozeActive(t *testing.T) {
	loc := time.Local
	cases := []struct {
		name  string
		until string
		now   time.Time
		want  bool
	}{
		{"empty is off", "", time.Date(2026, 12, 14, 12, 0, 0, 0, loc), false},
		{"future date is active", "2027-03-01", time.Date(2026, 12, 14, 12, 0, 0, 0, loc), true},
		{"resumes on the date", "2027-03-01", time.Date(2027, 3, 1, 0, 0, 0, 0, loc), false},
		{"day before still active", "2027-03-01", time.Date(2027, 2, 28, 23, 59, 0, 0, loc), true},
		{"past date is off", "2026-01-01", time.Date(2026, 12, 14, 12, 0, 0, 0, loc), false},
		{"garbage reads as off", "not-a-date", time.Date(2026, 12, 14, 12, 0, 0, 0, loc), false},
	}
	for _, c := range cases {
		if got := snoozeActive(c.until, c.now); got != c.want {
			t.Errorf("%s: snoozeActive(%q, %v) = %v, want %v", c.name, c.until, c.now, got, c.want)
		}
	}
}
