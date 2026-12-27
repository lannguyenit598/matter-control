// Local test issuer for a disposable database only. No external identities or endpoints.
import { createHash, generateKeyPairSync, randomUUID, sign } from "node:crypto";
import { createServer } from "node:http";

export function issuerFixture(origin, issuer, accounts) {
  const { publicKey, privateKey } = generateKeyPairSync("rsa", {
    modulusLength: 2048,
  });
  const jwk = {
    ...publicKey.export({ format: "jwk" }),
    kid: "fixture",
    alg: "RS256",
    use: "sig",
  };
  const grants = new Map();
  const codes = new Map();
  const tokens = new Map();
  const encode = (value) =>
    Buffer.from(JSON.stringify(value)).toString("base64url");
  function issue(subject) {
    if (!accounts.includes(subject)) throw Error("Unknown fixture");
    const token = randomUUID();
    tokens.set(token, subject);
    return token;
  }
  const server = createServer(async (req, res) => {
    const url = new URL(req.url, issuer);
    const q = url.searchParams;
    const callback = origin + "/api/auth/callback";
    res.setHeader("Cache-Control", "no-store");
    const json = (v) => {
      res.setHeader("Content-Type", "application/json");
      res.end(JSON.stringify(v));
    };
    const deny = () => {
      res.statusCode = 400;
      json({ error: "invalid_request" });
    };
    if (url.pathname === "/.well-known/openid-configuration")
      return json({
        issuer,
        authorization_endpoint: issuer + "/authorize",
        token_endpoint: issuer + "/token",
        jwks_uri: issuer + "/keys",
      });
    if (url.pathname === "/keys") return json({ keys: [jwk] });
    if (url.pathname === "/authorize") {
      if (
        q.get("redirect_uri") !== callback ||
        q.get("client_id") !== "fixture-web" ||
        q.get("code_challenge_method") !== "S256" ||
        !q.get("code_challenge") ||
        !q.get("state") ||
        !q.get("nonce")
      )
        return deny();
      const id = randomUUID();
      grants.set(id, { q, expiry: Date.now() + 60000 });
      res.setHeader("Content-Type", "text/html");
      return res.end(
        '<form method="post" action="/choose/' +
          id +
          '">' +
          accounts
            .map(
              (a) =>
                '<button name="subject" value="' + a + '">' + a + "</button>",
            )
            .join("") +
          "</form>",
      );
    }
    if (req.method !== "POST") return deny();
    let raw = "";
    for await (const chunk of req) {
      raw += chunk;
      if (raw.length > 16384) return deny();
    }
    const form = new URLSearchParams(raw);
    if (url.pathname.startsWith("/choose/")) {
      const id = url.pathname.slice(8),
        grant = grants.get(id),
        subject = form.get("subject");
      grants.delete(id);
      if (!grant || grant.expiry < Date.now() || !accounts.includes(subject))
        return deny();
      const code = randomUUID();
      codes.set(code, { ...grant, subject });
      const target = new URL(callback);
      target.searchParams.set("state", grant.q.get("state"));
      target.searchParams.set("code", code);
      res.writeHead(303, { location: target.href });
      return res.end();
    }
    if (url.pathname === "/token") {
      const code = form.get("code"),
        grant = codes.get(code);
      codes.delete(code);
      if (
        !grant ||
        grant.expiry < Date.now() ||
        form.get("client_id") !== "fixture-web" ||
        form.get("redirect_uri") !== callback ||
        form.get("grant_type") !== "authorization_code" ||
        createHash("sha256")
          .update(form.get("code_verifier") ?? "")
          .digest("base64url") !== grant.q.get("code_challenge")
      )
        return deny();
      const now = Math.floor(Date.now() / 1000);
      const data =
        encode({ alg: "RS256", kid: jwk.kid, typ: "JWT" }) +
        "." +
        encode({
          iss: issuer,
          sub: grant.subject,
          name: grant.subject,
          aud: "fixture-web",
          nonce: grant.q.get("nonce"),
          iat: now,
          exp: now + 600,
        });
      return json({
        token_type: "Bearer",
        access_token: issue(grant.subject),
        expires_in: 600,
        id_token:
          data +
          "." +
          sign("RSA-SHA256", Buffer.from(data), privateKey).toString(
            "base64url",
          ),
      });
    }
    if (url.pathname === "/introspect") {
      const sub = tokens.get(form.get("token"));
      return json(
        sub
          ? {
              active: true,
              iss: issuer,
              sub,
              aud: ["fixture-api"],
              exp: Math.floor(Date.now() / 1000) + 600,
            }
          : { active: false },
      );
    }
    deny();
  });
  return { server, issue };
}
