package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	totpPeriod = 30
	totpDigits = 6
)

var b32NoPad = base32.StdEncoding.WithPadding(base32.NoPadding)

// GenerateTOTPSecret creates a 20-byte random secret encoded in unpadded Base32.
func GenerateTOTPSecret() (string, error) {
	raw := make([]byte, 20)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return b32NoPad.EncodeToString(raw), nil
}

// BuildOTPAuthURL formats an otpauth:// URI compatible with Google Authenticator / Authy.
func BuildOTPAuthURL(issuer, username, secret string) string {
	label := url.PathEscape(issuer + ":" + username)
	q := url.Values{}
	q.Set("secret", secret)
	q.Set("issuer", issuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", "6")
	q.Set("period", "30")
	return "otpauth://totp/" + label + "?" + q.Encode()
}

// GenerateTOTPCode computes the 6-digit RFC 6238 TOTP code for timestamp t.
func GenerateTOTPCode(secret string, t time.Time) (string, error) {
	norm := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	key, err := b32NoPad.DecodeString(norm)
	if err != nil {
		return "", fmt.Errorf("invalid base32 totp secret: %w", err)
	}

	counter := uint64(t.Unix() / totpPeriod)
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)

	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	binCode := (uint32(sum[offset]&0x7f) << 24) |
		(uint32(sum[offset+1]) << 16) |
		(uint32(sum[offset+2]) << 8) |
		uint32(sum[offset+3])

	otp := binCode % 1000000
	return fmt.Sprintf("%06d", otp), nil
}

// VerifyTOTP checks a 6-digit code against the current, previous, and next 30s windows.
func VerifyTOTP(secret, code string, now time.Time) bool {
	cleaned := strings.TrimSpace(code)
	if len(cleaned) != totpDigits {
		return false
	}
	for _, delta := range []time.Duration{-totpPeriod * time.Second, 0, totpPeriod * time.Second} {
		expected, err := GenerateTOTPCode(secret, now.Add(delta))
		if err != nil {
			return false
		}
		if subtle.ConstantTimeCompare([]byte(cleaned), []byte(expected)) == 1 {
			return true
		}
	}
	return false
}
