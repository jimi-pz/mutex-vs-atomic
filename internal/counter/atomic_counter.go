package counter

import "sync/atomic"

// AtomicCounter uses a single atomic uint64.
// Great for correctness + speed in uncontended or moderately-contended cases,
// but can become a hotspot under heavy parallel contention.
type AtomicCounter struct {
	v atomic.Uint64
}

func NewAtomicCounter() *AtomicCounter { return &AtomicCounter{} }

func (c *AtomicCounter) Inc()             { c.v.Add(1) }
func (c *AtomicCounter) Add(delta uint64) { c.v.Add(delta) }
func (c *AtomicCounter) Load() uint64     { return c.v.Load() }
