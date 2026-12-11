include .env
export

COMPOSE = docker compose -f deployments/docker-compose.yaml --env-file .env

.PHONY: create_env up down logs

up:
	$(COMPOSE) up -d --build

up-db:
	$(COMPOSE) up -d db

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f app

ps:
	$(COMPOSE) ps

migrate-up:
	goose up

migrate-down:
	goose down

migrate-status:
	goose status

# make migrate-new name=create_products_table
migrate-new:
	goose -s create $(name) sql

create_env:
	@if [ ! -f .env ]; then \
		cp .env.example .env;
	else \
		echo ".env уже существует, перезапись отменена"; \
	fi