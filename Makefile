.PHONY: up down run test

up:
	docker-compose up -d

down:
	docker-compose down -v

run:
	go run main.go

test:
	go test -v ./...

db-shell:
	docker exec -it myapp_postgres psql -U postgres -d myapp