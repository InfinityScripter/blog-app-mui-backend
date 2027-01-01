SHELL := /bin/bash
GO ?= go
API := internal/generated/openapi
SPECS := $(filter-out definitions codegen codegen-definitions,$(basename $(notdir $(wildcard api/*.yaml))))

# A server where tests may create databases. `make db-up` starts it.
export TEST_DATABASE_URL ?= postgresql://postgres:postgres@127.0.0.1:5432/postgres

.PHONY: update update-api update-mocks check lint format test test-unit test-testsuite test-deploy build run db-up db-down

# Regenerate everything that is generated: handlers API from api/*.yaml and mocks from interfaces.
update: update-api update-mocks

update-api:
	@rm -rf $(API) && mkdir -p $(API)/definitions
	@$(GO) tool oapi-codegen -config api/codegen-definitions.yaml -package definitions \
		-o $(API)/definitions/definitions.gen.go api/definitions.yaml
	@for spec in $(SPECS); do \
		package=$${spec//-/}; mkdir -p $(API)/$$package; \
		$(GO) tool oapi-codegen -config api/codegen.yaml -package $$package \
			-o $(API)/$$package/$$package.gen.go api/$$spec.yaml || exit 1; \
	done

update-mocks:
	@$(GO) generate ./internal/...

# Linters and all Go tests. CI also runs the contract tests and the test of the deploy script.
check: lint test

lint:
	@$(GO) vet ./...
	@golangci-lint run

format:
	@golangci-lint run --fix

# Unit tests do not need a database.
test-unit:
	@$(GO) test -short ./...

# Unit and repository tests. They need PostgreSQL, see `make db-up`.
test:
	@$(GO) test ./...

# Contract tests in Python against the built binary. They need PostgreSQL and the client psql.
test-testsuite: build
	@testsuite/run.sh

# The script that switches the server to a new release, with fakes instead of systemd.
test-deploy:
	@deploy/release_test.sh

build:
	@CGO_ENABLED=0 $(GO) build -trimpath -o bin/app ./cmd/app

# The variables come from .env when there is one.
run:
	@set -a; if [ -f .env ]; then . ./.env; fi; exec $(GO) run ./cmd/app

db-up:
	@docker compose up -d --wait postgres

# The data stays. `docker compose down --volumes` deletes it.
db-down:
	@docker compose down
