default:
    @just --list

build:
    go build -trimpath ./cmd/block-cli

test:
    go test -race ./...
    go vet ./...

lint:
    golangci-lint config verify
    golangci-lint run
    actionlint
