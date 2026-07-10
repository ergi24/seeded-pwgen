package main

import (
	"errors"
	"strings"
	"testing"
)

func TestGenerateDeterministic(t *testing.T) {
	first, err := Generate(20, 3, DefaultCharset)
	if err != nil {
		t.Fatalf("first Generate returned error: %v", err)
	}
	second, err := Generate(20, 3, DefaultCharset)
	if err != nil {
		t.Fatalf("second Generate returned error: %v", err)
	}
	if first != second {
		t.Fatalf("same seed produced different passwords: %q and %q", first, second)
	}
}

func TestGenerateDifferentSeeds(t *testing.T) {
	first, err := Generate(24, 3, DefaultCharset)
	if err != nil {
		t.Fatalf("first Generate returned error: %v", err)
	}
	second, err := Generate(24, 4, DefaultCharset)
	if err != nil {
		t.Fatalf("second Generate returned error: %v", err)
	}
	if first == second {
		t.Fatal("different seeds produced the same password")
	}
}

func TestGenerateUsesOnlyCharset(t *testing.T) {
	charset := "abc123"
	password, err := Generate(32, 7, charset)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	for _, ch := range password {
		if !strings.ContainsRune(charset, ch) {
			t.Fatalf("password contains rune %q outside charset", ch)
		}
	}
}

func TestGenerateRejectsBadLength(t *testing.T) {
	_, err := Generate(MinLength-1, 1, DefaultCharset)
	if !errors.Is(err, ErrLength) {
		t.Fatalf("error = %v, want ErrLength", err)
	}
	_, err = Generate(MaxLength+1, 1, DefaultCharset)
	if !errors.Is(err, ErrLength) {
		t.Fatalf("error = %v, want ErrLength", err)
	}
}

func TestGenerateRejectsSmallCharset(t *testing.T) {
	_, err := Generate(8, 1, "a")
	if !errors.Is(err, ErrCharset) {
		t.Fatalf("error = %v, want ErrCharset", err)
	}
	_, err = Generate(8, 1, "aa")
	if !errors.Is(err, ErrCharset) {
		t.Fatalf("error = %v, want ErrCharset", err)
	}
}
