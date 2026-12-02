.PHONY: dev run seed build templ fmt vet test docker-build docker-up docker-down clean changelog release

BINARY := asduptime
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

# load local settings 
-include .env
export

# live reload (templ proxy on :7331 -> app on :8080)
dev:
	go tool templ generate --watch --proxy="http://localhost:8080" --cmd="go run ."

run:
	go run .

seed:
	go run . -seed

build:
	go tool templ generate
	CGO_ENABLED=1 go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BINARY) .

templ:
	go tool templ generate

fmt:
	gofmt -l -w .
	go tool templ fmt .

vet:
	go vet ./...

test:
	go test ./...

# preview the changelog for commits since the last tag
changelog:
	git cliff --unreleased


release:
	@test "$(origin VERSION)" = "command line" || (echo "usage: make release VERSION=0.2.0" && exit 1)
	git cliff --unreleased --tag v$(VERSION) --prepend CHANGELOG.md
	git add CHANGELOG.md
	git commit -m "chore(release): v$(VERSION)"
	git tag -a "v$(VERSION)" -m "v$(VERSION)"
	@echo "next: git push --follow-tags"

docker-build:
	docker compose build

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

clean:
	rm -f $(BINARY)
