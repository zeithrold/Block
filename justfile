default:
    @just --list

build:
    go run ./internal/cmd/build

test:
    go test -race ./...
    go vet ./...
