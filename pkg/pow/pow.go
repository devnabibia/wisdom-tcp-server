package pow

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

const (
	defaultDifficulty = 3
	maxDifficulty     = 6
)

type PoW interface {
	GenerateChallenge() (string, string)
	VerifyPoW(seed, proof string) bool
}

type PoWImpl struct {
	Difficulty int
}

func (p PoWImpl) difficulty() int {
	if p.Difficulty < 1 || p.Difficulty > maxDifficulty {
		return defaultDifficulty
	}
	return p.Difficulty
}

// GenerateChallenge creates an unpredictable challenge seed using crypto/rand.
func (p PoWImpl) GenerateChallenge() (string, string) {
	seedBytes := make([]byte, 24)
	if _, err := rand.Read(seedBytes); err != nil {
		panic(fmt.Errorf("generate proof-of-work challenge: %w", err))
	}
	return hex.EncodeToString(seedBytes), strings.Repeat("0", p.difficulty())
}

// VerifyPoW checks that SHA-256(seed + proof) has the required leading zeroes.
func (p PoWImpl) VerifyPoW(seed, proof string) bool {
	if seed == "" || proof == "" || len(seed) > 128 || len(proof) > 128 {
		return false
	}
	sum := sha256.Sum256([]byte(seed + proof))
	prefix := strings.Repeat("0", p.difficulty())
	return strings.HasPrefix(hex.EncodeToString(sum[:]), prefix)
}
