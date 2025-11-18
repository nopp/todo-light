COMPOSE ?= docker compose

.PHONY: dev down logs

dev:
	$(COMPOSE) up --build

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f
