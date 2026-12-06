package integration

import (
	"testing"
	"time"
)

func TestSignAndVerify(t *testing.T) {
	secret := "test-signing-secret"
	ts := "1700000000"
	body := []byte(`{"a":1}`)
	sig := SignBody(secret, ts, body)
	if !VerifySignature(secret, ts, sig, body) {
		t.Fatal("valid signature rejected")
	}
	if VerifySignature(secret, ts, sig, []byte(`{"a":2}`)) {
		t.Fatal("tampered body accepted")
	}
	if VerifySignature("other", ts, sig, body) {
		t.Fatal("wrong secret accepted")
	}
	if VerifySignature(secret, ts, "", body) {
		t.Fatal("empty signature accepted")
	}
}

func TestTimestampFresh(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	if !TimestampFresh("1700000000", now) {
		t.Fatal("current timestamp rejected")
	}
	if !TimestampFresh("1700000300", now) {
		t.Fatal("+300s boundary rejected")
	}
	if TimestampFresh("1699999699", now) {
		t.Fatal("-301s replay accepted")
	}
	if TimestampFresh("not-a-number", now) {
		t.Fatal("garbage timestamp accepted")
	}
}

func TestTokenEqual(t *testing.T) {
	if !TokenEqual("abc", "abc") {
		t.Fatal("equal token rejected")
	}
	if TokenEqual("abc", "abd") || TokenEqual("", "") || TokenEqual("abc", "") {
		t.Fatal("token comparison not strict")
	}
}
