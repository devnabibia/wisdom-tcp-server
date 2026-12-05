package client

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/Zmey56/wisdom-tcp-server/internal/server"
	"github.com/Zmey56/wisdom-tcp-server/pkg/pow"
	"github.com/Zmey56/wisdom-tcp-server/pkg/wisdom"
)

func TestFetchWisdomWithAuthentication(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	srv := server.NewServer(pow.PoWImpl{Difficulty: 2}, wisdom.WisdomImpl{})
	srv.AuthToken = "sdk-test-token"
	go func() {
		conn, err := listener.Accept()
		if err == nil {
			srv.HandleConnection(conn)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	quote, err := FetchWisdom(ctx, Config{
		Address: listener.Addr().String(),
		Token:   "sdk-test-token",
	})
	if err != nil {
		t.Fatalf("FetchWisdom: %v", err)
	}
	if quote == "" {
		t.Fatal("expected a wisdom quote")
	}
}

func TestFetchWisdomRequiresToken(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	srv := server.NewServer(pow.PoWImpl{}, wisdom.WisdomImpl{})
	srv.AuthToken = "required-token"
	go func() {
		conn, err := listener.Accept()
		if err == nil {
			srv.HandleConnection(conn)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = FetchWisdom(ctx, Config{Address: listener.Addr().String()})
	if err == nil {
		t.Fatal("expected missing-token error")
	}
}
