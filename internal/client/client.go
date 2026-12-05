package client

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Zmey56/wisdom-tcp-server/pkg/pow"
)

const clientTimeout = 30 * time.Second

func StartClient(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(clientTimeout))
	reader := bufio.NewReader(conn)

	message, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("Read server greeting: %v\n", err)
		return
	}
	if strings.TrimSpace(message) == "AUTH_REQUIRED" {
		token := os.Getenv("TCP_CLIENT_TOKEN")
		if token == "" {
			fmt.Println("Server requires authentication; set TCP_CLIENT_TOKEN")
			return
		}
		if _, err := fmt.Fprintf(conn, "%s\n", token); err != nil {
			fmt.Printf("Send authentication token: %v\n", err)
			return
		}
		message, err = reader.ReadString('\n')
		if err != nil || strings.TrimSpace(message) != "AUTH_OK" {
			fmt.Println("Server authentication failed")
			return
		}
		message, err = reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Read challenge: %v\n", err)
			return
		}
	}
	fmt.Print("Received: ", message)

	parts := strings.Fields(message)
	if len(parts) != 6 || parts[0] != "Solve" || parts[1] != "PoW:" ||
		parts[3] != "with" || parts[4] != "prefix" {
		fmt.Println("Invalid challenge format received")
		return
	}
	seed, prefix := parts[2], parts[5]
	if len(prefix) < 1 || len(prefix) > 6 || strings.Trim(prefix, "0") != "" {
		fmt.Println("Invalid challenge difficulty received")
		return
	}

	proof := solvePoW(seed, len(prefix))
	if proof == "" {
		fmt.Println("Unable to solve challenge")
		return
	}
	if _, err := fmt.Fprintf(conn, "%s\n", proof); err != nil {
		fmt.Printf("Send proof: %v\n", err)
		return
	}

	response, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("Read server response: %v\n", err)
		return
	}
	fmt.Print("Server response: ", response)
}

func solvePoW(seed string, difficulty int) string {
	powImpl := pow.PoWImpl{Difficulty: difficulty}
	for proof := uint64(0); proof < ^uint64(0); proof++ {
		proofStr := strconv.FormatUint(proof, 10)
		if powImpl.VerifyPoW(seed, proofStr) {
			return proofStr
		}
	}
	return ""
}
