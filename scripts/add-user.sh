#!/bin/bash
set -e

if [ -z "$1" ] || [ -z "$2" ]; then
    echo "Usage: $0 <login> <email>"
    exit 1
fi

if [ ! -f .env ]; then
    echo "Error: .env not found. Run make setup first."
    exit 1
fi

docker-compose run --rm -e USERNAME="$1" -e EMAIL="$2" web rails runner "
  password = SecureRandom.hex(16)
  account = Account.create!(username: ENV['USERNAME'])
  user = User.new(email: ENV['EMAIL'], password: password, agreement: true)
  user.account = account
  user.skip_confirmation!
  user.approved = true
  user.save!(validate: false)
  puts 'OK'
  puts \"Username: #{ENV['USERNAME']}\"
  puts \"Email: #{ENV['EMAIL']}\"
  puts \"Password: #{password}\"
"
docker-compose run --rm web bin/tootctl accounts approve "$1"
