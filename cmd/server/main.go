package main

import (
	"context"
	"crypto/tls"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/Zmey56/wisdom-tcp-server/internal/server"
	"github.com/Zmey56/wisdom-tcp-server/internal/telemetry"
	"github.com/Zmey56/wisdom-tcp-server/pkg/pow"
	"github.com/Zmey56/wisdom-tcp-server/pkg/wisdom"
)

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 {
		log.Printf("invalid %s=%q; using %d", key, value, fallback)
		return fallback
	}
	return n
}

func main() {
	addr := os.Getenv("TCP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("start TCP server: %v", err)
	}

	certFile, keyFile := os.Getenv("TLS_CERT_FILE"), os.Getenv("TLS_KEY_FILE")
	if (certFile == "") != (keyFile == "") {
		log.Fatal("TLS_CERT_FILE and TLS_KEY_FILE must both be set")
	}
	if certFile != "" {
		cert, err := tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			log.Fatalf("load TLS certificate: %v", err)
		}
		listener = tls.NewListener(listener, &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS12,
		})
		log.Println("TLS enabled (minimum TLS 1.2)")
	}

	difficulty := envInt("POW_DIFFICULTY", 3)
	if difficulty > 6 {
		log.Printf("POW_DIFFICULTY=%d exceeds maximum 6; using 3", difficulty)
		difficulty = 3
	}
	srv := server.NewServer(pow.PoWImpl{Difficulty: difficulty}, wisdom.WisdomImpl{})
	srv.AuthToken = os.Getenv("CLIENT_TOKEN")
	if srv.AuthToken != "" {
		log.Println("client token authentication enabled")
	}
	limiter := server.NewConnectionLimiter(
		envInt("MAX_CONNECTIONS", 256),
		envInt("MAX_CONNECTIONS_PER_IP", 8),
	)
	metrics := &telemetry.Metrics{}

	metricsAddr := os.Getenv("METRICS_ADDR")
	if metricsAddr == "" {
		metricsAddr = "127.0.0.1:9090"
	}
	metricsServer := &http.Server{
		Addr:              metricsAddr,
		Handler:           metrics.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		log.Printf("health and Prometheus metrics listening on %s", metricsAddr)
		if err := metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("metrics server stopped: %v", err)
		}
	}()

	log.Printf("Wisdom TCP server listening on %s", listener.Addr())
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		log.Println("Shutting down TCP server...")
		_ = listener.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := metricsServer.Shutdown(ctx); err != nil {
			log.Printf("metrics shutdown: %v", err)
		}
	}()

	var clients sync.WaitGroup
	defer clients.Wait()
	for {
		conn, err := listener.Accept()
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Temporary() {
				log.Printf("temporary accept error: %v", err)
				time.Sleep(50 * time.Millisecond)
				continue
			}
			log.Printf("TCP listener stopped: %v", err)
			return
		}
		if !limiter.Acquire(conn.RemoteAddr().String()) {
			metrics.Rejected()
			_ = conn.Close()
			continue
		}
		metrics.Accepted()
		clients.Add(1)
		go func(conn net.Conn) {
			defer clients.Done()
			defer limiter.Release(conn.RemoteAddr().String())
			defer metrics.Completed()
			srv.HandleConnection(conn)
		}(conn)
	}
}
