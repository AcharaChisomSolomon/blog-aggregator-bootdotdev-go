# Gator

Gator is a command-line RSS feed aggregator. It stores users, feeds, follows, and
posts in PostgreSQL.

## Requirements

- Go 1.24.1 or later
- PostgreSQL, with a running server and a database user that can create tables

## Install

Install the `gator` command from this module:

```sh
go install github.com/AcharaChisomSolomon/blog-aggregator-bootdotdev-go/cmd/gator@latest
```

Make sure Go's binary directory (usually `$(go env GOPATH)/bin`, or `~/go/bin`)
is on your `PATH`. Verify the command is available with `gator`.

## Configure PostgreSQL and Gator

Create a PostgreSQL database. For example, with the PostgreSQL command-line
client installed:

```sh
createdb gator
```

Apply the schema files from the repository root, in order:

```sh
psql "postgres://postgres:YOUR_PASSWORD@localhost:5432/gator?sslmode=disable" -f sql/schema/001_users.sql
psql "postgres://postgres:YOUR_PASSWORD@localhost:5432/gator?sslmode=disable" -f sql/schema/002_feeds.sql
psql "postgres://postgres:YOUR_PASSWORD@localhost:5432/gator?sslmode=disable" -f sql/schema/003_feed_follows.sql
psql "postgres://postgres:YOUR_PASSWORD@localhost:5432/gator?sslmode=disable" -f sql/schema/004_posts.sql
```

Replace `postgres` and `YOUR_PASSWORD` with your PostgreSQL username and
password. These commands connect to the local server; adjust the host, port, or
SSL mode if your PostgreSQL setup differs.

Create `~/.gatorconfig.json` and set `db_url` to the same PostgreSQL connection
URL. The program updates `current_user_name` when you register or log in.

```json
{
  "db_url": "postgres://postgres:YOUR_PASSWORD@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

## Use

Register a user (registration also makes that user the current user):

```sh
gator register alice
```

Some useful commands:

```sh
gator users                       # List registered users
gator login alice                 # Switch the current user
gator addfeed "Go Blog" https://go.dev/blog/feed.atom
gator feeds                       # List feeds
gator following                   # Show feeds followed by the current user
gator browse                      # Show up to 2 posts (the default)
gator browse 10                   # Show up to 10 posts
gator agg 1m                      # Fetch feeds every minute
```

`agg` keeps running and fetches posts on the specified interval (for example,
`30s` or `1h`). Run it in a separate terminal while using other commands.

`addfeed` automatically follows the new feed for the current user. Other
available commands include `follow <feed-url>` and
`unfollow <feed-url>`.