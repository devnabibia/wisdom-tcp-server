PROJECT_NAME := word-of-wisdom
SERVER_IMAGE := $(PROJECT_NAME)-server
CLIENT_IMAGE := $(PROJECT_NAME)-client

.PHONY: build-server build-client
build-server:
	docker build -t $(SERVER_IMAGE) -f cmd/server/Dockerfile .

build-client:
	docker build -t $(CLIENT_IMAGE) -f cmd/client/Dockerfile .

.PHONY: run-server run-client
run-server:
	docker run --rm -p 8080:8080 $(SERVER_IMAGE)

run-client:
	docker run --rm --network="host" -e TCP_SERVER_ADDR=127.0.0.1:8080 $(CLIENT_IMAGE)

.PHONY: test test-integration
test:
	go test ./...

test-integration:
	go test -tags=integration ./internal/server

.PHONY: clean
clean:
	docker image rm -f $(SERVER_IMAGE) $(CLIENT_IMAGE)

.PHONY: all
all: test build-server build-client
