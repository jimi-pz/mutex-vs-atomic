package counter

import (
	"runtime"
	"sync/atomic"
	"testing"
)

// ---- Baseline (serial, uncontended) ----

func BenchmarkInc_Serial_Mutex(b *testing.B) {
	c := NewMutexCounter()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		c.Inc()
	}

	runtime.KeepAlive(c.Load())
}

func BenchmarkInc_Serial_Atomic(b *testing.B) {
	c := NewAtomicCounter()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		c.Inc()
	}

	runtime.KeepAlive(c.Load())
}

// ---- Parallel (high contention) ----

func BenchmarkInc_Parallel_Mutex(b *testing.B) {
	c := NewMutexCounter()
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			c.Inc()
		}
	})

	runtime.KeepAlive(c.Load())
}

func BenchmarkInc_Parallel_Atomic(b *testing.B) {
	c := NewAtomicCounter()
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			c.Inc()
		}
	})

	runtime.KeepAlive(c.Load())
}

// ---- Parallel with sharding ----
//
// Each worker goroutine picks a stable shard once.
// This often outperforms a single global atomic under heavy contention.

func BenchmarkInc_Parallel_ShardedAtomic_64(b *testing.B) {
	c := NewShardedAtomicCounter(64)
	var gid atomic.Uint64

	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		// stable "worker id" -> stable shard
		shard := gid.Add(1) - 1
		for pb.Next() {
			c.IncAt(shard)
		}
	})

	runtime.KeepAlive(c.Load())
}
