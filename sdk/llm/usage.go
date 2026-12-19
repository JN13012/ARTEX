package llm

import "errors"

// Usage is a cumulative token snapshot and stream event for one invocation.
// Nil means unavailable, including for JSON null. A pointer to zero is a
// reported zero. Cache read and write counts are subsets of input tokens.
type Usage struct {
	InputTokens      *uint64 `json:"input_tokens,omitempty"`
	OutputTokens     *uint64 `json:"output_tokens,omitempty"`
	CacheReadTokens  *uint64 `json:"cache_read_tokens,omitempty"`
	CacheWriteTokens *uint64 `json:"cache_write_tokens,omitempty"`
}

// Validate checks known cache counters against known total input.
func (u Usage) Validate() error {
	if u.InputTokens != nil && (exceeds(u.CacheReadTokens, *u.InputTokens) || exceeds(u.CacheWriteTokens, *u.InputTokens)) {
		return errors.New("llm: cache usage exceeds input usage")
	}
	return nil
}

func exceeds(count *uint64, limit uint64) bool { return count != nil && *count > limit }

// MergeSnapshot merges cumulative reports from the same invocation, taking
// the largest known value of each counter. Repeated reports and partial echoes
// are idempotent. Convert increments to cumulative counts at their source.
// The result owns its counters. Invalid inputs return an error.
func (u Usage) MergeSnapshot(next Usage) (Usage, error) {
	if err := u.Validate(); err != nil {
		return Usage{}, err
	}
	if err := next.Validate(); err != nil {
		return Usage{}, err
	}
	merged := Usage{
		InputTokens:      maxReported(u.InputTokens, next.InputTokens),
		OutputTokens:     maxReported(u.OutputTokens, next.OutputTokens),
		CacheReadTokens:  maxReported(u.CacheReadTokens, next.CacheReadTokens),
		CacheWriteTokens: maxReported(u.CacheWriteTokens, next.CacheWriteTokens),
	}
	if err := merged.Validate(); err != nil {
		return Usage{}, err
	}
	return merged, nil
}

func maxReported(a, b *uint64) *uint64 {
	if a == nil || (b != nil && *b > *a) {
		a = b
	}
	if a == nil {
		return nil
	}
	value := *a
	return &value
}
