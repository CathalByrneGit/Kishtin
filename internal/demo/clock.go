// Package demo makes the ready-made kitchen behind the browser demo: invented
// data in a database that is thrown away when the page is closed. It has no
// browser code, so it is tested like the rest of Kishtin.
package demo

import (
	"sync"
	"time"
)

// Clock is real time plus an offset, so seeding can happen in the past.
type Clock struct {
	mu     sync.Mutex
	now    func() time.Time
	offset time.Duration
}

// NewClock returns a clock that follows now.
func NewClock(now func() time.Time) *Clock { return &Clock{now: now} }

// Now returns the demo's time, in UTC.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now().Add(c.offset).UTC()
}

// SetTo moves the clock so Now continues from t.
func (c *Clock) SetTo(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.offset = t.Sub(c.now())
}

// Reset returns to real time.
func (c *Clock) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.offset = 0
}
