#!/bin/bash
set -e

if [ -z "$1" ] || [ -z "$2" ] || [ -z "$3" ]; then
    echo "Usage: $0 <login> <email> <password>"
    exit 1
fi

docker-compose run --rm web bundle exec rake mastodon:accounts:create \
    USERNAME=$1 \
    EMAIL=$2 \
    PASSWORD=$3 \
    CONFIRM=
