package pow

import (
	"strconv"
	"testing"
)

func BenchmarkVerifyPoW(b *testing.B) {
	impl := PoWImpl{}
	for i := 0; i < b.N; i++ {
		_ = impl.VerifyPoW("benchmark-seed", strconv.Itoa(i))
	}
}
