package server

import (
	"bufio"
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
)

type Server struct {
	PoW    pow.PoW
	Wisdom wisdom.Wisdom
}

func NewServer(powImpl pow.PoW, wisdomImpl wisdom.Wisdom) *Server {
	return &Server{PoW: powImpl, Wisdom: wisdomImpl}
}

// HandleConnection performs a bounded challenge-response exchange with one client.
func (s *Server) HandleConnection(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(connectionTimeout))

	seed, prefix := s.PoW.GenerateChallenge()
	if _, err := fmt.Fprintf(conn, "Solve PoW: %s with prefix %s\n", seed, prefix); err != nil {
		log.Printf("write challenge: %v", err)
		return
	}

	reader := bufio.NewReaderSize(conn, maxProofLength+2)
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
