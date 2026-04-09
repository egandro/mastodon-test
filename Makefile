.PHONY: setup start stop reset add-user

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
