# Run LinkedInese locally

Install Go 1.26.1 or a newer patch of Go 1.26. You’ll also need a Groq API key and a Redis instance. You can use Upstash or start Redis locally with Docker. [Go downloads](https://go.dev/dl/) · [Groq API keys](https://console.groq.com/keys)

## 1. Set up Redis and the backend

If you’re using Docker for local Redis, run this from any directory. Leave the container running while you work.

```sh
docker run --rm -d --name linkedinese-redis -p 127.0.0.1:6379:6379 redis:7-alpine
```

From the repository root in PowerShell, create the config file if it’s missing.

```powershell
cd backend
if (!(Test-Path .env)) { Copy-Item .env.example .env }
```

On macOS or Linux, run `cd backend` and `test -f .env || cp .env.example .env`.

Open `backend/.env` and set `GROQ_API_KEY` to your Groq key. Keep `UPSTASH_REDIS_URL=redis://127.0.0.1:6379` for local Redis. For Upstash, use the TCP connection URL from its console, including `rediss://` for TLS. Keep your real keys in `.env` or inject them as environment variables. Process environment variables take precedence over `.env`.

```sh
go run .
```

## 2. Try the API

Open a second PowerShell terminal.

```powershell
$api = 'http://localhost:8080'
Invoke-RestMethod "$api/health"
Invoke-RestMethod "$api/ready"
$body = @{ text = 'We finished the project early.'; mode = 'translate' } | ConvertTo-Json
Invoke-RestMethod "$api/translate" -Method Post -ContentType 'application/json' -Body $body
```

Or use curl from a Bash shell.

```sh
curl -fsS http://localhost:8080/health
curl -fsS http://localhost:8080/ready
curl -fsS http://localhost:8080/translate \
  -H 'Content-Type: application/json' \
  -d '{"text":"We finished the project early.","mode":"translate"}'
```

`/health` checks that the process answers HTTP. `/ready` returns `503` when Redis is unreachable. A successful `POST /translate` returns a JSON object with a `result` string and confirms the Groq connection. Use `translate`, `decode`, or `roast` for `mode`.

If `/health` works and `/ready` returns `503`, check that Redis is running and that `UPSTASH_REDIS_URL` points to its current TCP endpoint. For a provider-related `502` after readiness succeeds, check the app logs, then verify the Groq key and model in the console.

## 3. Run the checks

From `backend/`, run `go vet ./...`, `go test ./...`, and `go build ./...`. Unit tests use a local HTTP stub in place of Groq and require no API keys. To exercise the Redis script against your local test instance too, run the following in PowerShell.

```powershell
$env:TEST_REDIS_URL = 'redis://127.0.0.1:6379'
go test -count=1 ./...
Remove-Item Env:TEST_REDIS_URL
```

In Bash, use `TEST_REDIS_URL=redis://127.0.0.1:6379 go test -count=1 ./...`.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `GROQ_API_KEY` | Required | Server-side key for Groq |
| `UPSTASH_REDIS_URL` | Required | Redis connection URL, including for local Redis |
| `GROQ_MODEL` | `openai/gpt-oss-20b` | Chat model |
| `PORT` | `8080` | HTTP port |
| `RATE_LIMIT_REQUESTS` | `10` | Admitted translations per client IP per window |
| `GLOBAL_RATE_LIMIT_REQUESTS` | `60` | Admitted translations across all instances sharing the Redis database |
| `RATE_LIMIT_WINDOW_SECONDS` | `60` | Length of each quota window |
| `ALLOWED_ORIGIN` | Unset | One browser origin for cross-origin requests, such as `http://localhost:5173`, with no trailing slash |
| `TRUSTED_PROXY_CIDRS` | Unset | Comma-separated CIDRs of proxies that set or append `X-Forwarded-For` |

Use separate Redis databases for staging and production so their quotas stay independent. For public deployment, terminate TLS at your platform’s ingress. If you set `TRUSTED_PROXY_CIDRS`, limit them to the actual proxy network, keep the backend behind that ingress, and verify that it supplies the client address. Configure `/health` as the liveness probe and `/ready` as the readiness probe. Set the platform’s termination grace period above 30 seconds so the app has time to drain.

## Run the container

From the repository root, build with `docker build -t linkedinese ./backend`. With the default `PORT` and a Redis address reachable from the container, run `docker run --rm --env-file backend/.env -p 127.0.0.1:8080:8080 linkedinese`. If Redis runs on your host with Docker Desktop, use `host.docker.internal` as the Redis host and ensure the Redis listener is reachable from Docker. A `127.0.0.1` Redis URL inside the backend container refers to that container itself. For two local containers, put them on the same Docker network and use the Redis container name in the URL.
