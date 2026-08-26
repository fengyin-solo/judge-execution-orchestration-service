# Online Judge Execution Service

This Go HTTP service manages programming problems, private test cases, source submissions, isolated judge-result lifecycles, contests, announcements, and technical discussions. It uses only the Go standard library and an in-memory store.

## Run

```bash
go run ./cmd/server
```

The service listens on `:8080` by default. API requests require the `X-Auth-Token` header. Set `ADDR`, `PORT`, `AUTH_TOKEN`, `MAX_PAGE_SIZE`, `RATE_LIMIT`, or `LOG_LEVEL` to override defaults.

## Main APIs

- `/api/problems`: create and maintain programming problems.
- `/api/test-cases`: maintain judge inputs and expected outputs.
- `/api/submissions`: submit source code and drive its judge lifecycle.
- `/api/judge-results`: store per-case execution outcomes.
- `/api/contests`: manage timed programming events and participants.
- `/api/announcements`: publish service notices.
- `/api/discussions`: discuss programming problems.
- `/api/seed/demo`: create local demonstration data.

## Verify

```bash
go build ./...
go test ./...
```
