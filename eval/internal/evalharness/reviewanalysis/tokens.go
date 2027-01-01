package reviewanalysis

// Tokens are kept by kind, because each kind has its own price. CacheWrite1h is the part of CacheWrite that was cached
// for an hour. A nil *Tokens was not measured, and any sum with it is nil too.
type Tokens struct {
	UncachedInput float64 `json:"uncached_input"`
	CacheWrite    float64 `json:"cache_write"`
	CacheWrite1h  float64 `json:"cache_write_1h"`
	CacheRead     float64 `json:"cache_read"`
	Output        float64 `json:"output"`
}

func (t *Tokens) Plus(other *Tokens) *Tokens {
	if t == nil || other == nil {
		return nil
	}
	return &Tokens{
		UncachedInput: t.UncachedInput + other.UncachedInput, CacheWrite: t.CacheWrite + other.CacheWrite,
		CacheWrite1h: t.CacheWrite1h + other.CacheWrite1h, CacheRead: t.CacheRead + other.CacheRead, Output: t.Output + other.Output,
	}
}

func (t *Tokens) Times(factor float64) *Tokens {
	if t == nil {
		return nil
	}
	return &Tokens{
		UncachedInput: factor * t.UncachedInput, CacheWrite: factor * t.CacheWrite,
		CacheWrite1h: factor * t.CacheWrite1h, CacheRead: factor * t.CacheRead, Output: factor * t.Output,
	}
}

// Uncached is the study's token measure: every token that was not read from the prompt cache.
func (t *Tokens) Uncached() *float64 {
	if t == nil {
		return nil
	}
	total := t.UncachedInput + t.CacheWrite + t.Output
	return &total
}

// Total is Uncached and the tokens read from the cache.
func (t *Tokens) Total() *float64 {
	if t == nil {
		return nil
	}
	total := *t.Uncached() + t.CacheRead
	return &total
}

// Findings counts an arm's findings by what they pointed at.
type Findings struct {
	Matched     int `json:"matched"`
	PreExisting int `json:"pre_existing"`
	Unconfirmed int `json:"unconfirmed"`
}

func (f *Findings) Count(mark string) {
	switch mark {
	case "matched":
		f.Matched++
	case "pre_existing":
		f.PreExisting++
	default:
		f.Unconfirmed++
	}
}

func (f *Findings) add(other Findings) {
	f.Matched += other.Matched
	f.PreExisting += other.PreExisting
	f.Unconfirmed += other.Unconfirmed
}
