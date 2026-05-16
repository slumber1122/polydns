.PHONY: build test clean

build:
	@mkdir -p bin
	go build -o bin/polydns cmd/polydns/main.go
	go build -o bin/polydns-bootstrap cmd/polydns-bootstrap/main.go

test:
	go test ./internal/... -v

clean:
	@rm -rf bin/