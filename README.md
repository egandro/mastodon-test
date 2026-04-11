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

# 4. Create user + get API token
make add-user LOGIN=alice EMAIL=alice@example.com
make create-token LOGIN=alice

# 5. Post a message
MASTODON_ACCESS_TOKEN=<token-from-step-4> node client-js/post.cjs

# 6. Or post with media
MASTODON_ACCESS_TOKEN=<token-from-step-4> node client-js/post_media.js

# 7. Or use Go clients (first: cd client-go && make build)
MASTODON_ACCESS_TOKEN=<token-from-step-4> ./client-go/post

# 8. List posts from a user (Go)
MASTODON_ACCESS_TOKEN=<token-from-step-4> ./client-go/list_posts @alice

# 9. Access
open http://localhost:3000
```

## One-Liner: Create alice@example.com User + Token

```bash
make add-user LOGIN=alice EMAIL=alice@example.com && make create-token LOGIN=alice
```

## Commands

| Command | Description |
|---------|-------------|
| `make setup` | Pull images, start services, init DB, open registrations |
| `make start` | Start all services |
| `make stop` | Stop all services |
| `make reset` | Stop and delete all data |
| `make add-user LOGIN=x EMAIL=y` | Create a user (password will be printed) |
| `make create-token LOGIN=x` | Create an API access token for a user |
| `make delete-post STATUS_ID=x` | Delete a post by status ID (also clears idempotency key) |
| `make clear-idempotency CHECKSUM=x` | Clear idempotency cache key to allow re-posting |

## Ports

Configure via `.env`:
- `WEB_PORT` (default: 3000)
- `STREAMING_PORT` (default: 4000)

If you change ports, also update `WEB_DOMAIN`, `LOCAL_DOMAIN`, and `STREAMING_API_BASE_URL`.

## Reference

- Official Mastodon: https://github.com/mastodon/mastodon
- Official docker-compose: https://github.com/mastodon/mastodon/blob/main/docker-compose.yml
