.PHONY: dev build test test-race lint coverage docker-up docker-down

dev:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

test:
	go test ./...
	node --test tests/app.test.cjs

test-race:
	go test -race ./...

lint:
	@files="$$(gofmt -l cmd internal)" || exit 1; \
	if [ -n "$$files" ]; then echo "Run gofmt on:"; echo "$$files"; exit 1; fi
	go vet ./...
	golangci-lint run ./...

coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out
	go tool cover -html=coverage.out -o coverage.html

docker-up:
	docker compose up --build --detach --wait --wait-timeout 60

docker-down:
	docker compose down
