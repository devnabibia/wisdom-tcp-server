package server

import (
	"bufio"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"time"

	"github.com/Zmey56/wisdom-tcp-server/pkg/pow"
	"github.com/Zmey56/wisdom-tcp-server/pkg/wisdom"
)

const (
	connectionTimeout = 15 * time.Second
	maxProofLength    = 128
	maxTokenLength    = 256
)

type Server struct {
	PoW       pow.PoW
	Wisdom    wisdom.Wisdom
	AuthToken string
}

func NewServer(powImpl pow.PoW, wisdomImpl wisdom.Wisdom) *Server {
	return &Server{PoW: powImpl, Wisdom: wisdomImpl}
}

// HandleConnection performs a bounded, optionally authenticated challenge-response exchange.
func (s *Server) HandleConnection(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(connectionTimeout))

	reader := bufio.NewReaderSize(conn, maxTokenLength+2)
	if s.AuthToken != "" {
		if _, err := fmt.Fprintln(conn, "AUTH_REQUIRED"); err != nil {
			log.Printf("write auth prompt: %v", err)
			return
		}
		tokenLine, err := reader.ReadSlice('\n')
		if err != nil || len(tokenLine) > maxTokenLength+1 {
			_, _ = fmt.Fprintln(conn, "AUTH_FAILED")
			return
		}
		token := strings.TrimSuffix(string(tokenLine), "\n")
		token = strings.TrimSuffix(token, "\r")
		if subtle.ConstantTimeCompare([]byte(token), []byte(s.AuthToken)) != 1 {
			_, _ = fmt.Fprintln(conn, "AUTH_FAILED")
			return
		}
		if _, err := fmt.Fprintln(conn, "AUTH_OK"); err != nil {
			log.Printf("write auth result: %v", err)
			return
		}
	}

	seed, prefix := s.PoW.GenerateChallenge()
	if _, err := fmt.Fprintf(conn, "Solve PoW: %s with prefix %s\n", seed, prefix); err != nil {
		log.Printf("write challenge: %v", err)
		return
	}

	proofLine, err := reader.ReadSlice('\n')
	if err != nil {
		if errors.Is(err, bufio.ErrBufferFull) {
			_, _ = fmt.Fprintln(conn, "Invalid PoW.")
		} else if !errors.Is(err, io.EOF) {
			log.Printf("read proof from %s: %v", conn.RemoteAddr(), err)
		}
		return
	}
	proof := strings.TrimSpace(string(proofLine))
	if len(proof) == 0 || len(proof) > maxProofLength {
		_, _ = fmt.Fprintln(conn, "Invalid PoW.")
		return
	}

	if !s.PoW.VerifyPoW(seed, proof) {
		_, _ = fmt.Fprintln(conn, "Invalid PoW.")
		return
	}

	if _, err := fmt.Fprintf(conn, "Here is your wisdom: %s\n", s.Wisdom.GetRandomQuote()); err != nil {
		log.Printf("write wisdom to %s: %v", conn.RemoteAddr(), err)
	}
}
