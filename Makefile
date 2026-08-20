# Replace postgres connection string and schema path if needed
DB_URL="postgres://postgres:postgres@localhost:5432/gator?sslmode=disable"
SCHEMA_DIR=./sql/schema

.PHONY: reset-db
reset-db:
	goose -dir $(SCHEMA_DIR) postgres $(DB_URL) down
	goose -dir $(SCHEMA_DIR) postgres $(DB_URL) up