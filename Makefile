BIN := bin/aizen

.PHONY: build install test test-offline clean
build:
	go build -o $(BIN) ./cmd/aizen

install: build
	install -Dm755 $(BIN) $(HOME)/.local/bin/aizen

test:
	go test ./...

# Independence-doctrine gate: the whole suite must pass with no network.
test-offline:
	AIZEN_NO_NETWORK=1 go test ./...

clean:
	rm -rf bin
