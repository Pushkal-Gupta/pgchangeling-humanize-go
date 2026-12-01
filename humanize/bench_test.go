package humanize

import (
	"math/big"
	"testing"
)

func BenchmarkIntword(b *testing.B) {
	v := new(big.Int).SetInt64(123456789012)
	for i := 0; i < b.N; i++ {
		_, _ = Intword(v, "%.1f")
	}
}

func BenchmarkNaturalsize(b *testing.B) {
	v := new(big.Int).SetInt64(123456789012)
	for i := 0; i < b.N; i++ {
		_, _ = Naturalsize(v, false, false, "%.1f")
	}
}
