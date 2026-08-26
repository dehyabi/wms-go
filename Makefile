.PHONY: help up down logs backend frontend db-only seed migrate docs

help:
	@echo "Common commands:"
	@echo "  make up          - start all services (db + redis + api + web)"
	@echo "  make down        - stop all services"
	@echo "  make logs        - tail logs from all services"
	@echo "  make db-only     - start only db + redis"
	@echo "  make seed        - create default admin user (run inside api container)"
	@echo "  make migrate     - run DB migrations"
	@echo "  make backend     - open backend directory"

up:
	docker compose up -d

down:
	docker compose down

logs:
	docker compose logs -f --tail=100

db-only:
	docker compose up -d postgres redis

seed:
	cd wms-backend && go run ./scripts/seed.go

migrate:
	cd wms-backend && make migrate

docs:
	cd wms-backend && make docs

backend:
	cd wms-backend

frontend:
	cd wms-frontend
