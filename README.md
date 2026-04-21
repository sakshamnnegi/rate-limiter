# rate-limiter

## Summary
This is a service which explores implementation of a rate limiter.

- **POST `/request`**: accepts `{ "user_id": "...", "payload": ... }` and enforces **max 5 requests per user per minute**
- **GET `/stats`**: returns per-user request stats derived from Redis rate-limit keys

Redis is used as the single source of truth for rate-limit state.


## Assumptions & design decisions

- **Rate limiting algorithm**: *Fixed-window counter* per user (counter key + TTL).
- **Window movement**: The 1-minute window is anchored at the first request in that window.
- **Concurrency**: Uses Redis transactions (`MULTI/EXEC` via `TxPipelined`) with `INCR`, `EXPIRE NX`, and `TTL` to ensure counts and expiry are handled correctly even with multiple requests at the same time.
- **Data model**: Only one key-space is maintained:
  - `rate-limit:<user_id>` → integer counter with 60s TTL
  - `/stats` is derived by scanning `rate-limit:*` keys (no separate “stats” or “requests” storage).

## How to run (docker)

```bash
docker compose up --build
```

APIs will listen on `:8080` and Redis on `:6379`.


## Improvements over time

- **Sliding window / token bucket**: Fixed windows can cause burstiness at window boundaries; a sliding-window log/counter or token bucket can smooth traffic.
- **Avoid SCAN-based stats**: `/stats` currently scans `rate-limit:*`. We can store stats in a dedicated database or structure.
- **Per-route policies**: Current system support one global policy (5/min). We can support different limits per endpoint or per plan.
- **Better request body handling**: Middleware currently reads the body to extract `user_id`. A cleaner approach is to extract the key from auth/session, header, or a small pre-validated field.
- **Observability**: We can add structured logs/metrics (blocked counts, Redis latency, error rates), and tracing for better observability.