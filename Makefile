VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION)"

.PHONY: build install clean run lint test

build:
	go build $(LDFLAGS) -o sweep .

install: build
	cp sweep ~/bin/sweep

clean:
	rm -f sweep

run:
	go run $(LDFLAGS) .

lint:
	golangci-lint run

test:
	go test -v ./...
