# go-chi-counter

Tiny Go HTTP service — chi router, in-memory counter, no DB. Phase 2
fixture for the [Deviax](https://github.com/deviax-ai/aura_deploy)
e2e matrix — exercises the simplest Go deploy path (multi-stage
golang build → distroless runner).

## Run locally

```sh
go run .   # http://localhost:8080
```

## Routes

- `GET /` → `{service, secret_len}`
- `GET /healthz` → `ok`
- `POST /inc` → `{count}`

## Seeded vibe-problems

| File | Line | What's wrong |
|---|---|---|
| `main.go` | 32 | Hardcoded `sessionSecret` fallback (dev-only string) |

## License

MIT.
