# Self-Hosted Mastodon Server

Local/off-grid Mastodon server for development and testing. No SSL, no email verification.

## Quick Start

```bash
# 1. Install
make install

# 2. Start
make start

# 3. Create user
make add-user LOGIN=alice EMAIL=alice@example.com PASSWORD=secret

# 4. Access
open http://localhost:3000
```

## Commands

| Command | Description |
|---------|-------------|
| `make install` | Generate secrets, setup DB, compile assets |
| `make start` | Start all services |
| `make stop` | Stop all services |
| `make purge` | Stop and delete all data |
| `make add-user LOGIN=x EMAIL=y PASSWORD=z` | Create a user |

## Manual Commands

```bash
# Install
./scripts/install.sh

# Add user
./scripts/add-user.sh <login> <email> <password>

# Start/stop
docker-compose up -d
docker-compose down
```

## Ports

Configure via environment variables in `.env`:
- `WEB_PORT` (default: 3000)
- `STREAMING_PORT` (default: 4000)

## Reference

- Official Mastodon: https://github.com/mastodon/mastodon
- Official docker-compose: https://github.com/mastodon/mastodon/blob/main/docker-compose.yml
