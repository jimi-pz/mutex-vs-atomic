package counter

// Counter is the minimal API we benchmark.
// It intentionally models a "hot path metrics counter".
type Counter interface {
	Inc()
	Add(delta uint64)
	Load() uint64
}
