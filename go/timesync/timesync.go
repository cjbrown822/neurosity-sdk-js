// Package timesync tracks the client-device clock offset by dispatching a
// "timesync" action in a 100-sample initial burst then once every minute,
// filtering outliers, and exposing a rolling average offset. Ported from
// src/timesync/Timesync.ts.
package timesync

import (
	"context"
	"math"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// GetDeviceTime dispatches a timesync action and returns the device-reported
// epoch-millis timestamp.
type GetDeviceTime func(ctx context.Context) (int64, error)

// Options configure a Timesync instance.
type Options struct {
	// BufferSize is the window for outlier filtering. JS default: 100.
	BufferSize int
	// UpdateInterval is the cadence for post-burst samples. JS default: 1 min.
	UpdateInterval time.Duration
	// GetDeviceTime dispatches the on-device timesync action.
	GetDeviceTime GetDeviceTime
}

// Timesync publishes a rolling offset between client and device clocks.
type Timesync struct {
	opts Options

	mu      sync.Mutex
	samples []int64
	offset  atomic.Int64
}

// New returns a stopped Timesync. Call Start(ctx) to begin sampling.
func New(opts Options) *Timesync {
	if opts.BufferSize == 0 {
		opts.BufferSize = 100
	}
	if opts.UpdateInterval == 0 {
		opts.UpdateInterval = time.Minute
	}
	return &Timesync{opts: opts}
}

// Offset returns the current estimated offset in milliseconds.
func (t *Timesync) Offset() int64 { return t.offset.Load() }

// Timestamp returns Now + offset, in epoch milliseconds.
func (t *Timesync) Timestamp() int64 {
	return time.Now().UnixMilli() + t.offset.Load()
}

// Start begins sampling until ctx is cancelled. The initial burst dispatches
// BufferSize timesync actions back-to-back, then one every UpdateInterval.
func (t *Timesync) Start(ctx context.Context) {
	go func() {
		// Initial burst.
		for i := 0; i < t.opts.BufferSize; i++ {
			if ctx.Err() != nil {
				return
			}
			t.sampleOnce(ctx)
		}
		ticker := time.NewTicker(t.opts.UpdateInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				t.sampleOnce(ctx)
			}
		}
	}()
}

// sampleOnce dispatches a single timesync action and folds the resulting
// offset into the sliding window.
func (t *Timesync) sampleOnce(ctx context.Context) {
	reqStart := time.Now().UnixMilli()
	serverTime, err := t.opts.GetDeviceTime(ctx)
	if err != nil {
		return
	}
	respEnd := time.Now().UnixMilli()
	oneWay := (respEnd - reqStart) / 2
	offset := respEnd - oneWay - serverTime

	t.mu.Lock()
	t.samples = append(t.samples, offset)
	if len(t.samples) > t.opts.BufferSize {
		t.samples = t.samples[len(t.samples)-t.opts.BufferSize:]
	}
	filtered := filterOutliers(t.samples)
	avg := average(filtered)
	t.mu.Unlock()
	t.offset.Store(avg)
}

// filterOutliers removes samples more than 1.5 IQRs from the nearer quartile —
// the same boundary the npm `outliers` package uses.
func filterOutliers(in []int64) []int64 {
	if len(in) < 4 {
		return in
	}
	sorted := make([]int64, len(in))
	copy(sorted, in)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	q1 := sorted[len(sorted)/4]
	q3 := sorted[(3*len(sorted))/4]
	iqr := q3 - q1
	lo := q1 - int64(math.Round(1.5*float64(iqr)))
	hi := q3 + int64(math.Round(1.5*float64(iqr)))
	out := in[:0:0]
	for _, v := range in {
		if v >= lo && v <= hi {
			out = append(out, v)
		}
	}
	return out
}

func average(xs []int64) int64 {
	if len(xs) == 0 {
		return 0
	}
	var sum int64
	for _, v := range xs {
		sum += v
	}
	return int64(math.Round(float64(sum) / float64(len(xs))))
}
