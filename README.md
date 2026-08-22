# Gator 

A CLI RSS feed aggregator built in Go and backed by PostgreSQL.

## Prerequisites

Ensure you have the following installed:
* **Go** (v1.22+)
* **PostgreSQL** (running locally or remotely)

## Installation

Install the CLI tool directly using Go:

```bash
go install ://github.com<your-username>/gator@latest
```

## Setup

1. **Database**: Create a database named `gator`.
2. **Configuration**: Create a `.gatorconfig.json` file in your home directory (`~/.gatorconfig.json`) with the following structure:

```json
{
  "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

## Usage & Commands

Run the CLI using the `./BlogAggregator` command followed by an action:

* **Register a user:** `./BlogAggregator register <username>`
* **Login:** `./BlogAggregator login <username>`
* **Add a feed:** `./BlogAggregator addfeed <name> <url>`
* **Follow a feed:** `./BlogAggregator follow <url>`
* **View your follows:** `./BlogAggregator following`
* **Unfollow a feed:** `./BlogAggregator unfollow <url>`