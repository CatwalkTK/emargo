.PHONY: dev-api dev-web build-api build-web test-api docker-up docker-down

dev-api:
	cd apps/api && go run ./cmd/server

dev-web:
	API_URL=http://localhost:8080 npm --prefix apps/web run dev

build-api:
	cd apps/api && go build -o bin/api ./cmd/server

build-web:
	npm --prefix apps/web run build

test-api:
	cd apps/api && go test ./...

docker-up:
	test -f .env.docker || cp .env.docker.example .env.docker
	docker compose up --build

docker-down:
	docker compose down
