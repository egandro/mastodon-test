# Self-Hosted Mastodon Server

Local/off-grid Mastodon server for development and testing. No SSL, no email verification.

## Quick Start

```bash
# 1. Create .env from template
cp .env.example .env
./scripts/create-secrets.sh >> .env

# 2. Edit .env to customize ports/settings if needed

# 3. Setup (pull images, start services, init DB, open registrations)
make setup

# 4. Create user (password will be printed)
make add-user LOGIN=alice EMAIL=alice@example.com

# 5. Access
open http://localhost:3000
```

## Commands

| Command | Description |
|---------|-------------|
| `make setup` | Pull images, start services, init DB, open registrations |
| `make start` | Start all services |
| `make stop` | Stop all services |
| `make reset` | Stop and delete all data |
| `make add-user LOGIN=x EMAIL=y` | Create a user (password will be printed) |

## Ports

Configure via `.env`:
- `WEB_PORT` (default: 3000)
- `STREAMING_PORT` (default: 4000)

If you change ports, also update `WEB_DOMAIN`, `LOCAL_DOMAIN`, and `STREAMING_API_BASE_URL`.

## Reference

- Official Mastodon: https://github.com/mastodon/mastodon
- Official docker-compose: https://github.com/mastodon/mastodon/blob/main/docker-compose.yml
