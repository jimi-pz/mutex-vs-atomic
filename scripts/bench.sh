#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

mkdir -p bench
OUT="bench/results_$(date +%Y%m%d_%H%M%S).txt"

echo "Go version: $(go version)" | tee "$OUT"
echo "OS/Arch: $(go env GOOS)/$(go env GOARCH)" | tee -a "$OUT"
echo "GOMAXPROCS default: (reported per-benchmark line suffix)" | tee -a "$OUT"
echo | tee -a "$OUT"

# Run multiple counts to reduce noise; vary -cpu to show scaling.
go test ./... -run=^$ -bench=BenchmarkInc_ -benchmem -count=10 -cpu=1,2,4,8,16 | tee -a "$OUT"

echo
echo "Saved: $OUT"
echo
echo "Tip:"
echo "  go install golang.org/x/perf/cmd/benchstat@latest"
echo "  benchstat old.txt new.txt"
