include .env

dev:
	go run ./cmd/api/main.go

seeder:
	go run ./cmd/seeder/main.go

doc:
	@swag init -g cmd/api/main.go -o docs

install:
	@go mod tidy

generate-sql:
	sqlc generate -f sqlc.yaml

migrate-create:
	migrate create -ext sql -dir database/migrations $(name)

migrate-up:
	migrate -path database/migrations -database $(DATABASE_URL) -verbose up

migrate-down:
	migrate -path database/migrations -database $(DATABASE_URL) -verbose down

migrate-force:
	migrate -path database/migrations -database $(DATABASE_URL) -verbose force $(version)

migrate-drop:
	migrate -path database/migrations -database $(DATABASE_URL) -verbose drop
