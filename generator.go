package main

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
)

const (
	// DefaultCharset is the character set used when no custom set is supplied.
	DefaultCharset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()-_=+"
	// MinLength is the shortest password the CLI accepts.
	MinLength = 4
	// MaxLength is the longest password the CLI accepts.
	MaxLength = 256
)

var (
	// ErrLength reports a length outside the supported range.
	ErrLength = errors.New("length out of range")
	// ErrCharset reports a charset with fewer than two distinct characters.
	ErrCharset = errors.New("charset too small")
)

// Generate returns a deterministic password drawn from charset.
func Generate(length int, seed int64, charset string) (string, error) {
	if length < MinLength || length > MaxLength {
		return "", fmt.Errorf("%w: must be between %d and %d", ErrLength, MinLength, MaxLength)
	}

	chars := []rune(strings.TrimSpace(charset))
	if len(chars) < 2 {
		return "", fmt.Errorf("%w: need at least two characters", ErrCharset)
	}

	unique := make([]rune, 0, len(chars))
	seen := make(map[rune]struct{}, len(chars))
	for _, ch := range chars {
		if _, ok := seen[ch]; ok {
			continue
		}
		seen[ch] = struct{}{}
		unique = append(unique, ch)
	}
	if len(unique) < 2 {
		return "", fmt.Errorf("%w: need at least two distinct characters", ErrCharset)
	}

	rng := rand.New(rand.NewSource(seed))
	out := make([]rune, length)
	for i := range out {
		out[i] = unique[rng.Intn(len(unique))]
	}
	return string(out), nil
}
