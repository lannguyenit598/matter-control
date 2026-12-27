// Run from the repository root after pnpm build. All credentials and storage are disposable.
import { execFileSync, spawn } from "node:child_process";
import { randomUUID, randomBytes, generateKeyPairSync } from "node:crypto";
import { once } from "node:events";
import { mkdtempSync, readFileSync, writeFileSync, rmSync } from "node:fs";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { setTimeout as delay } from "node:timers/promises";
import { issuerFixture } from "./issuer.mjs";
import { newIdempotencyKey } from "../../../apps/frontend/src/lib/mc/idempotency.ts";

const frontend = resolve("apps/frontend");
const loop = "127.0.0.1";
const origin = "http://" + loop + ":37881";
const issuer = "http://" + loop + ":37882";
const api = "http://" + loop + ":37883";
const work = mkdtempSync(join(tmpdir(), "mc-review-"));
const users = {
  Owner: randomUUID(),
  Editor: randomUUID(),
  Reviewer: randomUUID(),
  Checker: randomUUID(),
  Colleague: randomUUID(),
  Viewer: randomUUID(),
};
const workspace = randomUUID(),
  matter = randomUUID();
const { server, issue } = issuerFixture(origin, issuer, Object.keys(users));
const children = [];
const run = (cmd, args, options = {}) =>
  execFileSync(cmd, args, { stdio: ["pipe", "pipe", "pipe"], ...options })
    .toString()
    .trim();
