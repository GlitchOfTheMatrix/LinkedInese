# LinkedInese

A Go API that turns plain English into LinkedIn jargon, decodes corporate speak, or roasts a post. It uses Groq for generation and Redis for rate limiting.

| Guide | What it covers |
| --- | --- |
| [Run locally](RUN_LOCAL.md) | Set up Go, Redis, and Groq, then try the API and run the tests |
| [What changed](CHANGES.md) | Find your way around the code and review API and deployment behavior |
| [Frontend design](FRONTEND.md) | Plan the interface and connect it to the API |

## API

| Method and path | Purpose |
| --- | --- |
| `POST /translate` | Accepts JSON with `text` and `mode`. Returns a `result` string on success and an `error` string on application errors. |
| `GET /health` | Checks that the process is serving HTTP |
| `GET /ready` | Checks whether Redis is reachable |

```json
{"text":"We finished the project early.","mode":"translate"}
```

Use `translate`, `decode`, or `roast` for `mode`.
