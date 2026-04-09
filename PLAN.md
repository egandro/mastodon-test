# Self-Hosted Mastodon Server Plan

## Overview
Standalone Mastodon v4.5.8 instance using Docker Compose, accessible via HTTP only (no SSL).

## Reference
- Official Mastodon Repo: https://github.com/mastodon/mastodon
- Official docker-compose.yml: https://github.com/mastodon/mastodon/blob/main/docker-compose.yml

## Important: Development/Testing Purpose

**This is NOT a production server** - it's a local/off-grid test environment for a developer.

This setup is designed for:
- Local development and experimentation
- Testing Mastodon features without internet connectivity
- No SSL/TLS - HTTP only on localhost
- No email verification - users created directly with passwords
- Quick setup/teardown cycle with `make purge`
- All data stored locally in Docker volumes

## Architecture

### Services
| Service | Image | Port | Purpose |
|---------|-------|------|---------|
| web | ghcr.io/mastodon/mastodon:v4.5.8 | 3000 | Rails web server |
| streaming | ghcr.io/mastodon/mastodon-streaming:v4.5.8 | 4000 | WebSocket streaming API |
| sidekiq | ghcr.io/mastodon/mastodon:v4.5.8 | - | Background worker |
| db | postgres:14-alpine | - | PostgreSQL database |
| redis | redis:7-alpine | - | Redis cache |

### Networks
- **external_network**: Public-facing services
- **internal_network**: Database/backend services (isolated)

## No SSL Configuration

To run without SSL, set in `.env.production`:
```
WEB_DOMAIN=your-domain-or-ip
HTTPS=off
```

Ports will bind to `127.0.0.1` (localhost-only) or `0.0.0.0` (all interfaces) without TLS termination.

## Installation Steps

1. **Create project structure**
   ```
   mastodon/
   ├── docker-compose.yml
   ├── .env.production
   ├── Makefile
   └── public/system/   (created by container)
   ```

2. **Generate secrets**
   ```bash
   docker run -it ghcr.io/mastodon/mastodon:v4.5.8 bin/rake secret
   # Run 3 times for SECRET_KEY_BASE, OTP_SECRET, PAPERCLIP_SECRET
   ```

3. **Configure .env.production** (see template below)

4. **Initialize database**
   ```bash
   docker-compose run --rm web bundle exec rake db:setup
   ```

5. **Create assets**
   ```bash
   docker-compose run --rm web bundle exec rake assets:precompile
   ```

## Makefile Targets

| Target | Description |
|--------|-------------|
| `make install` | Full setup: generate secrets, configure env, build assets |
| `make start` | Start all services |
| `make stop` | Stop all services |
| `make purge` | Stop services + remove volumes + delete .env.production |
| `make add-user LOGIN=username EMAIL=email@example.com PASSWORD=secret` | Create local user |

## User Creation (No Email Verification)

Mastodon's `rake` task creates users locally without sending confirmation emails:
```bash
docker-compose run --rm web bundle exec rake mastodon:accounts:create \
  USERNAME=$LOGIN \
  EMAIL=$EMAIL \
  PASSWORD=$PASSWORD \
  CONFIRM=
```

Or alternatively:
```bash
docker-compose run --rm web bin/tootctl accounts create $LOGIN --email $EMAIL --password $PASSWORD --confirm
```

## File List

- `docker-compose.yml` - Service definitions
- `.env` - Environment configuration (secrets, DB credentials)
- `.gitignore` - Git ignore file
- `Makefile` - Automation targets

## .gitignore Contents

```
.env.production
.env.*
!.env.example
public/system
postgres14/
redis/
elasticsearch/
priv-config/
*.log
.DS_Store
```
