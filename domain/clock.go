package domain

import "time"

// Clock abstracts time for testability.
// Domain logic MUST NOT call time.Now() directly.
type Clock interface {
	Now() time.Time
}

// SystemClock returns real system time (used in production).
type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now() }

// FixedClock returns a fixed time (used in tests).
type FixedClock struct {
	Time time.Time
}

func (c FixedClock) Now() time.Time { return c.Time }
