#!/bin/bash
set -e

if [ ! -f .env ]; then
    echo "Error: .env not found."
    echo "  cp .env.example .env"
    echo "  ./scripts/create-secrets.sh >> .env"
    echo "  Then edit .env to customize ports/setting before running setup."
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


echo ""
echo "make add-user LOGIN=alice EMAIL=alice@example.com"
echo "make create-token LOGIN=alice"

