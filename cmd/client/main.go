package main

import (
	"log"
	"net"
	"os"
	"time"

	"github.com/Zmey56/wisdom-tcp-server/internal/client"
)

func main() {
	addr := os.Getenv("TCP_SERVER_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		log.Fatalf("connect to %s: %v", addr, err)
	}
	client.StartClient(conn)
}
