# gatorcli

**gatorcli** is a simple, command-line RSS feed aggregator written in Go. It lets you subscribe to feeds, fetch posts, and manage feed follows — all via a CLI.

---

## Features

- Add RSS feeds from across the internet 
- List feeds and collect feeds, posts in PostgreSQL database 
- Follow / unfollow feeds  
- Periodic polling of feeds (aggregator)  
- SQL migrations (via Goose)  
- Type-safe database access (via sqlc)  
- Uses Go’s standard libraries + minimal dependencies  

## Requirements

- Install Go from [official](https://go.dev/doc/install) page.
- Requires PostgreSQL (16+ or latest)
- Create a database called `gator`

## Installation

```shell
go install github.com/venkat-p29/gatorcli@latest
```

## Usage

### Config file

- Set up an initial config file at your home directory: `~/.gatorconfig.json` 

```json
{
  "db_url": "postgres://username:@localhost:5432/database?sslmode=disable "
}
``` 
Replace the values with your database connection string

### Run

To run the program:
```shell
gatorcli <command> <options>
```

Here’s a sample of commonly used commands and options:

```text
gatorcli register <username>      # Register user in the database
gatorcli login <username>         # Login as specific user 
gatorcli users                    # List all users
gatorcli addfeed <feed_url>       # Add a new RSS feed
gatorcli feeds                    # List all feeds
gatorcli follow <feed_url>        # Follow a feed (for aggregation)
gatorcli unfollow <feed_url>      # Unfollow a feed
gatorcli follwing                 # List all feeds followed by current user
gatorcli browse <number>          # List `number` of recent posts of followed feeds. `number` is optional (default = 2)
gatorcli agg <interval>           # Run periodic aggregation (fetch posts from feeds) with the given interval (e.g 10s, 1m10s, etc.)
```
