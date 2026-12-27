# MatterControl REST API integration

## 1. Request path

Server Components read through a feature repository. Server Actions and Route Handlers validate commands before calling the repository. Repositories import `server-only` and use [mcRequest and mcDownload](../src/lib/mc/client.ts). Only the Next.js server contacts the Go API with the caller's token.

## 2. Local modes

Use `API_MODE=demo` for UI development. The product client reports `unavailable` outside REST mode. To exercise the API, set `API_MODE=rest`, set `API_BASE_URL` to the server-side API root including `/api/v1`, and configure the OIDC session described in section 8. Keep local values out of Git. See [.env.example](../.env.example) and the [local contract](../../../docs/implementation/p0-zcode-execution/local-contract.md).

## 3. Example contract

The [form repository](../src/features/form-data/repository.ts) and its [schemas](../src/features/form-data/schemas.ts) implement these operations under `/matters/{id}`. Validate every dynamic ID with `pathId` before interpolating it.

| Method and path    | Input                                                  | Result                                                                  |
| ------------------ | ------------------------------------------------------ | ----------------------------------------------------------------------- |
| GET /form-data     | Query `formCode`                                       | Record with a strong ETag                                               |
| POST /form-data    | JSON `{formCode, fields}`, idempotency key             | Creation receipt                                                        |
| PATCH /form-data   | Query `formCode`, JSON `{fields}`, original `If-Match` | Updated record. Send the complete field map to retain existing entries. |
| POST /form-renders | JSON `{templateId}`, idempotency key                   | Document and version IDs, filename and replay/supersession flags        |

## 4. Adapting a wire format

Validate responses with the feature's Zod schema. Map wire names into UI types at this boundary. For example, a wire field named `created_at` can be projected as `createdAt` with `.transform(({ created_at }) => ({ createdAt: created_at }))`. Keep the response metadata when it controls subsequent writes.

## 5. Error handling

Use [McError](../src/lib/mc/errors.ts) and the feature's action mapping. Keep raw provider messages and stack traces server-side. A stale write requires a new read and a user decision. Hidden resources can return 404. A missing result does not grant permission to create a record.

## 6. Timeouts and retries

The client applies `API_TIMEOUT_MS` unless the operation specifies a timeout. A dropped command response can mean `outcome-unknown`. Retry a receipted operation only with the original key and unchanged input. For a write guarded only by an ETag, read back the current state before deciding whether to submit another change.

## 7. Client-side fetching

Start with a Server Component. If a browser needs fresh results while typing or polling, use a same-origin Route Handler with session checks and the same repository. Keep credentials, private responses and legal matter data out of client logs and persistent browser storage.

## 8. Authentication

[resolveSession](../src/lib/auth-provider.ts) reads the opaque cookie handle and checks the live server-side session. Missing configuration, a missing cookie or an expired session gives no authenticated access. The product client requires a session and a caller access token. The Go API evaluates workspace membership, matter visibility and operation permissions on every request.

Use [OIDC configuration](../src/lib/oidc/config.ts) for the server-side settings. Never expose tokens in a public environment variable, page props or client error. Use synthetic fixtures to test absent sessions, denied access, stale revisions and lost command responses.

## Contract review pilot

The Matter work page combines intake, mail, uploaded versions and legal assignments. Use the [backend contract](../../backend/docs/api.md#contract-review-pilot--pl01pl21). The list carries an individual tag for each assignment. Use the intake tag when splitting and the assignment tag for later changes. A stale D2 preview must be rebuilt. Disabled Matters retain authorized read access.

The route `/review-packages/[packageId]` sits outside the authenticated Matter layout. It resolves a session through server actions, loads only the restricted package and streams separately authorized file requests. The page rechecks access on focus and periodically. A denied read clears the draft. The package link alone grants no access. Staff share the link manually. The application sends no email.

Use separate synthetic identities for OWNER, appointed approvers, editor, independent reviewer and checker. The demo browser test covers denied access. Run the signed-in journey separately before approving a pilot.
