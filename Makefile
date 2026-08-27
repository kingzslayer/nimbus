.DEFAULT_GOAL := help

.PHONY: help install auth finance worker web build test vet tidy web-check check db-create db-migrate db-hash

help:
	@echo "nimbus"
	@echo ""
	@echo "  make install      install web dependencies"
	@echo "  make db-create    create the nimbus role and databases"
	@echo "  make db-migrate   apply migrations for auth and finance"
	@echo "  make db-hash      rehash migration checksums after editing a migration"
	@echo ""
	@echo "  make auth         run the auth service on :8000"
	@echo "  make finance      run the finance service on :8100"
	@echo "  make worker       run the finance sync worker"
	@echo "  make web          run the web app on :3000"
	@echo ""
	@echo "  make check        build, vet and test everything"
	@echo "  make build        build the go services and the web app"
	@echo "  make test         run the go tests"
	@echo "  make tidy         tidy go modules"

install:
	pnpm install

auth:
	go run ./services/auth/cmd/server

finance:
	go run ./services/finance/cmd/server

worker:
	go run ./services/finance/cmd/worker

web:
	pnpm -C apps/web dev

build:
	go build ./...
	pnpm -C apps/web build

test:
	go test ./...

vet:
	go vet ./...

tidy:
	go mod tidy

web-check:
	pnpm -C apps/web exec tsc --noEmit

check: build vet test web-check

db-create:
	psql -d postgres -c "CREATE ROLE nimbus WITH LOGIN PASSWORD 'nimbus' CREATEDB" -c "CREATE DATABASE nimbus OWNER nimbus" -c "CREATE DATABASE nimbus_atlas_dev OWNER nimbus"

db-migrate:
	cd services/auth && atlas migrate apply --env local
	cd services/finance && atlas migrate apply --env local

db-hash:
	cd services/auth && atlas migrate hash
	cd services/finance && atlas migrate hash
