include .envrc
MIGRATIONS_PATH = ./cmd/migrate/migration

.PHONY: test
test:
	@go test -v ./...

.PHONY: migrate-create
migration:
	@migrate create -seq -ext sql -dir $(MIGRATIONS_PATH) $(filter-out $@,$(MAKECMDGOALS))

.PHONY: migrate-up
migrate-up:
	@migrate -path=$(MIGRATIONS_PATH) -database=$(DB_ADDR) up

.PHONY: migrate-down
migrate-down:
	@migrate -path=$(MIGRATIONS_PATH) -database=$(DB_ADDR) down $(filter-out $@,$(MAKECMDGOALS))

.PHONY: seed
seed: 
	@go run cmd/migrate/seed/main.go

.PHONY: admin
admin:
	@if [ -z "$(email)" ] || [ -z "$(password)" ]; then \
		echo "Error: email and password are required. Usage: make admin email=... password=..."; \
		exit 1; \
	fi
	@ADMIN_EMAIL=$(email) ADMIN_PASSWORD=$(password) go run cmd/migrate/seed/main.go

.PHONY: gen-docs
gen-docs:
	@swag init -g ./server/main.go -d cmd,internal && swag fmt