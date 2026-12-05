package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"os"
	"time"

	"github.com/Zmey56/wisdom-tcp-server/pkg/client"
)

func main() {
	addr := os.Getenv("TCP_SERVER_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	var tlsConfig *tls.Config
	if serverName := os.Getenv("TLS_SERVER_NAME"); serverName != "" {
		tlsConfig = &tls.Config{
			ServerName: serverName,
			MinVersion: tls.VersionTLS12,
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	quote, err := client.FetchWisdom(ctx, client.Config{
		Address:   addr,
		Token:     os.Getenv("TCP_CLIENT_TOKEN"),
		TLSConfig: tlsConfig,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Wisdom TCP client: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Server wisdom: %s\n", quote)
}
