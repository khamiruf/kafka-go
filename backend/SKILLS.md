# Backend Skills (Go)

## Stack
- **Language:** Go 1.25
- **Router:** net/http (stdlib ServeMux)
- **Logging:** log/slog (structured JSON)

## Conventions
- Entrypoint is `cmd/server/main.go`
- Business logic goes in `internal/` to prevent external imports
- Handlers in `internal/handler/` — exported functions, one file per domain as it grows
- Middleware in `internal/middleware/` — chainable `func(http.Handler) http.Handler` pattern
- Use `writeJSON` helper for all JSON responses
- No frameworks — prefer stdlib unless there's a strong reason

## API Design
- RESTful routes registered on `http.NewServeMux`
- Route pattern: `METHOD /path` (Go 1.22+ syntax)
- All responses are JSON with `Content-Type: application/json`
- Health check at `GET /health`

## Error Handling
- Return structured JSON errors: `{"error": "message"}`
- Use appropriate HTTP status codes
- Log errors via slog, don't expose internals to clients

## Testing
- Table-driven tests using `testing` package
- Use `httptest.NewRecorder` for handler tests
- Test files live alongside source: `handler_test.go`
