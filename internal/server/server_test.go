//go:build integration

package server

import (
	"bufio"
	"context"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/Zmey56/wisdom-tcp-server/pkg/pow"
)

func TestHandleConnection(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	req := testcontainers.ContainerRequest{
		Image:        "word-of-wisdom-server",
		ExposedPorts: []string{"8080/tcp"},
		Env: map[string]string{
			"MOCK_WISDOM_QUOTE": "Mocked wisdom quote for testing.",
		},
		WaitingFor: wait.ForListeningPort("8080/tcp"),
	}
	serverContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	assert.NoError(t, err)
	if err != nil {
		return
	}
	defer serverContainer.Terminate(ctx)

	host, err := serverContainer.Host(ctx)
	assert.NoError(t, err)
	if err != nil {
		return
	}
	port, err := serverContainer.MappedPort(ctx, "8080")
	assert.NoError(t, err)
	if err != nil {
		return
	}

	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port.Port()), 5*time.Second)
	assert.NoError(t, err)
	if err != nil {
		return
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)
	challengeMsg, err := reader.ReadString('\n')
	assert.NoError(t, err)
	if err != nil {
		return
	}
	assert.Contains(t, challengeMsg, "Solve PoW:")

	seed := extractSeed(challengeMsg)
	proof := solvePoW(seed)
	_, err = conn.Write([]byte(proof + "\n"))
	assert.NoError(t, err)
	response, err := reader.ReadString('\n')
	assert.NoError(t, err)
	assert.Equal(t, "Here is your wisdom: Mocked wisdom quote for testing.\n", response)
}

func extractSeed(msg string) string {
	parts := strings.Fields(msg)
	if len(parts) < 3 {
		return ""
	}
	return parts[2]
}

func solvePoW(seed string) string {
	for proof := 0; ; proof++ {
		candidate := strconv.Itoa(proof)
		if (pow.PoWImpl{}).VerifyPoW(seed, candidate) {
			return candidate
		}
	}
}
