// Package envelope defines the NATS message body and subject helper for GitHub webhook deliveries.
package envelope

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Envelope is the JSON body published to NATS.
type Envelope struct {
	Event      string          `json:"event"`
	Delivery   string          `json:"delivery"`
	HookID     string          `json:"hook_id,omitempty"`
	Repository string          `json:"repository"`
	Payload    json.RawMessage `json:"payload"`
}

// Subject returns "github.webhook.<event>". Event must be non-empty.
func Subject(event string) (string, error) {
	event = strings.TrimSpace(event)
	if event == "" {
		return "", fmt.Errorf("event name is required")
	}
	// Prevent subject injection via spaces/newlines; GitHub event names are tokens.
	if strings.ContainsAny(event, " \t\r\n.>") {
		return "", fmt.Errorf("invalid event name %q", event)
	}
	return "github.webhook." + event, nil
}
