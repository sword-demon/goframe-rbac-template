package token

import "testing"

func TestHashIsStableAndOpaque(t *testing.T) {
	first := Hash("secret-token")
	second := Hash("secret-token")
	if first != second {
		t.Fatal("hash should be deterministic")
	}
	if len(first) != 64 {
		t.Fatalf("unexpected hash length: %d", len(first))
	}
	if first == "secret-token" {
		t.Fatal("hash should not equal plaintext")
	}
}
