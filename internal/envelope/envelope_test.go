package envelope

import (
	"encoding/json"
	"testing"
)

func TestSubject_PullRequest_AC51(t *testing.T) {
	// AC-5.1
	s, err := Subject("pull_request")
	if err != nil {
		t.Fatal(err)
	}
	if s != "github.webhook.pull_request" {
		t.Fatalf("AC-5.1: got %q", s)
	}
}

func TestEnvelope_JSONRoundTrip_AC53(t *testing.T) {
	// AC-5.3
	in := Envelope{
		Event:      "push",
		Delivery:   "uuid-1",
		HookID:     "42",
		Repository: "acme/widgets",
		Payload:    json.RawMessage(`{"repository":{"full_name":"acme/widgets"}}`),
	}
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out Envelope
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if out.Event != in.Event || out.Delivery != in.Delivery || out.Repository != in.Repository {
		t.Fatalf("AC-5.3: fields not preserved: %+v", out)
	}
	if !json.Valid(out.Payload) {
		t.Fatal("AC-5.3: payload not valid JSON")
	}
}

func TestSubject_EmptyAndInvalid_AC_Review(t *testing.T) {
	// Review gap: subject injection / empty event
	if _, err := Subject(""); err == nil {
		t.Fatal("empty event should fail")
	}
	for _, bad := range []string{"pull request", "a.b", "x>y", "a\nb"} {
		if _, err := Subject(bad); err == nil {
			t.Fatalf("expected reject for %q", bad)
		}
	}
}
