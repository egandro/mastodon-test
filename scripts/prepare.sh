#!/bin/bash
set -e

if [ ! -f .env ]; then
    cp .env.example .env

    # Extract port values for later substitution
    WEB_PORT=$(grep '^WEB_PORT=' .env | cut -d= -f2)
    STREAMING_PORT=$(grep '^STREAMING_PORT=' .env | cut -d= -f2)

    # Replace secrets with generated values
    sed -i "s|SECRET_KEY_BASE=.*|SECRET_KEY_BASE=$(openssl rand -hex 64)|" .env
    sed -i "s|OTP_SECRET=.*|OTP_SECRET=$(openssl rand -hex 64)|" .env
    sed -i "s|PAPERCLIP_SECRET=.*|PAPERCLIP_SECRET=$(openssl rand -hex 64)|" .env
    sed -i "s|ACTIVE_RECORD_ENCRYPTION_DETERMINISTIC_KEY=.*|ACTIVE_RECORD_ENCRYPTION_DETERMINISTIC_KEY=$(openssl rand -hex 64)|" .env
    sed -i "s|ACTIVE_RECORD_ENCRYPTION_KEY_DERIVATION_SALT=.*|ACTIVE_RECORD_ENCRYPTION_KEY_DERIVATION_SALT=$(openssl rand -hex 64)|" .env
    sed -i "s|ACTIVE_RECORD_ENCRYPTION_PRIMARY_KEY=.*|ACTIVE_RECORD_ENCRYPTION_PRIMARY_KEY=$(openssl rand -hex 64)|" .env

    # Replace port-dependent values
    sed -i "s|^WEB_DOMAIN=.*|WEB_DOMAIN=localhost:${WEB_PORT}|" .env
    sed -i "s|^LOCAL_DOMAIN=.*|LOCAL_DOMAIN=localhost:${WEB_PORT}|" .env
    sed -i "s|^STREAMING_API_BASE_URL=.*|STREAMING_API_BASE_URL=ws://localhost:${STREAMING_PORT}|" .env

    echo "Pulling docker images..."
    docker-compose pull

    echo "Secrets generated."
    echo "Initializing database..."
    docker-compose run --rm -e DISABLE_DATABASE_ENVIRONMENT_CHECK=1 web bundle exec rake db:setup
    echo "Opening registrations..."
    docker-compose run --rm web bin/tootctl settings registrations open
    echo "Installation complete."
else
    echo "Skipping install - .env already exists"
fi
