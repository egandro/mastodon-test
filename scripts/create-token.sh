#!/bin/bash
set -e

if [ -z "$1" ]; then
    echo "Usage: $0 <login>"
    echo "Example: $0 alice"
    exit 1
fi

if [ ! -f .env ]; then
    echo "Error: .env not found. Run make setup first."
    exit 1
fi

docker-compose run --rm -e LOGIN="$1" web rails runner "
  account = Account.find_by(username: ENV['LOGIN'])
  abort 'User not found: ' + ENV['LOGIN'] unless account
  user = account.user

  app = Doorkeeper::Application.where(name: 'cli-client').first_or_create!(redirect_uri: 'urn:ietf:wg:oauth:2.0:oob', scopes: 'read write follow push', superapp: true)

  token = Doorkeeper::AccessToken.create!(
    resource_owner_id: user.id,
    application_id: app.id,
    scopes: 'read write follow push'
  )

  puts token.token
"
