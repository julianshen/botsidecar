package signature

import (
	"testing"
)

// GitHub golden vector from:
// https://docs.github.com/en/webhooks/using-webhooks/validating-webhook-deliveries

func TestVerifyHubSignature256_GoldenVector_AC21(t *testing.T) {
	// AC-2.1
	secret := []byte("It's a Secret to Everybody")
	body := []byte("Hello, World!")
	header := "sha256=757107ea0eb2509fc211221cce984b8a37570b6d7586c22c46f4379c8b043e17"
	if err := VerifyHubSignature256(secret, body, header); err != nil {
		t.Fatalf("AC-2.1: expected nil, got %v", err)
	}
}

func TestVerifyHubSignature256_WrongSecretOrBody_AC22(t *testing.T) {
	// AC-2.2
	secret := []byte("It's a Secret to Everybody")
	body := []byte("Hello, World!")
	header := "sha256=757107ea0eb2509fc211221cce984b8a37570b6d7586c22c46f4379c8b043e17"

	if err := VerifyHubSignature256([]byte("wrong secret"), body, header); err == nil {
		t.Fatal("AC-2.2: wrong secret should fail")
	}
	if err := VerifyHubSignature256(secret, []byte("Hello, World?"), header); err == nil {
		t.Fatal("AC-2.2: mutated body should fail")
	}
}

func TestVerifyHubSignature256_MissingPrefix_AC23(t *testing.T) {
	// AC-2.3
	secret := []byte("It's a Secret to Everybody")
	body := []byte("Hello, World!")

	if err := VerifyHubSignature256(secret, body, ""); err == nil {
		t.Fatal("AC-2.3: empty header should fail")
	}
	if err := VerifyHubSignature256(secret, body, "757107ea0eb2509fc211221cce984b8a37570b6d7586c22c46f4379c8b043e17"); err == nil {
		t.Fatal("AC-2.3: missing sha256= prefix should fail")
	}
	if err := VerifyHubSignature256(secret, body, "sha1=deadbeef"); err == nil {
		t.Fatal("AC-2.3: wrong algorithm prefix should fail")
	}
}
