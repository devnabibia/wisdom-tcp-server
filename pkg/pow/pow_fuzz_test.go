package pow

import "testing"

func FuzzVerifyPoW(f *testing.F) {
	f.Add("0123456789abcdef", "1")
	f.Add("", "")
	f.Add("seed", "proof")
	f.Fuzz(func(t *testing.T, seed, proof string) {
		// Verification must be total for arbitrary network-controlled input.
		_ = (PoWImpl{}).VerifyPoW(seed, proof)
	})
}
