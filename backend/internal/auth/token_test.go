package auth

import "testing"

func TestNewTokenReturnsASecretAndItsHash(t *testing.T) {
	secret, hash, err := newToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(secret) != 43 {
		t.Errorf("secret length = %d, want 43 (32 bytes, base64url)", len(secret))
	}
	if hash != hashToken(secret) {
		t.Error("returned hash is not the hash of the secret")
	}
	if hash == secret {
		t.Error("the stored value must not be the secret")
	}
}

func TestNewTokenIsRandom(t *testing.T) {
	a, _, _ := newToken()
	b, _, _ := newToken()
	if a == b {
		t.Error("two tokens are identical")
	}
}

func TestHashTokenIsStable(t *testing.T) {
	const want = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08" // sha256("test")
	if got := hashToken("test"); got != want {
		t.Errorf("hashToken() = %q, want %q", got, want)
	}
}
