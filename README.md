# RE Partners take home task - Pack Calculator

Calculates the optimal pack distribution for a customer order under the
constraints:

1. Only whole packs can be sent.
2. Minimize the total number of items shipped (overshoot).
3. Among solutions with minimum overshoot, minimize the number of packs.

Pack sizes are runtime-configurable, no code changes needed to add, remove, or modify them.

## Live demo

**https://repartners-pack-calc.fly.dev**

Single Docker container, ~8 MB image, deployed on Fly.io (Amsterdam).
Both UI and API are served from one Go binary with the React build
embedded via `//go:embed`.

## Quick start with Docker

```bash
docker build -t pack-calc .
docker run --rm -p 8080:8080 pack-calc
# open http://localhost:8080
```

Custom pack sizes via environment variable:

```bash
docker run --rm -p 8080:8080 \
  -e PACK_SIZES="100,200,500,1000" \
  pack-calc
```

## Local development

Backend:

```bash
cd backend
go run ./cmd/server         # listens on :8080
go test ./... -race         # all tests, race detector on
```

Frontend (in a second terminal):

```bash
cd frontend
npm install
npm run dev                 # http://localhost:5173, proxies /api to :8080
```

## API

| Method | Path | Description |
|--------|------|-------------|
| `GET`  | `/healthz` | Health check |
| `GET`  | `/api/pack-sizes` | Current allowed pack sizes |
| `PUT`  | `/api/pack-sizes` | Replace the pack-size list |
| `POST` | `/api/calculate` | Calculate optimal packs for an order |

### Examples

```bash
# Current sizes
curl https://repartners-pack-calc.fly.dev/api/pack-sizes
# {"sizes":[250,500,1000,2000,5000]}

# Calculate for 12001 items
curl -X POST https://repartners-pack-calc.fly.dev/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"order":12001}'
# {"packs":[{"size":5000,"count":2},{"size":2000,"count":1},
#  {"size":250,"count":1}],"totalItems":12250,"totalPacks":4}

# Replace sizes
curl -X PUT https://repartners-pack-calc.fly.dev/api/pack-sizes \
  -H "Content-Type: application/json" \
  -d '{"sizes":[100,200,500]}'
# {"sizes":[100,200,500]}
```

### Errors

Validation failures from the domain layer map to `400 Bad Request`
with a JSON body `{"error": "..."}`. Example:

```bash
curl -X POST .../api/calculate -d '{"order":-1}'
# 400 Bad Request
# {"error":"order cannot be negative: got -1"}
```

## Algorithm

The calculator uses dynamic programming over a window
`t ∈ [0, order + maxPackSize]`.

For each `t`, two arrays are filled:

- `packCount[t]` — minimum packs needed to reach exactly `t` items.
- `parent[t]` — the size of the last pack added when reaching `t`,
  used to reconstruct the chosen combination by walking back to 0.

The answer is the smallest reachable `t ≥ order` along with
its `packCount` (since each cell stores the minimum).

**Why `order + maxPackSize` is a sufficient horizon:** if the optimal
`T` exceeded `order + maxPackSize`, removing any one pack from the
optimal combination would still satisfy `T' ≥ order` with smaller
overshoot — contradicting optimality.

**Why DP instead of greedy:** greedy "take largest pack first" fails on
non-canonical sets. Example: `sizes=[23, 31, 53]`, `order=263`. Greedy
picks `5×53=265` (overshoot 2, 5 packs). DP finds `2×23 + 7×31 = 263`
(overshoot 0, 9 packs) — better by rule #2 which takes precedence.

Time/space: `O((order + maxSize) × |sizes|)`. To keep this bounded,
inputs are size checked - see the **Input limits** section below. For
orders larger than the cap, we would chunk: greedy fill with the 
largest pack, then DP the remainder.

## Input limits

To keep memory and CPU bounded on the small Fly.io VM, all inputs are
size checked at the domain layer with HTTP-level body limits on top:

| Limit | Value | Where enforced |
|-------|-------|----------------|
| `MaxOrder` | 1,000,000 | `packs.Calculate` |
| `MaxPackSize` | 1,000,000 | `packs.NewPackSize`, `packs.ValidatePackSizes` |
| `MaxPackSizesCount` | 100 | `packs.ValidatePackSizes` |
| Request body | 64 KB | `http.MaxBytesReader` in `decodeJSON` |
| `ReadTimeout` / `WriteTimeout` | 10 s | `cmd/server/main.go` |
| `IdleTimeout` | 60 s | `cmd/server/main.go` |

Values are sized so that the DP horizon (`order + maxPackSize`) keeps
peak memory under ~32 MB, leaving headroom on a 256 MB VM. Violations
return `400 Bad Request` with sentinel error wrapped.

`json.Decoder.DisallowUnknownFields()` rejects unrecognised JSON keys
so client typos surface immediately rather than silently no-op.

## Storage

Pack sizes live in memory (`sync.RWMutex` + `[]PackSize`), seeded from
the `PACK_SIZES` env var on startup.

- The only state is a small list of integers (~5–20 entries),
  read-heavy and rarely written.
- A database would add deployment complexity (extra container or
  managed service) without solving a real problem.
- `PackSizeRepository` is an interface; swapping in a Postgres
  implementation later is a one line change in `cmd/server/main.go`.

Trade-off: changes via `PUT /api/pack-sizes` are lost on container
restart. The seed from `PACK_SIZES` is always present.

## Testing

```bash
cd backend
go test ./... -race
```

What's covered:

- **Calculator** — table-driven tests including all spec examples
  (1, 250, 251, 501, 12001), coprime sizes that break greedy
  (`[23, 31, 53]`), single-pack-size edge cases, error paths.
- **Repository** — concurrency under `-race`, defensive copying on
  `Get()`, atomic `Replace()` semantics.
- **HTTP layer** — end-to-end integration via `httptest.NewServer`:
  status codes, error mapping, method-not-allowed.

`go vet ./...` and the race detector run in CI on every push and PR.

## Deployment

Auto-deploys to Fly.io on push to `main`:

- `.github/workflows/ci-cd.yml` runs `go test -race` and `go vet`,
  then `flyctl deploy --remote-only` if tests pass.
- `fly.toml` defines a 256 MB shared-CPU VM in `ams` with
  `auto_stop_machines = 'stop'` — the machine sleeps when idle to
  conserve free-tier credits.

## Tech stack

- **Backend:** Go 1.26
- **Frontend:** React 19, TypeScript, Vite
- **Build:** Multi-stage Docker (`node:20-alpine` → `golang:1.26-alpine`
  → `distroless/static-debian12:nonroot`)
- **Hosting:** Fly.io
- **CI/CD:** GitHub Actions
