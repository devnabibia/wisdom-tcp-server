package main

import (
	"crypto/tls"
	"fmt"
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

	dialer := &net.Dialer{Timeout: 5 * time.Second}
	var conn net.Conn
	var err error
	serverName := os.Getenv("TLS_SERVER_NAME")
	if serverName != "" {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{
			ServerName: serverName,
			MinVersion: tls.VersionTLS12,
		})
	} else {
		conn, err = dialer.Dial("tcp", addr)
	}
	if err != nil {
		fmt.Printf("Connect to %s: %v\n", addr, err)
		os.Exit(1)
	}
	client.StartClient(conn)
}
