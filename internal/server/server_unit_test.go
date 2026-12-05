package server

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Zmey56/wisdom-tcp-server/pkg/pow"
	"github.com/Zmey56/wisdom-tcp-server/pkg/wisdom"
)

func TestHandleConnectionValidProofReturnsWisdom(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	srv := NewServer(pow.PoWImpl{}, wisdom.WisdomImpl{})
	done := make(chan struct{})
	go func() {
		srv.HandleConnection(serverConn)
		close(done)
	}()

	if err := clientConn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(clientConn)
	challenge, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read challenge: %v", err)
	}

	fields := strings.Fields(challenge)
	if len(fields) != 6 {
		t.Fatalf("unexpected challenge: %q", challenge)
	}
	proof := solveTestPoW(fields[2])
	if _, err := fmt.Fprintln(clientConn, proof); err != nil {
		t.Fatalf("send proof: %v", err)
	}

	response, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read wisdom response: %v", err)
	}
	if !strings.HasPrefix(response, "Here is your wisdom: ") {
		t.Fatalf("unexpected response: %q", response)
	}
	<-done
}

func TestHandleConnectionRejectsInvalidProof(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	srv := NewServer(pow.PoWImpl{}, wisdom.WisdomImpl{})
	done := make(chan struct{})
	go func() {
		srv.HandleConnection(serverConn)
		close(done)
	}()

	if err := clientConn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(clientConn)
	if _, err := reader.ReadString('\n'); err != nil {
		t.Fatalf("read challenge: %v", err)
	}
	if _, err := fmt.Fprintln(clientConn, "not-a-valid-proof"); err != nil {
		t.Fatalf("send invalid proof: %v", err)
	}

	response, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read rejection: %v", err)
	}
	if strings.TrimSpace(response) != "Invalid PoW." {
		t.Fatalf("unexpected rejection: %q", response)
	}
	<-done
}

func solveTestPoW(seed string) string {
	for proof := uint64(0); ; proof++ {
		candidate := strconv.FormatUint(proof, 10)
		if (pow.PoWImpl{}).VerifyPoW(seed, candidate) {
			return candidate
		}
	}
}

func TestHandleConnectionTokenAuthentication(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	srv := NewServer(pow.PoWImpl{}, wisdom.WisdomImpl{})
	srv.AuthToken = "test-secret"
	done := make(chan struct{})
	go func() {
		srv.HandleConnection(serverConn)
		close(done)
	}()

	if err := clientConn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(clientConn)
	prompt, err := reader.ReadString('\n')
	if err != nil || strings.TrimSpace(prompt) != "AUTH_REQUIRED" {
		t.Fatalf("auth prompt = %q, err = %v", prompt, err)
	}
	if _, err := fmt.Fprintln(clientConn, "test-secret"); err != nil {
		t.Fatalf("send token: %v", err)
	}
	result, err := reader.ReadString('\n')
	if err != nil || strings.TrimSpace(result) != "AUTH_OK" {
		t.Fatalf("auth result = %q, err = %v", result, err)
	}
	challenge, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read challenge: %v", err)
	}
	fields := strings.Fields(challenge)
	proof := solveTestPoW(fields[2])
	if _, err := fmt.Fprintln(clientConn, proof); err != nil {
		t.Fatalf("send proof: %v", err)
	}
	response, err := reader.ReadString('\n')
	if err != nil || !strings.HasPrefix(response, "Here is your wisdom: ") {
		t.Fatalf("wisdom response = %q, err = %v", response, err)
	}
	<-done
}

func TestHandleConnectionRejectsWrongToken(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	srv := NewServer(pow.PoWImpl{}, wisdom.WisdomImpl{})
	srv.AuthToken = "correct-secret"
	done := make(chan struct{})
	go func() {
		srv.HandleConnection(serverConn)
		close(done)
	}()

	if err := clientConn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(clientConn)
	if _, err := reader.ReadString('\n'); err != nil {
		t.Fatalf("read auth prompt: %v", err)
	}
	if _, err := fmt.Fprintln(clientConn, "wrong-secret"); err != nil {
		t.Fatalf("send token: %v", err)
	}
	result, err := reader.ReadString('\n')
	if err != nil || strings.TrimSpace(result) != "AUTH_FAILED" {
		t.Fatalf("auth result = %q, err = %v", result, err)
	}
	<-done
}
