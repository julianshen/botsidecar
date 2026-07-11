package main

import (
	"fmt"
	"strings"

	"github.com/julianshen/botsidecar/internal/metrics"
)

func renderMetrics() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# TYPE botsidecar_webhook_rejected_bad_signature_total counter\n")
	fmt.Fprintf(&b, "botsidecar_webhook_rejected_bad_signature_total %d\n", metrics.RejectedBadSignature.Load())
	fmt.Fprintf(&b, "# TYPE botsidecar_webhook_dropped_not_allowlisted_total counter\n")
	fmt.Fprintf(&b, "botsidecar_webhook_dropped_not_allowlisted_total %d\n", metrics.DroppedNotAllowlisted.Load())
	fmt.Fprintf(&b, "# TYPE botsidecar_webhook_published_total counter\n")
	fmt.Fprintf(&b, "botsidecar_webhook_published_total %d\n", metrics.Published.Load())
	fmt.Fprintf(&b, "# TYPE botsidecar_webhook_accepted_allowlisted_total counter\n")
	fmt.Fprintf(&b, "botsidecar_webhook_accepted_allowlisted_total %d\n", metrics.AcceptedAllowlisted.Load())
	fmt.Fprintf(&b, "# TYPE botsidecar_webhook_publish_errors_total counter\n")
	fmt.Fprintf(&b, "botsidecar_webhook_publish_errors_total %d\n", metrics.PublishErrors.Load())
	return b.String()
}
