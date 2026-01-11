package counter

import (
	"sync"
	"testing"
)

func TestAtomicCounter_Serial(t *testing.T) {
	c := NewAtomicCounter()
	const n = 100000
	for i := 0; i < n; i++ {
		c.Inc()
	}
	if got := c.Load(); got != n {
		t.Fatalf("got %d, want %d", got, n)
	}
}

func TestMutexCounter_Serial(t *testing.T) {
	c := NewMutexCounter()
	const n = 100000
	for i := 0; i < n; i++ {
		c.Inc()
	}
	if got := c.Load(); got != n {
		t.Fatalf("got %d, want %d", got, n)
	}
}

func TestShardedAtomicCounter_ParallelExact(t *testing.T) {
	c := NewShardedAtomicCounter(64)

	const goroutines = 32
	const perG = 20000

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for g := 0; g < goroutines; g++ {
		g := g
		go func() {
			defer wg.Done()
			// stable shard per goroutine
			shard := uint64(g)
			for i := 0; i < perG; i++ {
				c.IncAt(shard)
			}
		}()
	}

	wg.Wait()

	want := uint64(goroutines * perG)
	if got := c.Load(); got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}
