package auth

import (
	"strings"
	"testing"
	"time"
)

func TestGenerateAndVerifyTOTP(t *testing.T) {
	secret, err := GenerateTOTPSecret()
	if err != nil {
		t.Fatalf("GenerateTOTPSecret failed: %v", err)
	}
	if len(secret) < 16 {
		t.Fatalf("expected >= 16-char base32 secret, got %q", secret)
	}

	now := time.Unix(1700000000, 0)
	code, err := GenerateTOTPCode(secret, now)
	if err != nil {
		t.Fatalf("GenerateTOTPCode failed: %v", err)
	}
	if !VerifyTOTP(secret, code, now) {
		t.Fatal("expected current-window code to verify")
	}
	if !VerifyTOTP(secret, code, now.Add(29*time.Second)) {
		t.Fatal("expected adjacent-window code to verify")
	}
	if VerifyTOTP(secret, "000000", now) && code != "000000" {
		t.Fatal("expected bogus code to be rejected")
	}

	uri := BuildOTPAuthURL("MyCams", "alice", secret)
	if !strings.HasPrefix(uri, "otpauth://totp/MyCams:alice?") || !strings.Contains(uri, "secret="+secret) {
		t.Fatalf("unexpected otpauth url: %q", uri)
	}
}
