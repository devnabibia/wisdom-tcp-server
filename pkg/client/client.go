// Package client provides a reusable client for the Wisdom TCP protocol.
package client

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/Zmey56/wisdom-tcp-server/pkg/pow"
)

const (
	defaultTimeout = 30 * time.Second
	maxDifficulty  = 6
)

// Config controls a connection to a Wisdom TCP server.
type Config struct {
	Address   string
	Token     string
	TLSConfig *tls.Config
	Timeout   time.Duration
}

// FetchWisdom connects, optionally authenticates, solves the server's PoW
// challenge, and returns the quote. TLSConfig enables certificate-verified TLS.
func FetchWisdom(ctx context.Context, cfg Config) (string, error) {
	if cfg.Address == "" {
		return "", errors.New("server address is required")
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	dialer := &net.Dialer{Timeout: 5 * time.Second}
	var conn net.Conn
	var err error
	if cfg.TLSConfig != nil {
		tlsConfig := cfg.TLSConfig.Clone()
		if tlsConfig.MinVersion < tls.VersionTLS12 {
			tlsConfig.MinVersion = tls.VersionTLS12
		}
		conn, err = (&tls.Dialer{NetDialer: dialer, Config: tlsConfig}).DialContext(ctx, "tcp", cfg.Address)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", cfg.Address)
	}
	if err != nil {
		return "", fmt.Errorf("connect to Wisdom TCP server: %w", err)
	}
	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	stopCancel := context.AfterFunc(ctx, func() {
		_ = conn.SetDeadline(time.Now())
	})
	defer stopCancel()

	reader := bufio.NewReader(conn)
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("read server greeting: %w", err)
	}
	if strings.TrimSpace(line) == "AUTH_REQUIRED" {
		if cfg.Token == "" {
			return "", errors.New("server requires a client token")
		}
		if _, err := fmt.Fprintf(conn, "%s\n", cfg.Token); err != nil {
			return "", fmt.Errorf("send client token: %w", err)
		}
		line, err = reader.ReadString('\n')
		if err != nil {
			return "", fmt.Errorf("read authentication result: %w", err)
		}
		if strings.TrimSpace(line) != "AUTH_OK" {
			return "", errors.New("server rejected client token")
		}
		line, err = reader.ReadString('\n')
		if err != nil {
			return "", fmt.Errorf("read proof-of-work challenge: %w", err)
		}
	}

	fields := strings.Fields(line)
	if len(fields) != 6 || fields[0] != "Solve" || fields[1] != "PoW:" ||
		fields[3] != "with" || fields[4] != "prefix" {
		return "", fmt.Errorf("invalid challenge: %q", strings.TrimSpace(line))
	}
	seed := fields[2]
	if len(seed) == 0 || len(seed) > 128 {
		return "", errors.New("server supplied an invalid challenge seed")
	}
	prefix := fields[5]
	if len(prefix) < 1 || len(prefix) > maxDifficulty || strings.Trim(prefix, "0") != "" {
		return "", errors.New("server supplied an invalid proof-of-work difficulty")
	}

	proof := solve(fields[2], len(prefix))
	if proof == "" {
		return "", errors.New("unable to solve proof-of-work challenge")
	}
	if _, err := fmt.Fprintf(conn, "%s\n", proof); err != nil {
		return "", fmt.Errorf("send proof: %w", err)
	}
	response, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("read wisdom response: %w", err)
	}
	const responsePrefix = "Here is your wisdom: "
	if !strings.HasPrefix(response, responsePrefix) {
		return "", fmt.Errorf("server rejected proof: %s", strings.TrimSpace(response))
	}
	return strings.TrimSpace(strings.TrimPrefix(response, responsePrefix)), nil
}

func solve(seed string, difficulty int) string {
	impl := pow.PoWImpl{Difficulty: difficulty}
	for proof := uint64(0); proof < ^uint64(0); proof++ {
		candidate := strconv.FormatUint(proof, 10)
		if impl.VerifyPoW(seed, candidate) {
			return candidate
		}
	}
	return ""
}
