# INDICO OTT Integration Service

Take-home assignment: OTT Integration Service for NETPLAY Premium - Go + Gin backend, React frontend.

---

## How to Run

### Backend

**Prerequisites:** Go 1.22+

```bash
cd backend
cp .env.example .env
go mod tidy
go run ./cmd/server
```

Server starts on `http://localhost:8080`.

Swagger UI is available at `http://localhost:8080/swagger/index.html` once the server is running.

### Frontend

**Prerequisites:** Node.js 18+

```bash
cd frontend
npm install
npm run dev
```

Frontend starts on `http://localhost:5173`.

### Full Flow

1. Start the backend (`localhost:8080`)
2. Start the frontend (`localhost:5173`)
3. Call the subscribe endpoint to simulate an external purchase:

```bash
curl -X POST http://localhost:8080/api/subscribe \
  -H "Content-Type: application/json" \
  -d '{"userId":"user-1","msisdn":"081234567890","provider":"netplay","plan":"PREMIUM_30D"}'
```

4. Copy the activation link from the `message` field in the response
5. Open the link in the browser (e.g. `http://localhost:5173/activation/A3X9KL`)
6. Read the T&C, check the agreement box, and click **Aktivasi Sekarang**

---

## Environment Variables

### Backend

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP listen port |
| `NETPLAY_BASE_URL` | - | **Required.** NETPLAY API base URL. |
| `FRONTEND_URL` | `http://localhost:5173` | Used to construct the activation link in the subscribe response |

### Frontend

No environment variables are required. The Vite dev server proxies `/api/*` requests to `http://localhost:8080` automatically.

---

## Architecture

```
backend/
├── cmd/server/main.go            - wiring: constructs all layers, registers routes
└── internal/
    ├── model/         model.go   - shared request/response structs (no internal deps)
    ├── provider/      provider.go - Provider interface + normalized result types
    │                  registry.go - provider registry
    │   └── netplay/   netplay.go  - NETPLAY HTTP client; translates NETPLAY ↔ normalized types
    ├── store/         memory.go  - thread-safe in-memory store (sync.RWMutex map)
    ├── service/       ott.go     - business logic; bridges handlers ↔ providers + store
    └── handler/       *.go       - thin Gin handlers (bind → service → HTTP response)

frontend/
└── src/
    ├── api/           client.ts  - typed fetch wrapper for all 3 backend endpoints
    ├── pages/         ActivationPage.tsx - single-page activation flow (all states)
    ├── App.tsx                   - router, /activation/:code route
    └── index.css                 - mobile-first styles, NETPLAY branding
```

**Dependency direction:** `handler → service → provider + store + model`. The `netplay` package only imports `provider` (the interface). No import cycles.

**Provider abstraction:** All OTT providers implement a single `Provider` interface (`Name`, `Subscribe`, `Activate`, `GetStatus`). Adding a new provider means creating a new sub-package under `internal/provider/` and registering it in `main.go` - no other changes required.

**Normalization:** NETPLAY-specific JSON field names and response shapes are translated inside `internal/provider/netplay`. The service and handler layers never see provider-specific types.

**Backend API contract:**

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/subscribe` | Post-purchase hook. Calls NETPLAY, generates 6-char activation code, returns SMS-style link. |
| `POST` | `/api/activate` | Activate using the 6-char code from the link. |
| `GET` | `/api/subscription-status?code=` | Get current subscription status (falls back to local cache if NETPLAY is unavailable). |
| `GET` | `/api/providers` | List registered providers. |

**Frontend flow:**

| Screen | Trigger |
|---|---|
| T&C landing page | Default state - checkbox enables the Aktivasi Sekarang button |
| Loading | Button clicked, waiting for activate API response |
| Aktivasi Sukses | Activation successful |
| Already active | Status check on load returns `active` |
| Error / Invalid | Network failure or unknown code |

---

## Local Persistence

**Choice: in-memory `sync.RWMutex` map.**

Rationale: the assignment scope is a single-process local demo. An in-memory store needs zero setup, has no operational dependencies, and fully supports the required flows. The store is isolated behind a simple interface - swapping it for Redis or PostgreSQL requires only replacing `internal/store/memory.go` with no changes to the service or handler layers.

Trade-off: state is lost on restart. Activation codes generated before a restart cannot be used afterward.

---

## Assumptions

- Provider name in the subscribe request is case-insensitive (`NETPLAY`, `netplay` all resolve to the same provider).
- The 6-character alphanumeric activation code is the only identifier exposed to the frontend. The NETPLAY `activationToken` (UUID) is kept internal.
- NETPLAY does not require a separate authentication step; the `Idempotency-Key` header is the only extra header needed on subscribe.
- If the NETPLAY status API is unavailable during a `GET /api/subscription-status` call, the endpoint returns locally cached state rather than an error (partial failure handling).
- The "Buka Netplay" button on the success screen links to the external NETPLAY app. Actual deep-link URL is out of scope.

---

## Known Limitations

- **No token expiry enforcement.** The service does not check `tokenExpiresAt` before forwarding activate requests. Expired codes are forwarded to NETPLAY, which may accept or reject them.
- **In-memory state resets on restart.** Not suitable for production without a persistent store.
- **Single provider only.** The registry and interface support multiple providers, but only NETPLAY is implemented.
- **No retry policy.** Failed outbound NETPLAY calls surface immediately as `502` responses. No exponential backoff.
- **No structured logging.** `gin.Default()` provides basic request logging only.
- **SMS simulation only.** The activation link is returned in the API response body. No real SMS delivery.

---

## What Would Be Improved With More Time

- Persistent store (PostgreSQL or Redis) behind the existing `Store` interface
- Token expiry check before forwarding activate requests
- Structured logging (`slog` or `zap`) with request ID propagation
- Retry with jitter for outbound provider calls
- Docker + docker-compose for one-command local setup
- CI setup (GitHub Actions: `go test`, `npm run build`)
- Accessibility polish on the frontend (focus management, ARIA labels)

---

## AI Usage

AI (Claude) was used as a thinking tool to accelerate decision-making throughout the assignment - not to generate code blindly, but to reason through options faster.

Examples of decisions where AI was consulted:

- **Where to put normalization logic:** debated whether translation between NETPLAY types and internal types should live in the provider package or the service layer. AI helped think through the trade-off - keeping it in the provider package means the service stays clean and never imports provider-specific types, which makes adding a second provider easier.
- **In-memory store design (pointer vs. copy on Get):** considered whether `Get` should return a pointer or a copy. AI helped reason through the race condition - returning a pointer and unlocking lets callers mutate it outside the lock, so returning a copy plus a separate `Update(code, mutator)` method was chosen.
- **Error propagation pattern:** considered using a single generic error vs. typed sentinel errors. AI helped weigh the trade-off - sentinel errors (`ErrNotFound`, `ErrAlreadyActivated`, etc.) let handlers map to precise HTTP status codes without string matching, which is more reliable and easier to test.
- **Status endpoint fallback behavior:** debated whether a NETPLAY status API failure should return 502 or fall back to local state. AI helped assess the UX impact - a user checking status mid-outage should still see their last known state rather than an error page.
- **Frontend state shape:** considered whether to use a single status string + separate flag fields or a discriminated union (`{ kind: 'pending' | 'activating' | 'success' | ... }`). AI helped reason through exhaustiveness - the discriminated union makes it impossible to render a loading spinner without the right payload attached.
