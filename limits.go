package gomcpprometheus

import (
	"errors"
	"fmt"
	"time"
)

// ErrLimitExceeded is returned when a query violates a configured limit.
var ErrLimitExceeded = errors.New("gomcpprometheus: query limit exceeded")

// Limits bounds what an agent may ask Prometheus for.
type Limits struct {
	// MaxRange is the longest allowed query range.
	MaxRange time.Duration
	// MinStep is the finest allowed resolution step.
	MinStep time.Duration
	// MaxSeries is the maximum estimated number of series returned.
	MaxSeries int
}

// DefaultLimits returns conservative default limits.
func DefaultLimits() Limits {
	return Limits{MaxRange: 24 * time.Hour, MinStep: 15 * time.Second, MaxSeries: 1000}
}

// CheckRange verifies that a range and step respect the limits.
func (l Limits) CheckRange(rng, step time.Duration) error {
	if rng <= 0 {
		return fmt.Errorf("%w: range must be positive", ErrLimitExceeded)
	}
	if rng > l.MaxRange {
		return fmt.Errorf("%w: range %s exceeds %s", ErrLimitExceeded, rng, l.MaxRange)
	}
	if step < l.MinStep {
		return fmt.Errorf("%w: step %s finer than minimum %s", ErrLimitExceeded, step, l.MinStep)
	}
	if step > rng {
		return fmt.Errorf("%w: step %s larger than range %s", ErrLimitExceeded, step, rng)
	}
	return nil
}

// CheckSeries verifies that an estimated series count is within the limit.
func (l Limits) CheckSeries(estimate int) error {
	if estimate < 0 {
		return fmt.Errorf("%w: negative series estimate", ErrLimitExceeded)
	}
	if estimate > l.MaxSeries {
		return fmt.Errorf("%w: %d series exceeds %d", ErrLimitExceeded, estimate, l.MaxSeries)
	}
	return nil
}
