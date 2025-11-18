COMPOSE ?= docker compose

.PHONY: dev stop logs

dev:
	$(COMPOSE) up -d --build

stop:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f
