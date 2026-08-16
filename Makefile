.PHONY: build install test lint fmt clean

build:
	go build -trimpath -o bin/pr-babysitter ./cmd/pr-babysitter

install:
	mkdir -p $(HOME)/.local/bin
	GOBIN=$(HOME)/.local/bin go install ./cmd/pr-babysitter

test:
	go test -race ./...

lint:
	golangci-lint run

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

clean:
	rm -rf bin dist coverage.out
