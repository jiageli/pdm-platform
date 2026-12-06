package integration

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strconv"
	"time"
)

// SignBody returns the platform HMAC over "<timestamp>.<body>". The same
// canonical string is verified by the integration middleware.
func SignBody(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifySignature is constant-time and never logs the secret or body.
func VerifySignature(secret, timestamp, signature string, body []byte) bool {
	if secret == "" || signature == "" {
		return false
	}
	want := SignBody(secret, timestamp, body)
	return subtle.ConstantTimeCompare([]byte(want), []byte(signature)) == 1
}

// TimestampFresh enforces the ±300s replay window.
func TimestampFresh(raw string, now time.Time) bool {
	ts, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return false
	}
	at := time.Unix(ts, 0)
	delta := now.Sub(at)
	return delta >= -300*time.Second && delta <= 300*time.Second
}

// TokenEqual is the constant-time platform token comparison.
func TokenEqual(want, got string) bool {
	if want == "" || got == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(want), []byte(got)) == 1
}
