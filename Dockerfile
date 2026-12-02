FROM golang:1.27.4 AS build

WORKDIR /app

ARG VERSION=dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go tool templ generate
RUN CGO_ENABLED=1 go build -ldflags="-s -w -X main.version=${VERSION}" -o asduptime .

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
  && rm -rf /var/lib/apt/lists/*

RUN useradd -r -u 10001 app

RUN mkdir -p /data && chown app:app /data

WORKDIR /app

COPY --from=build /app/asduptime /app/asduptime

VOLUME ["/data"]

USER app

EXPOSE 8080

ENTRYPOINT ["/app/asduptime", "-db", "/data/data.db"]
