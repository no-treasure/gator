# Gator

A CLI RSS feed aggregator built with Go and PostgreSQL.

## Prerequisites

- [Go](https://go.dev/dl/) 1.25+
- [PostgreSQL](https://www.postgresql.org/download/)

## Install

```bash
go install github.com/no-treasure/gator@latest
```

## Setup

1. Create the database and run the migrations (schema files are in `sql/schema/`):

```sql
CREATE DATABASE gator;
```

Run migrations using goose, for example:

```bash
goose postgres "postgres://user:@localhost:5432/gator" up
```

2. Create the config file at `~/.gatorconfig.json`:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable"
}
```

## Usage

```bash
gator <command> [args...]
```

### Commands

| Command                | Description                                                  |
| ---------------------- | ------------------------------------------------------------ |
| `register <name>`      | Create a new user and log in                                 |
| `login <name>`         | Log in as an existing user                                   |
| `users`                | List all registered users                                    |
| `reset`                | Delete all users (resets the database)                       |
| `addfeed <name> <url>` | Add a new RSS feed (must be logged in)                       |
| `feeds`                | List all feeds                                               |
| `follow <feed_url>`    | Follow a feed (must be logged in)                            |
| `unfollow <feed_url>`  | Unfollow a feed (must be logged in)                          |
| `following`            | List feeds you're following (must be logged in)              |
| `agg <duration>`       | Start aggregating feeds at the given interval, e.g. `agg 1m` |
| `browse [limit]`       | Browse recent posts from followed feeds (default: 2)         |
