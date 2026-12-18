package crypto

import "testing"

func TestEncryptDecryptRoundTrip(t *testing.T) {
	c := NewCipher("super-secret-app-key-for-testing-123456")

	cases := []string{
		"",
		"admin123",
		"s3nh@!#$%&*()+=/c0mpl3x",
		"unicode-chave-áéíóú-ç",
	}

	for _, tc := range cases {
		enc, err := c.Encrypt(tc)
		if err != nil {
			t.Fatalf("Encrypt(%q) failed: %v", tc, err)
		}
		if tc == "" && enc != "" {
			t.Fatalf("expected empty encrypted output for empty input, got %q", enc)
		}
		dec, err := c.Decrypt(enc)
		if err != nil {
			t.Fatalf("Decrypt(%q) failed: %v", enc, err)
		}
		if dec != tc {
			t.Fatalf("round-trip mismatch: got %q want %q", dec, tc)
		}
	}
}

func TestDecryptWithWrongKeyFails(t *testing.T) {
	c1 := NewCipher("first-secret-key-1234567890")
	c2 := NewCipher("second-secret-key-1234567890")

	enc, err := c1.Encrypt("camera-password")
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}
	if _, err := c2.Decrypt(enc); err == nil {
		t.Fatal("expected decryption with wrong key to fail")
	}
}
