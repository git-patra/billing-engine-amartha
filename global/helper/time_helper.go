package helper

import "time"

// FormatTime formats time to RFC3339 string
func FormatTime(t time.Time) string {
	return t.Format(time.RFC3339)
}

// GetCurrentTime returns the current time
func GetCurrentTime() time.Time {
	return time.Now()
}
