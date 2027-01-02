package modelstudy

import (
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
)

// Price is in dollars for a million tokens of each kind.
type Price struct {
	Input        float64 `json:"input"`
	CacheWrite5m float64 `json:"cache_write_5m"`
	CacheWrite1h float64 `json:"cache_write_1h"`
	CacheRead    float64 `json:"cache_read"`
	Output       float64 `json:"output"`
}

func (p Price) of(tokens reviewanalysis.Tokens) float64 {
	return (p.Input*tokens.UncachedInput + p.CacheWrite5m*(tokens.CacheWrite-tokens.CacheWrite1h) + p.CacheWrite1h*tokens.CacheWrite1h +
		p.CacheRead*tokens.CacheRead + p.Output*tokens.Output) / 1_000_000
}
