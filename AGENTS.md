# Gator

Go CLI RSS feed aggregator using PostgreSQL.

## Key Commands

- `go build .` — build the binary
- `go run . <command> [args...]` — run directly
- `sqlc generate` — regenerate `internal/database/` from `sql/queries/` and `sql/schema/` (run after changing any `.sql` files)
- `go test ./...` — run tests (none currently exist)

## Architecture

- `main.go` — entrypoint; reads config, opens Postgres, dispatches CLI commands
- `internal/commands/` — CLI command handlers and dispatcher (`commands.go` defines `State`, `Command`, and `middlewareLoggedIn`)
- `internal/config/` — reads/writes `~/.gatorconfig.json` (`db_url`, `current_user_name`)
- `internal/database/` — **sqlc-generated code; do not edit manually** — regenerate with `sqlc generate`
- `sql/schema/` — numbered Postgres migration files
- `sql/queries/` — sqlc query definitions

## Gotchas

- Requires a running PostgreSQL instance and `~/.gatorconfig.json` with a valid `db_url`
- `internal/database/` is fully generated; always edit SQL in `sql/` and re-run `sqlc generate`
- File `internal/commands/hanlder-agg.go` has a pre-existing typo in its name
