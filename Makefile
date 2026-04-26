.PHONY: setup dev build migrate migrate-down migrate-create seed lint test test-backend test-frontend clean

# ─── Setup ───────────────────────────────────────────────────────────────────
setup:
	cp -n .env.example .env || true
	cd backend && go mod tidy
	cd frontend && npm install

# ─── Development ─────────────────────────────────────────────────────────────
dev:
	docker compose up --build

dev-backend:
	cd backend && set -a && . ../.env && set +a && go run ./cmd/server

dev-frontend:
	cd frontend && set -a && . ../.env && set +a && npm run dev

# ─── Build ───────────────────────────────────────────────────────────────────
build:
	docker compose build

# ─── Migrations ──────────────────────────────────────────────────────────────
migrate:
	cd backend && DATABASE_URL=$$(grep '^DATABASE_URL=' ../.env | cut -d= -f2-) go run ./cmd/migrate up

migrate-down:
	cd backend && DATABASE_URL=$$(grep '^DATABASE_URL=' ../.env | cut -d= -f2-) go run ./cmd/migrate down

seed:
	cd backend && set -a && . ../.env && set +a && go run ./cmd/seed

migrate-create:
	@test -n "$(name)" || (echo "Usage: make migrate-create name=description" && exit 1)
	cd backend && migrate create -ext sql -dir migrations -seq $(name)

# ─── Linting ─────────────────────────────────────────────────────────────────
lint:
	cd backend && golangci-lint run ./...
	cd frontend && npm run lint

# ─── Testing ─────────────────────────────────────────────────────────────────
test: test-backend test-frontend

test-backend:
	docker compose -f docker-compose.test.yml up -d --wait
	cd backend && TEST_DATABASE_URL="postgres://troedelmarkt:testpassword@localhost:5433/troedelmarkt_test?sslmode=disable" \
		go test ./... -v -count=1
	docker compose -f docker-compose.test.yml down

test-frontend:
	cd frontend && npm run test

test-e2e:
	cd frontend && npx playwright test

# ─── Stripe CLI (webhook forwarding for local dev) ───────────────────────────
stripe-listen:
	stripe listen --forward-to localhost:8081/api/v1/webhooks/stripe

# ─── Clean ───────────────────────────────────────────────────────────────────
clean:
	docker compose down -v
	docker compose -f docker-compose.test.yml down -v
