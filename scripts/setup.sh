#!/bin/bash
set -e

if [ ! -f .env ]; then
    echo "Error: .env not found."
    echo "  cp .env.example .env"
    echo "  ./scripts/create-secrets.sh >> .env"
    echo "  Then edit .env to customize ports/setting before running setup."
    exit 1
fi

if ! grep -q '^SECRET_KEY_BASE=' .env || grep -q 'you_need_to_create_keys' .env; then
    echo "Error: Secrets not generated in .env."
    echo "  ./scripts/create-secrets.sh >> .env"
    exit 1
fi

echo "Pulling docker images..."
docker-compose pull

echo "Starting services..."
docker-compose up -d

echo "Initializing database..."
docker-compose run --rm -e DISABLE_DATABASE_ENVIRONMENT_CHECK=1 web bundle exec rake db:setup

echo "Opening registrations..."
docker-compose run --rm web bin/tootctl settings registrations open

echo ""
echo "Installation complete. Go to http://localhost:3000"