const docker = (...args) => run("docker", args);
let container;
function start(command, args, cwd, env) {
  const child = spawn(command, args, {
    cwd,
    env: { PATH: process.env.PATH, HOME: process.env.HOME, ...env },
    stdio: "ignore",
  });
  children.push(child);
  return child;
}
async function ready(child, url) {
  for (let i = 0; i < 100; i++) {
    if (child.exitCode !== null || child.signalCode !== null)
      throw Error("Failed to start " + url);
    try {
      if ((await fetch(url, { redirect: "manual" })).status < 400) return;
    } catch {}
    await delay(150);
  }
  throw Error("Startup timeout " + url);
}
async function seed() {
  const actor = issue("Owner");
  const base = api + "/api/v1/matters/" + matter;
  async function call(path, body, tag, filename) {
    const headers = { authorization: "Bearer " + actor };
    if (tag) headers["If-Match"] = tag;
    if (body) headers["Idempotency-Key"] = newIdempotencyKey();
    if (filename) {
      headers["X-Filename"] = filename;
      headers["Content-Type"] =
        "application/vnd.openxmlformats-officedocument.wordprocessingml.document";
    } else if (body) headers["Content-Type"] = "application/json";
    const r = await fetch(base + path, {
      headers,
      method: body ? "POST" : "GET",
      body: filename ? body : JSON.stringify(body),
      redirect: "error",
    });
    if (!r.ok)
      throw Error(
        "Synthetic setup " +
          path +
          " returned " +
          r.status +
          " " +
          (await r.json()).type,
      );
    return r.json();
  }
  async function document(name) {
    const { id } = await call("/documents", { name });
    const versions = [];
    for (let n = 0; n < 2; n++) {
      const data = readFileSync(join(work, name + n + ".docx"));
      versions.push(
        (
          await call(
            "/documents/" + id + "/versions",
            data,
            null,
            name + n + ".docx",
          )
        ).id,
      );
    }
    return versions;
  }
  const [main, after] = await document("lease");
  const [annex, revisedAnnex] = await document("annex");
  const intake = await call("/intake", {
    title: "Lease request",
    requestText: "When does rent start?",
    requester: "Synthetic tenant",
    receivedAt: new Date(Date.now() - 3600000).toISOString(),
    attachments: [main, annex],
  });
  const record = (await call("/intake")).items[0];
  await call(
    "/intake/" + intake.id + "/assignments",
    {
      assignments: [
        {
          title: "Lease handover",
          owner: users.Editor,
          dueAt: new Date(Date.now() + 86400000).toISOString(),
        },
      ],
    },
    record.etag,
  );
  const list = async () => (await call("/legal-assignments")).items[0];
  const detail = "/legal-assignments/" + (await list()).id;
  async function change(op, body) {
    await call(detail + "/" + op, body, (await list()).etag);
  }
  for (const gate of ["D1", "D2"])
    await change("appoint", {
      gate,
      delegate: users.Editor,
      reason: "Synthetic pilot",
    });
  await change("brief", {
    original: main,
    main,
    annexes: [annex],
    purpose: "Review lease",
    side: "Tenant",
    recipient: "Client",
    tierReason: "Standard",
    questions: "Rent start?",
    referenceDate: "2026-06-01",
    exclusions: "Tax",
    deliverables: "Review on Friday",
    companyPermission: "UNKNOWN",
    nda: "UNKNOWN",
    neutral: true,
    known: [{ text: "Lease", source: "Request", confirmed: true }],
  });
  return {
    matter,
    users,
    main,
    after,
    annex,
    revisedAnnex,
    path: "/matters/" + matter + detail,
    assignment: (await list()).id,
  };
}
async function main() {
  // Never seed data or run a browser against an unrelated local server.
  for (const port of [37881, 37883]) {
    const probe = createServer();
    probe.listen(port, loop);
    await once(probe, "listening");
    await new Promise((resolve) => probe.close(resolve));
  }
  server.listen(37882, loop);
  await once(server, "listening");
  run("python3", ["ops/local/contract-review/lease.py", work]);
  run("go", ["build", "-o", join(work, "mcapi"), "./cmd/mcapi"], {
    cwd: resolve("apps/backend"),
  });
  const password = randomBytes(24).toString("hex");
  container = run(
    "docker",
    [
      "run",
      "--rm",
      "-d",
      "-e",
      "POSTGRES_PASSWORD",
      "-e",
      "POSTGRES_DB=mc_fixture",
      "-p",
      loop + "::5432",
      "postgres:17",
    ],
    { env: { ...process.env, POSTGRES_PASSWORD: password } },
  );
  const port = docker("port", container, "5432/tcp").split(":").at(-1);
  const database =
    "postgres://postgres:" +
    password +
    "@" +
    loop +
    ":" +
    port +
    "/mc_fixture?sslmode=disable";
  for (let i = 0; i < 90; i++) {
    try {
      docker(
        "exec",
        container,
        "pg_isready",
        "-h",
        loop,
        "-U",
        "postgres",
        "-d",
        "mc_fixture",
      );
      break;
    } catch {
      await delay(250);
    }
  }
  const keyFile = join(work, "key.json");
  const { privateKey } = generateKeyPairSync("rsa", { modulusLength: 2048 });
  writeFileSync(
    keyFile,
    JSON.stringify({
      keyId: "test",
      clientId: "local-api",
      key: privateKey.export({ type: "pkcs8", format: "pem" }),
    }),
    { mode: 0o600 },
  );
  const backend = start(join(work, "mcapi"), [], work, {
    MC_DATABASE_URL: database,
    MC_MIGRATE_ON_START: "true",
    MC_HTTP_ADDR: loop + ":37883",
    MC_OBJECT_DIR: join(work, "objects"),
    MC_OIDC_ISSUER: issuer,
    MC_OIDC_INTROSPECTION_URL: issuer + "/introspect",
    MC_OIDC_AUDIENCE: "fixture-api",
    MC_OIDC_API_KEY_FILE: keyFile,
    MC_CONTRACT_REVIEW_MATTERS: matter,
    MC_OIDC_CACHE_TTL: "0s",
    MC_LOCAL_PEOPLE_DIRECTORY: "true",
    MC_SEARCH_CURSOR_KEY: randomBytes(32).toString("base64"),
  });
  await ready(backend, api + "/readyz");
  const sql = [
    readFileSync("ops/adr006/bff-state.sql", "utf8"),
    "INSERT INTO workspaces(id,name) VALUES('" +
      workspace +
      "','Synthetic Workspace');",
    "INSERT INTO matters(id,workspace_id,title) VALUES('" +
      matter +
      "','" +
      workspace +
      "','Synthetic lease');",
  ];
  for (const [name, id] of Object.entries(users)) {
    const role = name === "Owner" ? "OWNER" : "MEMBER";
    sql.push(
      "INSERT INTO users(id,idp_issuer,idp_subject,display_name) VALUES('" +
        id +
        "','" +
        issuer +
        "','" +
        name +
        "','" +
        name +
        "');",
      "INSERT INTO workspace_memberships(workspace_id,user_id,role,status) VALUES('" +
        workspace +
        "','" +
        id +
        "','" +
        role +
        "','ACTIVE');",
    );
    if (name !== "Reviewer")
      sql.push(
        "INSERT INTO matter_memberships(matter_id,user_id,role,status) VALUES('" +
          matter +
          "','" +
          id +
          "','" +
          (role === "OWNER"
            ? "OWNER"
            : name === "Viewer"
              ? "VIEWER"
              : "EDITOR") +
          "','ACTIVE');",
      );
  }
  run(
    "docker",
    [
      "exec",
      "-i",
      container,
      "psql",
      "-v",
      "ON_ERROR_STOP=1",
      "-U",
      "postgres",
      "-d",
      "mc_fixture",
    ],
    { input: sql.join("\n") },
  );
  const fixture = await seed();
  const web = start(
    process.execPath,
    ["node_modules/next/dist/bin/next", "start", "-H", loop, "-p", "37881"],
    frontend,
    {
      NODE_ENV: "production",
      API_MODE: "rest",
      API_BASE_URL: api + "/api/v1",
      API_TOKEN: "",
      AUTH_ALLOW_ANONYMOUS: "false",
      OIDC_ISSUER: issuer,
      OIDC_CLIENT_ID: "fixture-web",
      OIDC_PROJECT_ID: "fixture-api",
      APP_ORIGIN: origin,
      SESSION_COOKIE_SECURE: "false",
      BFF_STATE_BACKEND: "postgres",
      BFF_DATABASE_URL: database,
      BFF_STATE_KEY_ID: "fixture",
      BFF_STATE_KEYS: JSON.stringify({
        fixture: randomBytes(32).toString("base64"),
      }),
    },
  );
  await ready(web, origin + "/login");
  const suite = spawn(
    "pnpm",
    ["exec", "playwright", "test", "--config", "playwright.contract.config.ts"],
    {
      cwd: frontend,
      stdio: "inherit",
      env: { ...process.env, MC_LEASE_FIXTURE: JSON.stringify(fixture) },
    },
  );
  children.push(suite);
  const [code] = await once(suite, "exit");
  process.exitCode = code ?? 1;
}
try {
  await main();
} catch (err) {
  console.error(
    err.status !== undefined
      ? "Fixture command failed with status " + err.status
      : err.message,
  );
  process.exitCode = 1;
} finally {
  for (const child of children.reverse())
    if (child.exitCode === null) child.kill();
  server.closeAllConnections();
  server.close();
  if (container) docker("stop", "-t", "2", container);
  rmSync(work, { recursive: true, force: true });
}
