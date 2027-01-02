.PHONY: dev up down migrate api web site generate check-generated test lint vision-setup build

VISION_PY := vision/.venv/bin/python

## dev: start dependencies, migrate, run API and web together
dev:
	./scripts/dev.sh

## up / down: local Postgres and MinIO
up:
	docker compose up -d --wait postgres minio
	docker compose up minio-init

down:
	docker compose down

migrate:
	set -a; . ./.env; set +a; go run ./cmd/migrate

api:
	set -a; . ./.env; set +a; go run ./cmd/api

web:
	npm run dev --workspace @sparmetric/web

## site: the public Legio landing page on :4321 (needs the API running for the form)
site:
	npm run dev --workspace @sparmetric/site

## generate: regenerate Go server stubs and the TypeScript client from api/openapi.yaml
generate:
	go generate ./...
	npm run generate --workspace @sparmetric/api-client

## check-generated: fail if generated code is out of date with the spec
check-generated: generate
	git diff --exit-code -- internal/api/gen.go packages/api-client/src/schema.d.ts

vision-setup:
	python3 -m venv vision/.venv
	$(VISION_PY) -m pip install --quiet --upgrade pip
	$(VISION_PY) -m pip install --quiet -e "vision[dev]"

test:
	go test ./...
	npm test
	$(VISION_PY) -m pytest vision

lint:
	test -z "$$(gofmt -l .)"
	go vet ./...
	npm run lint
	npm run typecheck
	$(VISION_PY) -m ruff check vision
	$(VISION_PY) -m ruff format --check vision

build:
	go build -o bin/api ./cmd/api
	go build -o bin/migrate ./cmd/migrate
	npm run build --workspace @sparmetric/web
	npm run build --workspace @sparmetric/site
