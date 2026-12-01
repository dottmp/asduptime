FROM golang:1.27.4 AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go tool templ generate
RUN CGO_ENABLED=1 go build -ldflags="-s -w" -o asduptime .

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
  && rm -rf /var/lib/apt/lists/*

RUN useradd -r -u 10001 app

RUN mkdir -p /data && chown app:app /data

WORKDIR /app

COPY --from=build /app/asduptime /app/asduptime

ENV DB_PATH=/data/data.db

VOLUME ["/data"]

USER app

EXPOSE 8080

ENTRYPOINT ["/app/asduptime"]
