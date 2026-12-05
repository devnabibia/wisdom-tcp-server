package pow

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

const difficulty = 3

type PoW interface {
	GenerateChallenge() (string, string)
	VerifyPoW(seed, proof string) bool
}

type PoWImpl struct{}

// GenerateChallenge creates an unpredictable challenge seed using crypto/rand.
func (p PoWImpl) GenerateChallenge() (string, string) {
	seedBytes := make([]byte, 24)
	if _, err := rand.Read(seedBytes); err != nil {
		panic(fmt.Errorf("generate proof-of-work challenge: %w", err))
	}
	return hex.EncodeToString(seedBytes), strings.Repeat("0", difficulty)
}

// VerifyPoW checks that SHA-256(seed + proof) has the required leading zeroes.
func (p PoWImpl) VerifyPoW(seed, proof string) bool {
	if seed == "" || proof == "" || len(seed) > 128 || len(proof) > 128 {
		return false
	}
	sum := sha256.Sum256([]byte(seed + proof))
	return strings.HasPrefix(hex.EncodeToString(sum[:]), strings.Repeat("0", difficulty))
}
