// Package signature verifies GitHub webhook HMAC-SHA256 signatures.
// Always verify over the raw request body before trusting parsed JSON.
// Source: https://docs.github.com/en/webhooks/using-webhooks/validating-webhook-deliveries
package signature

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrInvalidSignature is returned when the header does not match the body MAC.
	ErrInvalidSignature = errors.New("invalid webhook signature")
	// ErrMissingSignature is returned when the header is empty or malformed.
	ErrMissingSignature = errors.New("missing or malformed X-Hub-Signature-256")
)

const prefix = "sha256="

// VerifyHubSignature256 checks header "sha256=<hex>" against HMAC-SHA256(secret, body).
// Comparison is constant-time. body must be the raw request bytes (never re-marshaled JSON).
func VerifyHubSignature256(secret []byte, body []byte, header string) error {
	if secret == nil {
		secret = []byte{}
	}
	if !strings.HasPrefix(header, prefix) {
		return ErrMissingSignature
	}
	gotHex := strings.TrimPrefix(header, prefix)
	if gotHex == "" {
		return ErrMissingSignature
	}
	// Decode provided hex so length mismatches still use constant-time compare on digests.
	got, err := hex.DecodeString(gotHex)
	if err != nil {
		return fmt.Errorf("%w: hex decode: %v", ErrInvalidSignature, err)
	}

	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(body)
	expected := mac.Sum(nil)

	if subtle.ConstantTimeCompare(expected, got) != 1 {
		return ErrInvalidSignature
	}
	return nil
}
