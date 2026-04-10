#!/bin/bash
set -e

if [ -z "$1" ]; then
    echo "Usage: $0 <checksum>"
    echo "Example: $0 b4212c00100b9dd223438880e02398b9b46f90a22d11b941af3aab0128a766b5"
    exit 1
fi

if [ ! -f .env ]; then
    echo "Error: .env not found. Run make setup first."
    exit 1
fi

CHECKSUM="$1"

docker-compose run --rm -e CHECKSUM="$CHECKSUM" web rails runner '
  checksum = ENV["CHECKSUM"]
  redis = Redis.new(url: ENV["REDIS_URL"] || "redis://redis:6379/0")
  keys = redis.keys("idempotency:*:#{checksum}")
  if keys.any?
    redis.del(*keys)
    puts "Cleared #{keys.size} idempotency key(s) for: #{checksum}"
  else
    puts "No idempotency keys found for: #{checksum}"
  end
'
