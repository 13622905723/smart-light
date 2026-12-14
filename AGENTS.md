# AGENTS.md

## Build & Run

```bash
# Dev (reads configs/config.dev.yaml, listens on 0.0.0.0:8000)
go run ./cmd/dev/

# Build
go build ./cmd/dev/

# Release (requires configs/config.release.yaml, which does NOT exist yet)
go run ./cmd/release/

# Swagger doc generation (re-run after adding/modifying handler swag annotations)
swag init -g cmd/dev/main.go -o docs/
```

## Architecture

```
cmd/dev/main.go → initialize.Initialize("dev")
  ├─ config.SetupSetting() → reads configs/config.dev.yaml via Viper
  ├─ initial.InitZap() → lumberjack rotation, stored in global.G_logger
  └─ routers.Router(r)
       ├─ CORS + Recovery middleware
       ├─ GET /swagger/*any
       └─ /api group → iterates ApiV1RouterFns (populated by init() in routers/*.go)
            ├─ /api/v1/ocr/recognize   POST
            └─ /api/v1/asr/transcribe  POST
                /api/v1/asr/realtime   GET (WebSocket)
```

## Adding a New API Endpoint (8 steps)

1. **`internal/types/domain.go`** — Request/Response DTOs with `json` + `binding` tags
2. **`internal/ecode/domain.go`** — Error codes, base = new domain × 10000 (ASR=10100, OCR=10000)
3. **`third_party/domain/svc/`** — External API client (`client.go` + `type.go`). Constructor `NewXxxClient(apiKey, model string)`, methods take `ctx context.Context`
4. **`internal/config/config.go`** — Add config struct + `mapstructure` tags + global var + `ReadSection()` call
5. **`configs/config.dev.yaml`** — Add config section (capitalized first letter matching mapstructure tag)
6. **`internal/services/domain.go`** — Interface + implementation. Log detailed errors with `global.G_logger`, return `ecode.ErrXxx` to handler
7. **`internal/handlers/domain.go`** — Interface + `asrHandler` struct pattern. Handler validates params, calls service, uses `response.Failed/Success`
8. **`internal/routers/domain.go`** — `init()` appends closure to `ApiV1RouterFns`, creates handler, registers routes on group

Run `swag init -g cmd/dev/main.go -o docs/` after step 8.

## Error Handling Convention

- **Service layer**: `global.G_logger.Error("msg", zap.Error(err), zap.String("key", val))` → then `return nil, ecode.ErrXxxFailed`
- **Handler layer**: `response.Failed(c, err.Error(), nil)` or `response.FailedWithCode(c, code, msg)`
- **Never return raw error details to clients** — ecode messages are user-facing abstract descriptions
- **Realtime (WebSocket)**: service logs errors, pushes `{"event":"error","code":...,"message":...}` to the client

## Config System

- Viper reads `configs/config.{env}.yaml` (`env` = first arg to `Initialize()`)
- YAML keys must match Go struct field **first letter case** (mapstructure tag)
- Config structs → global vars (e.g. `config.GlmVisionSetting`)
- API keys/secrets live directly in YAML — **do not commit real credentials**

## Logging

- `global.G_logger` = global `*zap.Logger` initialized by `internal/initialize/initial/zap.go`
- `dev` mode → console output (human-readable); `!dev` → JSON
- Lumberjack auto-rotates: path/maxSize/maxBackups/maxAge/compress from config `Log` section

## WebSocket Realtime

- `GET /api/v1/asr/realtime` upgrades via `gorilla/websocket.Upgrader` (in handler)
- Handler reads first message (JSON init params), passes conn + msg to service
- **Handler returns immediately** — service spawns goroutines for audio forwarding + result forwarding
- Cleanup goroutine closes both FunASR client and client WebSocket conn after both streams end

## Third-Party Client Pattern

```go
type XxxClient struct {
    apiKey     string
    model      string
    baseURL    string
    httpClient *http.Client
}
func NewXxxClient(apiKey, model string) *XxxClient { ... }
func (c *XxxClient) DoSomething(ctx context.Context, ...) (*Response, error) { ... }
```

- Defaults: model and baseURL set if empty
- Auth: `req.Header.Set("Authorization", "Bearer "+c.apiKey)`
- Errors: `fmt.Errorf("context: %w", err)` — never log in third_party

## Gotchas

- **`cmd/release/main.go` has no `main` function** — it won't compile; fix before production use
- **No `config.release.yaml` exists** — must create before running release
- **`response.Failed()` always uses error code 4000** — use `response.FailedWithCode()` to surface domain error codes
- **Router auto-registration via `init()`** — adding a file in `routers/` implicitly adds routes
- **WebSocket `CheckOrigin` returns `true`** for all origins — tighten for production
- **API keys in YAML config** — never commit real keys to git
