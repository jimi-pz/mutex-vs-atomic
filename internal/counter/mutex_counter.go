package counter

import "sync"

// MutexCounter uses a mutex to protect the counter.
// For a single uint64 this is usually slower than atomics, but mutexes are
// the right tool once you need to protect multi-field invariants.
type MutexCounter struct {
	mu sync.Mutex
	v  uint64
}

func NewMutexCounter() *MutexCounter { return &MutexCounter{} }

func (c *MutexCounter) Inc() {
	c.mu.Lock()
	c.v++
	c.mu.Unlock()
}

func (c *MutexCounter) Add(delta uint64) {
	c.mu.Lock()
	c.v += delta
	c.mu.Unlock()
}

func (c *MutexCounter) Load() uint64 {
	c.mu.Lock()
	v := c.v
	c.mu.Unlock()
	return v
}
