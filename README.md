# asduptime


<img width="600" height="screenshot of asduptime" alt="screenshot_20261202_105937-region" src="https://github.com/user-attachments/assets/41728814-1b5d-4c14-a17f-93fe77b528ce" />

Very simple uptime tool written in go. Using it to check the uptime of my sites and self hosted services.

> [!WARNING]
> This is my personal project. It may change completely, or break, at any time. Use it at your own risk.

## Self-host with Docker Compose

`compose.yaml`:

```yaml
services:
  asduptime:
    build: .
    ports:
      - "8080:8080"
    environment:
      APP_PORT: "8080"
    volumes:
      - asduptime-data:/data
    restart: unless-stopped

volumes:
  asduptime-data:
```

Run it:

```bash
docker compose up -d --build
```

Open <http://localhost:8080>. The database is kept in the `asduptime-data` volume.

## Local dev

**Requirements**:

- Go 1.24 or newer
- A C compiler (gcc), because the sqlite driver uses cgo

get started by running:

```bash
make dev # Open http://127.0.0.1:7331
```

`make seed` adds two example monitors to the local database.

## Configuration

| Env var       | Default | Meaning                                                   |
| ------------- | ------- | --------------------------------------------------------- |
| `APP_PORT`    | `8080`  | port to listen on                                         |
| `SOURCE_REPO` | -       | your fork's url, e.g. `https://github.com/you/asduptime`. |

## Build a binary

```bash
go tool templ generate
go build -o asduptime
./asduptime
```

## Built with

- [Go](https://go.dev) standard library: `net/http`, `database/sql`
- [templ](https://templ.guide) for HTML components
- [htmx](https://htmx.org) for page updates without writing JavaScript
- SQLite via [mattn/go-sqlite3](https://github.com/mattn/go-sqlite3)
