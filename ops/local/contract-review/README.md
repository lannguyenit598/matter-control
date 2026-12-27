# Signed-in contract review exercise

Run from the repository root with Node from `apps/frontend/.nvmrc`, pnpm, Go, Python 3, Docker with PostgreSQL 17 and Playwright Chromium. The test uses loopback ports 37881–37883. Use a clean local development environment with synthetic data. No provider configuration is needed.

```sh
pnpm --dir apps/frontend install --frozen-lockfile
pnpm --dir apps/frontend exec playwright install chromium
pnpm --dir apps/frontend build
node ops/local/contract-review/run.mjs
```

Use the same `PLAYWRIGHT_BROWSERS_PATH` for installation and execution when overriding the browser cache. Run separately from other Playwright jobs using the same output directory. The ordinary demo suite covers the unavailable package page. The signed-in case needs the dedicated runner and a standard build without `EXPOSE_TESTING_API`.

The runner starts a disposable PostgreSQL container, a local issuer, the Go API and the production-mode Next.js server. It creates one workspace and Matter, binds the pilot to that Matter, and uses the API to create synthetic Word versions, split intake, appoint an editor and prepare a neutral brief. The Word files are minimal ZIP/XML inputs for server inspection. No desktop Word instance runs.

The browser uses isolated sessions for the owner, editor, package-only reviewer, checker, ordinary Matter viewer and a colleague with an EDITOR role opening the assignment for the first time. The ordinary viewer must receive a denial without the draft. The local issuer supplies a fixed account chooser and short-lived authorization codes. It stands in for the identity provider. The API uses local file storage. Credentials and storage are temporary. The runner closes its child processes, stops its own container and removes its working directory on normal completion or a caught error. Capture of traces, video and screenshots is off.

The test prints the elapsed milliseconds from starting the colleague's new session to seeing the correction step, editor, affected row and reason. The editor then reloads and checks that history length is unchanged. This measures automated readback on one workstation. Human comprehension requires a separate exercise.

A successful run ends with one passing Chromium case and a read-only dispatch tied to both revised files. The recipient mismatch must fail before the correct manual send is recorded. The fixture sends no email. See the [acceptance record](../../../docs/testing/contract-review-pilot.md) for the remaining review and release gates.
