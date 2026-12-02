.PHONY: dev run build templ fmt vet test docker-build docker-up docker-down clean

BINARY := asduptime

# load local settings 
-include .env
export

# live reload (templ proxy on :7331 -> app on :8080)
dev:
	go tool templ generate --watch --proxy="http://localhost:8080" --cmd="go run ."

run:
	go run .

build:
	go tool templ generate
	CGO_ENABLED=1 go build -ldflags="-s -w" -o $(BINARY) .

templ:
	go tool templ generate

fmt:
	gofmt -l -w .
	go tool templ fmt .

vet:
	go vet ./...

test:
	go test ./...

docker-build:
	docker compose build

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

clean:
	rm -f $(BINARY)
