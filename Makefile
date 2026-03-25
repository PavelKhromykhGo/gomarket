.PHONY: run build lint test docker-up docker-down tidy

run:
	go run ./cmd/user-service/...

build:
	go build -o bin/user-service ./cmd/user-service/...
	go build -o bin/product-service ./cmd/product-service/...

lint:
	golangci-lint run ./...

test:
	go test -race -count=1 ./...

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

tidy:
	go mod tidy