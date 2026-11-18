---
name: api-integration
description: 'Connect a feature to the product API: Zod response schemas, a server-only feature repository over mcRequest, receipted commands, error mapping, caller-token forwarding. Use when wiring a feature to the Go API, changing an API contract, or mapping a backend that uses snake_case, envelopes or 0-based paging.'
---

# API integration

## Read first

`docs/api-integration.md` (contract, error codes, adapting a different backend, auth §8), `docs/ai/rules/security.md`, `src/lib/api/http-client.ts`, `src/lib/mc/client.ts` and a shipped feature repository such as `src/features/form-data/repository.ts`.

## Steps

1. **Contract.** Write the endpoint table (method, path, query, body, response, error shape) from the backend's docs or OpenAPI. Done when every repository method maps to one row. Unknown parts: ask; never guess field names silently.
2. **Response schemas** in the feature's `schemas.ts`. If the backend shape differs from the domain type, add a backend schema with `.transform()` to the domain type **inside the REST adapter**, so the UI keeps using the domain type (example in `docs/api-integration.md` §4).
3. **Repository contract** in `types.ts`; the UI and actions depend only on it.
4. **Repository** (`repository.ts`, `import 'server-only'`): every call through `mcRequest(path, { method, query, body, schema })` from `src/lib/mc/client.ts`. Ids in paths only after the id allowlist and with `encodeURIComponent`. Commands are receipted and carry a UUIDv7 `Idempotency-Key`; CAS writes carry the strong etag as `If-Match`.
5. **Demo mode** (`API_MODE=demo`) exists only for local UI work against seeded data; production refuses it.
6. **Errors**: rely on `McError` codes (`not-found`, `validation`, `unavailable`, `outcome-unknown`, `rejected`, `stale`, …) shaped by `toMcFailure()`. To show backend field errors, map `error.fieldErrors` in the action. Never pass 5xx/401/403 text to users.
7. **Auth**: nothing to add per call. `mcRequest()` requires a session and forwards only the caller's own access token. New identity logic goes only in `src/lib/auth-provider.ts`.
8. **Client-side fetching** only for polling/infinite scroll/autocomplete: a Route Handler (BFF) that calls the repository after `requireSession()`; the browser never calls the backend directly.
9. **Tests**: adapter with mocked `fetch` (success, 404, 422, invalid response), schema transforms. Verify with the `testing-and-verification` skill.

## Pitfalls

- `fetch` or `mcRequest` inside components (R-FEAT-4).
- Reading `process.env` directly instead of `serverEnv`; adding `NEXT_PUBLIC_` to anything backend-related.
- Skipping `schema:` on `mcRequest`: invalid backend data then breaks the UI far from its cause.

## Output

Endpoint table, files changed, error mapping decisions, test results; mark which parts were verified against a real or mock backend.
