.PHONY: prepare start stop purge add-user

prepare:
	./scripts/prepare.sh

start:
	docker-compose up -d

stop:
	docker-compose down

purge: stop
	docker-compose down -v
	rm -f .env

add-user:
	./scripts/add-user.sh $(LOGIN) $(EMAIL)
