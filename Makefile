.PHONY: run build test
build:
	go build -o bin/honeypot.exe ./cmd/honeypot
test:
	go test ./...
run:
	go run ./cmd/honeypot -config configs/config.yaml
