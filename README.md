# asduptime

<img width="1338" height="554" alt="image" src="https://github.com/user-attachments/assets/2a96ea0c-6eb4-4f5a-b4d9-828d909ed233" />

Very simple uptime tool written in go. Using it to check the uptime of my sites and self hosted services.

## Requirements

- Go 1.24 or newer
- A C compiler (gcc), because the sqlite driver uses cgo

## Run it locally

```bash
make dev
```

Open <http://127.0.0.1:7331>

The first run creates `data.db` in the project folder and adds two example monitors.

## Configuration

| Env var       | Default | Meaning                                                    |
| ------------- | ------- | ---------------------------------------------------------- |
| `APP_PORT`    | `8080`  | port to listen on                                          |
| `SOURCE_REPO` | -       | your fork's url, e.g. `https://github.com/you/asduptime`. |

## Build a binary

```bash
go tool templ generate
go build -o asduptime
./asduptime
```

## Releasing

Maintainers only. Commit conventions and the release steps are in [CONTRIBUTING.md](CONTRIBUTING.md).

## Project layout

```
main.go                  start the server, wire everything
handlers.go              HTTP handlers
checker.go               background checker (per-monitor intervals)
db/                      database code (connect, schema, queries, seed)
components/              HTML components (templ)
static/                  css and htmx
```

## Built with

- [Go](https://go.dev) standard library: `net/http`, `database/sql`
- [templ](https://templ.guide) for HTML components
- [htmx](https://htmx.org) for page updates without writing JavaScript
- SQLite via [mattn/go-sqlite3](https://github.com/mattn/go-sqlite3)
