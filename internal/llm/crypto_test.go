package llm

import (
	"bytes"
	"testing"
)

func TestSealOpenRoundTrip(t *testing.T) {
	secret := "this-is-a-long-enough-jwt-secret-ok!"
	plain := []byte("sk-very-secret-api-key")
	ct, err := Seal(plain, secret)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(ct, plain) {
		t.Error("plaintext leaked into ciphertext")
	}
	got, err := Open(ct, secret)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plain) {
		t.Errorf("got %q, want %q", got, plain)
	}
}

func TestOpenWrongSecret(t *testing.T) {
	ct, _ := Seal([]byte("hello"), "secret-a-a-a-a-a-a-a-a-a-a-a-a-a-a-a-!")
	_, err := Open(ct, "different-secret-b-b-b-b-b-b-b-b-b-b-b-!")
	if err == nil {
		t.Error("expected decryption to fail with wrong secret")
	}
}
