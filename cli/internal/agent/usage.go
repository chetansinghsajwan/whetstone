package agent

// Usage is the tokens a model call used, as Claude Code reports them.
type Usage struct {
	// Input is prompt tokens that were not cached.
	Input int64
	// CacheWrite is prompt tokens written to the cache.
	CacheWrite int64
	// CacheRead is prompt tokens read from the cache.
	CacheRead int64
	// Output is tokens the model wrote.
	Output int64
}

// New is the tokens that were not read back from the cache: the real size of the work. Each turn
// of an agent re-sends the whole conversation and the cached part is counted again as a cache
// read, so CacheRead grows with the number of turns, not with the amount of work.
func (u Usage) New() int64 {
	return u.Input + u.CacheWrite + u.Output
}

// Add returns the field-by-field sum of two usages.
func (u Usage) Add(other Usage) Usage {
	return Usage{
		Input:      u.Input + other.Input,
		CacheWrite: u.CacheWrite + other.CacheWrite,
		CacheRead:  u.CacheRead + other.CacheRead,
		Output:     u.Output + other.Output,
	}
}
