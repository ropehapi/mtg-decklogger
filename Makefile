APP_NAME=mtg-decklogger
API_HOST=http://localhost
API_PORT=8000

run:
	go run .

dev:
	air

test:
	go test ./...

vet:
	go vet ./...

migrate:
	go run . migrate

routes:
	go run . route:list

build:
	sudo docker compose build

up:
	sudo docker compose up -d

down:
	sudo docker compose down

# Derruba tudo e remove os volumes (Postgres e Mongo)
reset:
	sudo docker compose down -v

# Limpa cache e reconstroi
rebuild:
	sudo docker compose build --no-cache

# Testa se a API está respondendo
health:
	curl -i $(API_HOST):$(API_PORT)/up

# Faz um commit
gcm:
	@if [ -z "$(m)" ]; then \
		echo "Erro: é necessário fornecer uma mensagem de commit."; \
		exit 1; \
	fi
	@git add . && git commit -m "$(m)"

fmt:
	gofmt -w $$(go list -f '{{.Dir}}' ./...)

.PHONY: run dev test vet migrate routes build up down reset rebuild health gcm fmt
