default:
    @just --list

build:
    go build -o ./gencf ./cmd/gencf

install:
    go build -o ~/.local/bin/gencf ./cmd/gencf

test:
    go test ./...

tidy:
    go mod tidy

fmt:
    gofmt -w .
