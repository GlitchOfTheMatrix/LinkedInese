# What changed

The backend still has one translation endpoint and the same three modes. The main change is how it handles bad input, dependency outages, and public traffic.

## How to read the code

| File | What it does |
| --- | --- |
| [`backend/main.go`](backend/main.go) | Loads settings, starts the HTTP server, and drains active requests before closing Redis |
| [`backend/server.go`](backend/server.go) | Registers routes, sets timeouts, and enables the configured browser origin |
| [`backend/config/config.go`](backend/config/config.go) | Reads and validates environment variables |
| [`backend/handlers/handlers.go`](backend/handlers/handlers.go) | Validates, checks quota, calls the Groq client, and maps failures to HTTP responses |
| [`backend/handlers/json.go`](backend/handlers/json.go) | Parses and validates the request and writes JSON responses |
| [`backend/handlers/client_ip.go`](backend/handlers/client_ip.go) | Resolves the client IP from the connection or a trusted proxy chain |
| [`backend/rateLimiter/rateLimiter.go`](backend/rateLimiter/rateLimiter.go) | Enforces the per-IP and shared quotas in one Redis operation |
| [`backend/service/service.go`](backend/service/service.go) | Calls Groq with a deadline and bounded response size |
| [`backend/service/prompts.go`](backend/service/prompts.go) | Defines the wording for each translation mode |

## API behavior

- `POST /translate` still accepts `{"text":"…","mode":"translate"}` and returns `{"result":"…"}`. Send `Content-Type: application/json`. The request body is capped at 64 KiB and text at 4,000 Unicode code points. Malformed JSON, trailing values, unknown fields, blank text, and invalid modes produce `400`. Oversized bodies produce `413` and unsupported content types produce `415`.
- Redis now checks and increments both quotas atomically. Each counter starts a fixed window on its first admitted request after expiry. This replaces the sliding timestamp list and counts concurrent requests individually. Two bursts can land close together at a window boundary. Denied requests return `429` with `Retry-After` in seconds. Redis errors return `503` and prevent a call to Groq.
- Groq generation is capped at 768 tokens and the HTTP call at 15 seconds. Upstream throttling and unavailability produce `503`, timeouts produce `504`, and other bad upstream responses produce `502`. The backend logs failure diagnostics without recording submitted text or Groq response bodies.
- Groq now defaults to `openai/gpt-oss-20b` because Groq retired the original Llama model for free and developer-tier accounts. Override the model with `GROQ_MODEL`. [Groq model deprecations](https://console.groq.com/docs/deprecations)
- `GET /health` reports process liveness. `GET /ready` checks Redis and can recover after a Redis outage without a process restart. It performs no Groq request.
- Forwarded IP addresses are read only from configured trusted proxy peers. Cross-origin browsers can use one configured origin. A same-origin frontend can call the API directly with a relative URL.

## Build and deployment

The Docker image runs the compiled Go binary as a non-root user and includes CA certificates for outbound TLS. GitHub Actions runs static checks, race-enabled tests with Redis, and a container smoke test. The Groq tests use a local HTTP stub. The workflow validates the image and leaves deployment to the hosting platform you choose.
