package counter

import "sync/atomic"

// ShardedAtomicCounter spreads increments across multiple independent atomics.
// This reduces cache-line contention when many goroutines increment frequently.
//
// Important: sharding only helps if different goroutines *mostly* hit different shards.
// The provided AddAt/IncAt API makes that explicit and benchmarkable.
type ShardedAtomicCounter struct {
	shards []atomic.Uint64
	mask   uint64 // shards count must be power-of-two; mask = n-1
}

func NewShardedAtomicCounter(numShards int) *ShardedAtomicCounter {
	if numShards <= 0 {
		numShards = 1
	}
	// round up to next power-of-two
	n := 1
	for n < numShards {
		n <<= 1
	}
	return &ShardedAtomicCounter{
		shards: make([]atomic.Uint64, n),
		mask:   uint64(n - 1),
	}
}

func (c *ShardedAtomicCounter) Inc() {
	// Default: shard 0 (keeps Counter interface).
	// For performance, prefer IncAt/AddAt with a stable shard per goroutine.
	c.shards[0].Add(1)
}

func (c *ShardedAtomicCounter) Add(delta uint64) {
	c.shards[0].Add(delta)
}

func (c *ShardedAtomicCounter) Load() uint64 {
	var sum uint64
	for i := range c.shards {
		sum += c.shards[i].Load()
	}
	return sum
}

// IncAt increments a specific shard.
// Callers should pick a stable shard per goroutine (e.g., based on worker index).
func (c *ShardedAtomicCounter) IncAt(shard uint64) {
	c.shards[shard&c.mask].Add(1)
}

// AddAt adds to a specific shard.
func (c *ShardedAtomicCounter) AddAt(shard uint64, delta uint64) {
	c.shards[shard&c.mask].Add(delta)
}
