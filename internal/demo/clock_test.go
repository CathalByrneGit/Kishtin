package demo

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestClock(t *testing.T) {
	real := time.Date(2027, 1, 12, 12, 0, 0, 0, time.UTC)
	c := NewClock(func() time.Time { return real })
	assert.Equal(t, real, c.Now())

	past := real.AddDate(0, 0, -14)
	c.SetTo(past)
	assert.Equal(t, past, c.Now())
	real = real.Add(time.Second)
	assert.Equal(t, past.Add(time.Second), c.Now(), "time runs on from where it was set")

	c.Reset()
	assert.Equal(t, real, c.Now())
}
