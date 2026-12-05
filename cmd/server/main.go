package main

import (
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/Zmey56/wisdom-tcp-server/internal/server"
	"github.com/Zmey56/wisdom-tcp-server/pkg/pow"
	"github.com/Zmey56/wisdom-tcp-server/pkg/wisdom"
)

func main() {
	addr := os.Getenv("TCP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("start TCP server: %v", err)
	}
	log.Printf("Wisdom TCP server listening on %s", listener.Addr())

	srv := server.NewServer(pow.PoWImpl{}, wisdom.WisdomImpl{})
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		log.Println("Shutting down TCP listener...")
		_ = listener.Close()
	}()

	var clients sync.WaitGroup
	defer clients.Wait()
	for {
		conn, err := listener.Accept()
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Temporary() {
				log.Printf("temporary accept error: %v", err)
				continue
			}
			log.Printf("TCP listener stopped: %v", err)
			return
		}
		clients.Add(1)
		go func() {
			defer clients.Done()
			srv.HandleConnection(conn)
		}()
	}
}
