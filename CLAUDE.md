# curiositytrove

Second-hand marketplace for Switzerland. Go backend + SvelteKit frontend.

## Commands

| make target | runs |
|---|---|
| `setup` | cp .env.example → .env, go mod tidy, npm install |
| `dev` | docker compose up --build (postgres + backend + frontend) |
| `dev-backend` | source .env && go run ./cmd/server (direct, no docker) |
| `dev-frontend` | source .env && npm run dev (direct, no docker) |
| `migrate` / `migrate-down` | go run ./cmd/migrate up/down |
| `migrate-create name=desc` | new migration via migrate CLI |
| `seed` | create test accounts (admin + 5 buyers + 5 sellers), writes `backend/test-accounts.txt` |
| `test` = `test-backend` + `test-frontend` | full suite |
| `test-backend` | start docker-compose.test.yml postgres → `go test ./... -v -count=1` → tear down |
| `test-frontend` | cd frontend && npm run test (vitest) |
| `test-e2e` | npx playwright test |
| `lint` | golangci-lint (backend) + eslint/prettier (frontend) |
| `stripe-listen` | stripe listen --forward-to localhost:8081/api/v1/webhooks/stripe |

### Test DB port mismatch
`make test-backend` runs against `localhost:5433` but `docker-compose.test.yml` maps host port **5432**. If tests fail to connect, fix the compose or use `make test-backend TEST_DATABASE_URL=postgres://...@localhost:5432/...`.

## Required env vars (backend panics if missing)

`DATABASE_URL`, `JWT_SECRET`, `XAI_API_KEY`, `STRIPE_SECRET_KEY`, `STRIPE_WEBHOOK_SECRET`, `DEEPL_API_KEY`.

See `.env.example` for all optional vars and defaults.

## Architecture you'd otherwise miss

### Auth proxy
SvelteKit's `hooks.server.ts` forwards `/api/*` and `/uploads/*` → backend. Browser talks only to SvelteKit origin (`localhost:3000`). Backend sets JWT in HttpOnly cookie. **Frontend uses relative URLs only** (`/api/v1/...`) — never reintroduce `PUBLIC_API_URL`.

### Docker DATABASE_URL pattern
`.env` keeps `@localhost:5432` (for `make dev-backend`). `docker-compose.yml` overrides to `@postgres:5432` (container hostname). Don't change .env — override in compose for other service-name discrepancies.

### Stripe webhook
`POST /api/v1/webhooks/stripe` is public (no JWT) and receives raw body — it's registered **outside** the JSON middleware.

### API routing
`backend/internal/router/router.go` — all routes under `/api/v1`. Admin routes require `auth.AdminOnly` middleware. Item images served at `/uploads/` from `UPLOADS_DIR`.

### xAI model names
Uses `grok-4-latest` for both chat and vision (single unified model). The old `grok-2-vision-latest` no longer exists. Defined in `backend/pkg/xai/client.go`.

### Proxy timeouts
`hooks.server.ts` proxy fetch has `AbortSignal.timeout(60_000)` — xAI analysis can take 30s+. Auth `/me` check has 5s timeout.

## Entrypoints

All in `backend/cmd/`: `server` (HTTP), `migrate` (migration runner), `seed` (test accounts), `dbcheck` (health probe).

## Internal packages

`internal/{auth,items,negotiations,transactions,notifications,agents,addresses,profiles,admin,config,db,router}` — each domain has handler/service/repository.

## External API packages (all with mockable interfaces)

`pkg/{xai,deepl,stripe,sendcloud,swisspost}` — Swiss Post auth via `Ocp-Apim-Subscription-Key` header.

## Buyer agent matching (cross-language)

When an item is published (`POST /items/{id}/publish` → `service.Publish` → `agentSvc.OnItemPublished`), matching runs in four tiers:

1. **agent_metadata tag match** (GIN-indexed): `agent_metadata->'tags' ? keyword` — compressed, language-neutral AI metadata (brands, models, materials)
2. **Category match** (GIN-indexed): `bp.categories @> jsonb_build_array(category)` — language-independent enum values
3. **AI tags match** (GIN-indexed): `ai_tags ? keyword` — AI-generated tags are brand names/model numbers
4. **Full-text fallback**: ILIKE on title, description + all 4 `item_translations` (DeepL translations)

Matching also runs when a buyer agent is created (`OnPreferenceCreated`) — searches all existing active items.

**Critical: seed data** — seed items must go through the matching logic. The seed creates items as `draft`, then sets `status = 'active'` and calls `matchBuyerAgents()` directly. Items inserted as `active` bypass the `Publish()` handler and will never trigger agent matching.

### agent_metadata column
`items.agent_metadata` (JSONB, migration 000013, GIN-indexed via 000014) — compressed xAI-generated metadata for agent matching. Structure: `{"cat":"Electronics","tags":["apple","macbook"],"brand":"Apple","model":"MacBook Pro 14","year":2023,"cond":"like_new","new":false,"rarity":0.3,"price_range":[1500,1800],"attrs":{"ram":"16GB"}}`. Generated during `AnalyzeItem` and stored in DB. Tags are language-neutral (English brand/model names).

