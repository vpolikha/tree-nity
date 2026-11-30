GO = go

COMMON_FILES = $(wildcard internal/common/*)
SERVER_FILES = $(wildcard cmd/server/*) $(wildcard internal/server/*)
CLIENT_FILES = $(wildcard cmd/client/*) $(wildcard internal/client/*)

SERVER = server
CLIENT = client

all: $(SERVER) $(CLIENT)

$(SERVER): $(COMMON_FILES) $(SERVER_FILES)
	$(GO) build -o $(SERVER) ./cmd/server
	chmod u+x server

$(CLIENT): $(COMMON_FILES) $(CLIENT_FILES)
	$(GO) build -o $(CLIENT) ./cmd/client
	chmod u+x client

test:
	$(GO) test ./...

clean:
	rm -f $(SERVER) $(CLIENT)

re: clean all

run_server: $(SERVER)
	./server

run_client: $(CLIENT)
	./client

.PHONY: all clean re test run_client run_server
