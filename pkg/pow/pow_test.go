package pow

import (
	"strings"
	"testing"
)

func TestGenerateChallenge(t *testing.T) {
	impl := PoWImpl{}
	seed1, prefix1 := impl.GenerateChallenge()
	seed2, prefix2 := impl.GenerateChallenge()
	if seed1 == "" || seed2 == "" {
		t.Fatal("challenge seeds must not be empty")
	}
	if seed1 == seed2 {
		t.Fatal("challenge seeds must be unpredictable and unique")
	}
	if prefix1 != strings.Repeat("0", defaultDifficulty) || prefix2 != prefix1 {
		t.Fatalf("unexpected challenge prefix: %q", prefix1)
	}
}

func TestVerifyPoW(t *testing.T) {
	impl := PoWImpl{}
	seed, _ := impl.GenerateChallenge()
	var proof string
	for i := 0; ; i++ {
		proof = fmtInt(i)
		if impl.VerifyPoW(seed, proof) {
			break
		}
	}
	if !impl.VerifyPoW(seed, proof) {
		t.Fatal("expected generated proof to verify")
	}
	if impl.VerifyPoW(seed, "not-a-valid-proof") {
		t.Fatal("expected invalid proof to be rejected")
	}
	if impl.VerifyPoW(seed, strings.Repeat("x", 129)) {
		t.Fatal("expected oversized proof to be rejected")
	}
	if impl.VerifyPoW(strings.Repeat("s", 129), proof) {
		t.Fatal("expected oversized seed to be rejected")
	}
	if impl.VerifyPoW("", proof) {
		t.Fatal("expected empty seed to be rejected")
	}
}

func fmtInt(i int) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	n := len(b)
	for i > 0 {
		n--
		b[n] = byte('0' + i%10)
		i /= 10
	}
	return string(b[n:])
}

func TestConfigurableDifficulty(t *testing.T) {
	impl := PoWImpl{Difficulty: 4}
	_, prefix := impl.GenerateChallenge()
	if prefix != "0000" {
		t.Fatalf("prefix = %q, want 0000", prefix)
	}
	if got := (PoWImpl{Difficulty: 99}).difficulty(); got != defaultDifficulty {
		t.Fatalf("invalid difficulty = %d, want default %d", got, defaultDifficulty)
	}
}
