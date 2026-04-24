APP_NAME=order-pack-calculator

.PHONY: run test build docker-build docker-run

run:
	go run ./cmd/server

test:
	go test ./...

build:
	go build -o bin/$(APP_NAME) ./cmd/server

docker-build:
	docker build -t $(APP_NAME) .

docker-run:
	docker run --rm -p 8080:8080 $(APP_NAME)
