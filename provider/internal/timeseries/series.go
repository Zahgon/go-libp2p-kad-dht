package timeseries

import (
	"sync"
	"time"

	"github.com/gammazero/deque"
)

// Numeric represents types that can be used in mathematical operations.
type Numeric interface {
	~int64 | ~float64
}

// timeEntry represents a timestamped value with optional weight.
type timeEntry[T Numeric] struct {
	timestamp time.Time
	value     T
	weight    int
}

// TimeSeries maintains a time-windowed series of numeric values with optional weights.
// It automatically removes entries older than the retention period.
type TimeSeries[T Numeric] struct {
	mutex     sync.Mutex
	data      deque.Deque[timeEntry[T]]
	retention time.Duration
	weighted  bool // whether this series uses weights
}

// NewTimeSeries creates a new TimeSeries for the given numeric type with the specified retention period.
func NewTimeSeries[T Numeric](retention time.Duration) TimeSeries[T] {
	_ = "STUB: not implemented"
	return nil
}

// NewWeightedTimeSeries creates a new TimeSeries that supports weighted values.
func NewWeightedTimeSeries[T Numeric](retention time.Duration) TimeSeries[T] {
	_ = "STUB: not implemented"
	return nil
}

// Add records a new value with the current timestamp and weight 1.
func (t *TimeSeries[T]) Add(value T) { _ = "STUB: not implemented"; return }

// AddWeighted records a new value with the current timestamp and specified weight.
// For non-weighted series, the weight parameter is ignored.
func (t *TimeSeries[T]) AddWeighted(value T, weight int) { _ = "STUB: not implemented"; return }

// Sum returns the sum of all values within the retention window.
// For weighted series, returns the weighted sum (sum of value * weight).
func (t *TimeSeries[T]) Sum() T { _ = "STUB: not implemented"; return *new(T) }

// sumUnlocked returns the sum without acquiring the mutex.
// The caller must hold the mutex.
func (t *TimeSeries[T]) sumUnlocked() T { _ = "STUB: not implemented"; return *new(T) }

// Avg returns the average of all values within the retention window.
// For weighted series, returns the weighted average (weighted sum / total weight).
// For non-weighted series, returns the arithmetic mean.
func (t *TimeSeries[T]) Avg() float64 { _ = "STUB: not implemented"; return 0 }

// Count returns the number of entries within the retention window.
func (t *TimeSeries[T]) Count() int { _ = "STUB: not implemented"; return 0 }

// gc removes entries older than the retention period.
// The caller must hold the mutex.
func (t *TimeSeries[T]) gc(now time.Time) { _ = "STUB: not implemented"; return }

// IntTimeSeries is a convenience type alias for TimeSeries[int64].
type IntTimeSeries = TimeSeries[int64]

// FloatTimeSeries is a convenience type alias for TimeSeries[float64] with weighted support.
type FloatTimeSeries = TimeSeries[float64]

// NewIntTimeSeries creates a new TimeSeries for int64 values with the specified retention period.
// This is a convenience constructor for backward compatibility.
func NewIntTimeSeries(retention time.Duration) IntTimeSeries {
	_ = "STUB: not implemented"
	return *new(IntTimeSeries)
}

// NewFloatTimeSeries creates a new weighted TimeSeries for float64 values with the specified retention period.
// This series supports weighted values and calculates weighted averages.
// This is a convenience constructor for backward compatibility.
func NewFloatTimeSeries(retention time.Duration) FloatTimeSeries {
	_ = "STUB: not implemented"
	return *new(FloatTimeSeries)
}
