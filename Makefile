APP_NAME=order-pack-calculator

.PHONY: frontend-install frontend-build run test build docker-build docker-run

frontend-install:
	npm --prefix frontend install

frontend-build:
	npm --prefix frontend run build

run: frontend-build
	go run ./cmd/server

test:
	go test ./...

build: frontend-build
	go build -o bin/$(APP_NAME) ./cmd/server

docker-build:
	docker build -t $(APP_NAME) .

docker-run:
	docker run --rm -p 8080:8080 $(APP_NAME)
