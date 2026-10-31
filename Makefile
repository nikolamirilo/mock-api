.PHONY: run build test docs fmt docker

run:
	go run ./cmd/server

build:
	go build -o bin/mock-api ./cmd/server

test:
	go test -race ./...

docs:
	go tool swag fmt
	go tool swag init -g cmd/server/main.go -o docs

fmt:
	gofmt -w .

docker:
	docker build -t mock-api .
