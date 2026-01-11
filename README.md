# mutex-vs-atomic (Go)

A tiny, reproducible benchmark suite showing when a `sync.Mutex` vs `sync/atomic` counter wins, including a sharded-atomic variant.

## Run

```bash
go test ./... -run=^$ -bench=BenchmarkInc_ -benchmem
```

Or run the helper script (saves results under `bench/`):

```bash
bash scripts/bench.sh
```

## What to look for

- **Serial**: atomic is usually faster than an uncontended mutex.
- **Parallel**: a single global counter becomes a hotspot; **sharding** can help.

> Note: the module path in `go.mod` is a placeholder; update it to your GitHub repo path if you publish.
