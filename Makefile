.PHONY: setup start stop reset add-user create-token delete-post clear-idempotency

setup:
	./scripts/setup.sh

start:
	docker-compose up -d

stop:
	docker-compose down

reset:
	docker-compose down -v

add-user:
	./scripts/add-user.sh $(LOGIN) $(EMAIL)

create-token:
	./scripts/create-token.sh $(LOGIN)

delete-post:
	./scripts/delete-post.sh $(STATUS_ID)

clear-idempotency:
	./scripts/clear-idempotency.sh $(CHECKSUM)
