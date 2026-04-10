#!/bin/bash
set -e

if [ -z "$1" ]; then
    echo "Usage: $0 <status-id>"
    echo "Example: $0 116379913846168025"
    exit 1
fi

STATUS_ID="$1"

if [ ! -f .env ]; then
    echo "Error: .env not found. Run make setup first."
    exit 1
fi

docker-compose run --rm -e STATUS_ID="$STATUS_ID" web rails runner '
  status_id = ENV["STATUS_ID"].to_i
  status = Status.find(status_id)
  status.destroy!
  puts "Deleted status #{status_id}"

  redis = Redis.new(url: ENV["REDIS_URL"] || "redis://redis:6379/0")
  keys = redis.keys("idempotency:*")
  keys.each do |key|
    if redis.get(key) == status_id.to_s
      redis.del(key)
      puts "Cleared idempotency key: #{key}"
    end
  end
'