### Negotiation worker
- Worker runs every **10 seconds** (in `worker.go`), processing `active` negotiations with `next_action_at <= NOW()`
- Counter-offers schedule next action in 10 seconds
- Max 5 rounds, then escalates to human (`human_decision_required` notification)
- Acceptance guards prevent stalemates: seller auto-accepts if buyer offer ≥ min_price (round ≥ 2), buyer auto-accepts if seller counter ≤ max_price
- Deal price uses `d.Price` (agent's decision), falling back to `step.CurrentPrice`

### keywords column type
`buyer_preferences.keywords` was changed from `TEXT[]` to `JSONB` (migration 000008). All queries use `jsonb_array_elements_text()` instead of `unnest()`. The `ai_tags` column on `items` is also `JSONB` with a GIN index for the `?` operator.

## i18n / Language

- 4 locales: `en/de/fr/it` in `frontend/src/lib/i18n/locales/`
- Default fallback: **English** (`DEFAULT_LOCALE = 'en'`)
- On login, `(app)/+layout.svelte` sets locale to `data.user.preferredLang` from JWT
- Manual language switcher in header sets `locale.set(lang)` — persists until page reload
- `$t()` auto-updates UI; pages that fetch backend data must react to `$locale` changes (e.g. `$: $locale, search()`)
- Item content translated via DeepL on publish, served via `?lang=` query param on `GET /items/{id}` and `GET /search`

## AI chat guardrails

All xAI prompts include a `system` message restricting to marketplace context only:
> "You are an AI assistant for curiositytrove, a Swiss second-hand marketplace. Your only purpose is to help users buy and sell used items. Politely refuse any requests unrelated to listing items, analyzing item photos, refining item descriptions, negotiating prices, or setting up buying/selling agents. Never generate code, answer general questions, or engage in conversations outside the context of the marketplace."

## AI analysis storage

- `items.ai_analysis` (JSONB) — stores full `ItemSuggestions` from xAI (migration 000010)
- `item_images.ai_analysis` (JSONB) — stores per-image `ImageAnalysis` from xAI (migration 000010)
- `items.agent_metadata` (JSONB, GIN-indexed) — compressed, language-neutral agent metadata (migration 000013/000014)
- All returned in API responses, displayed on item detail page, and available to negotiation/agent matching

## User profile fields
- `salutation` (VARCHAR) and `avatar_url` (VARCHAR) added via migration 000012
- `PUT /api/v1/me` updates profile (firstName, lastName, phone, salutation, preferredLang)
- `POST /api/v1/me/avatar` for avatar upload (stores under `uploads/avatars/`)
- `userResponse()` uses camelCase JSON keys matching frontend (`firstName`, `lastName`, `preferredLang`, `avatarUrl`, `salutation`, `phone`)
`buyer_preferences.keywords` was changed from `TEXT[]` to `JSONB` (migration 000008). All queries use `jsonb_array_elements_text()` instead of `unnest()`. The `ai_tags` column on `items` is also `JSONB` with a GIN index for the `?` operator.

## i18n / Language

- 4 locales: `en/de/fr/it` in `frontend/src/lib/i18n/locales/`
- Default fallback: **English** (`DEFAULT_LOCALE = 'en'`)
- On login, `(app)/+layout.svelte` sets locale to `data.user.preferredLang` from JWT
- Manual language switcher in header sets `locale.set(lang)` — persists until page reload
- `$t()` auto-updates UI; pages that fetch backend data must react to `$locale` changes (e.g. `$: $locale, search()`)
- Item content translated via DeepL on publish, served via `?lang=` query param on `GET /items/{id}` and `GET /search`

## AI chat guardrails

All xAI prompts include a `system` message restricting to marketplace context only:
> "You are an AI assistant for curiositytrove, a Swiss second-hand marketplace. Your only purpose is to help users buy and sell used items. Politely refuse any requests unrelated to listing items, analyzing item photos, refining item descriptions, negotiating prices, or setting up buying/selling agents. Never generate code, answer general questions, or engage in conversations outside the context of the marketplace."

## AI analysis storage

- `items.ai_analysis` (JSONB) — stores full `ItemSuggestions` from xAI
- `item_images.ai_analysis` (JSONB) — stores per-image `ImageAnalysis` from xAI
- Both returned in API responses, displayed on item detail page, and available to negotiation agents

## Conventions

- Error wrapping: `fmt.Errorf("context: %w", err)`
- Migrations: `backend/migrations/NNNNNN_name.{up,down}.sql` via golang-migrate
- DB: pgxpool (max 25), no ORM, `gen_random_uuid()` for PKs
- i18n locales: `frontend/src/lib/i18n/locales/{en,de,fr,it}.json`
- Frontend: Svelte 5 + TypeScript only; API via `src/lib/api/`, no fetch in components
- `CLAUDE.md` mirrors this file — keep both in sync
