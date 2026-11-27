.PHONY: dev swagger build start type-check lint format

dev:
	swag init -g cmd/server/main.go -o docs && air

swagger:
	swag init -g cmd/server/main.go -o docs

build:
	go build -o bin/server ./cmd/server

start:
	./bin/server

type-check:
	go vet ./... && go build ./...

lint:
	golangci-lint run ./...

format:
	gofmt -w . && npx prettier --write "**/*.{json,md,yml,yaml}"
