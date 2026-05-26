package resilient

import (
	"context"
	"sync"
	"time"

	"github.com/HdrHistogram/hdrhistogram-go"
)

// Hedger keeps track of durations and triggers hedges after the given quantile duration.
type Hedger struct {
	hist        *hdrhistogram.Histogram
	percentiles []float64
	initial     time.Duration
	mx          sync.RWMutex
}

// NewHedger returns a hedger with the given quantile.
func NewHedger(percentiles []float64, initial time.Duration) *Hedger {
	_ = "STUB: not implemented"
	return nil
}

// Size returns the amount of times a hedge channel will be triggered.
func (h *Hedger) Size() int { _ = "STUB: not implemented"; return 0 }

// Observe adds the duration to be used in hedge duration calculation.
func (h *Hedger) Observe(d time.Duration) error { _ = "STUB: not implemented"; return nil }

// Channel returns a channel which tirggers after the percentile hedge durations.
func (h *Hedger) Channel(ctx context.Context) <-chan any { _ = "STUB: not implemented"; return nil }
