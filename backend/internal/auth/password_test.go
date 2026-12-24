package auth

import (
	"errors"
	"strings"
	"testing"
	"testing/iotest"
)

func TestPasswordRoundTrip(t *testing.T) {
	hash, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Errorf("hash %q does not carry the expected parameters", hash)
	}

	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{name: "correct password", password: "correct horse battery", want: true},
		{name: "wrong password", password: "wrong horse battery", want: false},
		{name: "empty password", password: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := VerifyPassword(tt.password, hash)
			if err != nil {
				t.Fatalf("VerifyPassword() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("VerifyPassword() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHashesAreSalted(t *testing.T) {
	a, _ := HashPassword("same password")
	b, _ := HashPassword("same password")
	if a == b {
		t.Error("two hashes of the same password are identical, the salt is missing")
	}
}

func TestVerifyPasswordRejectsMalformedHashes(t *testing.T) {
	tests := []struct {
		name    string
		encoded string
	}{
		{name: "empty", encoded: ""},
		{name: "wrong algorithm", encoded: "$argon2i$v=19$m=19456,t=2,p=1$c2FsdHNhbHQ$aGFzaGhhc2g"},
		{name: "wrong field count", encoded: "$argon2id$v=19$m=19456,t=2,p=1$c2FsdA"},
		{name: "unparsable version", encoded: "$argon2id$x$m=19456,t=2,p=1$c2FsdHNhbHQ$aGFzaGhhc2g"},
		{name: "unsupported version", encoded: "$argon2id$v=1$m=19456,t=2,p=1$c2FsdHNhbHQ$aGFzaGhhc2g"},
		{name: "unparsable parameters", encoded: "$argon2id$v=19$memory$c2FsdHNhbHQ$aGFzaGhhc2g"},
		{name: "invalid salt encoding", encoded: "$argon2id$v=19$m=19456,t=2,p=1$***$aGFzaGhhc2g"},
		{name: "invalid hash encoding", encoded: "$argon2id$v=19$m=19456,t=2,p=1$c2FsdHNhbHQ$***"},
		{name: "unexpected key length", encoded: "$argon2id$v=19$m=19456,t=2,p=1$c2FsdHNhbHQ$aGFzaGhhc2g"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, err := VerifyPassword("password", tt.encoded)
			if err == nil || ok {
				t.Errorf("VerifyPassword() = (%v, %v), want (false, error)", ok, err)
			}
		})
	}
}

func TestRandomnessFailuresAreReported(t *testing.T) {
	original := randReader
	t.Cleanup(func() { randReader = original })
	randReader = iotest.ErrReader(errors.New("no entropy"))

	if _, err := HashPassword("password"); err == nil {
		t.Error("HashPassword() without entropy = nil, want error")
	}
	if _, _, err := newToken(); err == nil {
		t.Error("newToken() without entropy = nil, want error")
	}
}
