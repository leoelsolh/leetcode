package main

import (
	"strings"
	"testing"
)

func BenchmarkIsValid(b *testing.B) {
	s := strings.Repeat("(", 3000) + strings.Repeat(")", 3000)
	for b.Loop() {
		isValid(s)
	}
}
