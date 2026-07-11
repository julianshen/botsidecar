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

// ObserveHandler records a handler duration. v1 stores last duration only for tests;
// production can log handler_duration_ms from the returned value.
func ObserveHandler(d time.Duration) int64 {
	return d.Milliseconds()
}
