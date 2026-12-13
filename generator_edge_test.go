package main

import (
	"strings"
	"testing"
)

func TestGenerateKeepsRuneLength(t *testing.T) {
	password, err := Generate(12, 4, "aé")
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	if got := len([]rune(password)); got != 12 {
		t.Fatalf("rune length = %d, want 12", got)
	}
	for _, ch := range password {
		if !strings.ContainsRune("aé", ch) {
			t.Fatalf("password contains unexpected rune %q", ch)
		}
	}
}
