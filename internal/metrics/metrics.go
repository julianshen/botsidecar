// Package metrics holds process counters named in PRD §6.
// Values can be scraped later; for v1 they are also useful in tests and logs.
package metrics

import (
	"sync/atomic"
	"time"
)

// Counters are process-wide. Names mirror PRD §6 / structured log fields.
var (
	RejectedBadSignature   atomic.Uint64
	DroppedNotAllowlisted  atomic.Uint64
	Published              atomic.Uint64
	AcceptedAllowlisted    atomic.Uint64
	PublishErrors          atomic.Uint64
)

// ObserveHandler returns the handler duration in milliseconds for structured logs
// (handler_duration_ms). Callers are responsible for emitting the metric/log line.
func ObserveHandler(d time.Duration) int64 {
	return d.Milliseconds()
}
