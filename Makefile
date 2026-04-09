.PHONY: install start stop purge add-user

install:
	./scripts/install.sh

start:
	docker-compose up -d

stop:
	docker-compose down

purge: stop
	rm -rf postgres14 redis public/system
	rm -f .env

add-user:
	./scripts/add-user.sh $(LOGIN) $(EMAIL) $(PASSWORD)
