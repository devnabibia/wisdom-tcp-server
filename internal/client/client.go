package client

import (
	"bufio"
	"fmt"
	"net"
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
		fmt.Printf("Read challenge: %v\n", err)
		return
	}
	fmt.Print("Received: ", message)

	parts := strings.Fields(message)
	if len(parts) != 6 || parts[0] != "Solve" || parts[1] != "PoW:" || parts[3] != "with" || parts[4] != "prefix" {
		fmt.Println("Invalid challenge format received")
		return
	}
	seed := parts[2]
	proof := solvePoW(seed)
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

func solvePoW(seed string) string {
	powImpl := pow.PoWImpl{}
	for proof := uint64(0); proof < ^uint64(0); proof++ {
		proofStr := strconv.FormatUint(proof, 10)
		if powImpl.VerifyPoW(seed, proofStr) {
			return proofStr
		}
	}
	return ""
}
