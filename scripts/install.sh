#!/bin/bash
set -e

echo "Generating secrets..."
SECRET_KEY_BASE=$(docker run -it ghcr.io/mastodon/mastodon:v4.5.8 bin/rake secret)
OTP_SECRET=$(docker run -it ghcr.io/mastodon/mastodon:v4.5.8 bin/rake secret)
PAPERCLIP_SECRET=$(docker run -it ghcr.io/mastodon/mastodon:v4.5.8 bin/rake secret)

cp .env.example .env

sed -i "s|SECRET_KEY_BASE=.*|SECRET_KEY_BASE=$SECRET_KEY_BASE|" .env
sed -i "s|OTP_SECRET=.*|OTP_SECRET=$OTP_SECRET|" .env
sed -i "s|PAPERCLIP_SECRET=.*|PAPERCLIP_SECRET=$PAPERCLIP_SECRET|" .env

echo "Secrets generated."
echo "Initializing database..."
docker-compose run --rm web bundle exec rake db:setup
echo "Creating assets..."
docker-compose run --rm web bundle exec rake assets:precompile
echo "Installation complete."
