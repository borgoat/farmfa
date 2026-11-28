package session

import "time"

// SetClock lets tests control the Oracle's notion of time.
func SetClock(o *Oracle, now func() time.Time) {
	o.now = now
}
