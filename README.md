# Smart Light

Smart Light is an AI-powered media service API server that provides **OCR (Optical Character Recognition)** and **ASR (Automatic Speech Recognition)** capabilities, acting as a unified gateway over multiple third-party AI APIs from Alibaba Cloud DashScope and Zhipu BigModel.

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/v1/ocr/recognize` | Extract text from an image URL |
| `POST` | `/api/v1/asr/transcribe` | Batch speech-to-text from an audio file URL |
| `GET` | `/api/v1/asr/realtime` | Real-time streaming speech recognition (WebSocket) |
| `GET` | `/swagger/*any` | Swagger UI |

## Quick Start

### Prerequisites

- Go 1.24+
- Configure API keys in `configs/config.dev.yaml`

### Run Dev Server

```bash
go run ./cmd/dev/
```

The server listens on the host/port specified in `configs/config.dev.yaml` (default `0.0.0.0:8000`).

Swagger UI is available at `http://localhost:8000/swagger/index.html`.

### Build

```bash
go build ./cmd/dev/
```

### Generate Swagger Docs

```bash
swag init -g cmd/dev/main.go -o docs/
```

## Configuration

Configuration is managed via Viper (`configs/config.{env}.yaml`). Key sections:

| Section | Description |
|---------|-------------|
| `Gin` | Server host, port, access log |
| `Log` | Logger rotation settings (lumberjack) |
| `GlmOcr` | GLM OCR API key + model |
| `GlmVision` | GLM Vision API key + model |
| `FunAsr` | FunASR batch API key + model |
| `FunAsrRealtime` | FunASR realtime API key + model |

## Project Structure

```
smart-light/
├── cmd/                  # Entry points (dev, release)
├── configs/              # YAML configuration files
├── docs/                 # Swagger documentation (auto-generated)
├── internal/
│   ├── config/           # Config structs + Viper setup
│   ├── ecode/            # Error code definitions
│   ├── global/           # Global singletons (logger)
│   ├── handlers/         # HTTP/WebSocket handlers
│   ├── initialize/       # App bootstrap (config + logger)
│   ├── middlewares/      # CORS, panic recovery
│   ├── pkg/              # Shared utilities (response, gmodel)
│   ├── routers/          # Route auto-registration
│   ├── services/         # Business logic layer
│   └── types/            # Request/Response DTOs
├── third_party/          # External API clients
│   ├── asr/funasr/       # FunASR batch client
│   ├── asr_realtime/     # FunASR realtime WebSocket client
│   ├── llm/glm_5v_turbo/ # GLM Vision client
│   └── ocr/glm_ocr/      # GLM OCR client
└── test/                 # Test utilities
```

## Architecture

```
Handler → Service → Third-Party Client
   ↓         ↓
  Validate  Log errors, return ecode
  Call      Call external APIs
  Respond   Return abstract errors
```

- **Handler layer**: Validates input, calls services, returns unified JSON responses
- **Service layer**: Business logic, detailed error logging via Zap, returns abstract error codes
- **Third-party layer**: Wraps external HTTP/WebSocket APIs, no logging

## Tech Stack

- **Gin** — HTTP web framework
- **Viper** — Configuration management
- **Zap** — Structured logging
- **gorilla/websocket** — WebSocket server & client
- **swaggo** — Swagger documentation
- **GORM** — ORM (provisioned, not actively used)

## Adding a New Endpoint

1. `internal/types/domain.go` — Request/Response DTOs
2. `internal/ecode/domain.go` — Error codes
3. `third_party/domain/svc/` — External API client
4. `internal/config/config.go` — Config struct
5. `configs/config.dev.yaml` — Config values
6. `internal/services/domain.go` — Business logic
7. `internal/handlers/domain.go` — HTTP/WS handler
8. `internal/routers/domain.go` — Route registration

See `AGENTS.md` for detailed conventions.
