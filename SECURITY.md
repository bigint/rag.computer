# Security policy

## Reporting a vulnerability

Report vulnerabilities privately through
[GitHub's reporting form](https://github.com/bigint/rag.computer/security/advisories/new) or by email to
**yoginth@hey.com**. Do not put details in a public issue.

Include the version (`bigrag -version`), a description, the steps to reproduce and the impact you see. We acknowledge
reports within 48 hours, assess them within 5 business days, aim to release a fix within 30 days, and credit reporters
in the advisory unless they prefer otherwise.

## Supported versions

Fixes land on `main` and in the next release. Only the latest release is supported.

## Scope

In scope: the Go server (`server/`), the admin UI (`web/`), the `yoginth/bigrag` image, and the TypeScript and Python
SDKs. Out of scope: vulnerabilities in third-party images or dependencies (report them upstream), deployments that
ignore the guidance below, and resource exhaustion from expected use such as very large uploads.

## How bigRAG keeps secrets

- **Keys.** `BIGRAG_SECRETS_KEY` (32 random bytes, base64) seals every secret bigRAG stores with AES-256-GCM: provider
  API keys, preset and collection keys, webhook signing secrets, connector credentials and embedding-cache rows. Each
  ciphertext is bound to its row, so a sealed value copied to another row doesn't open. At startup the server checks
  the key against a sealed marker and refuses to run with the wrong one. Losing the key loses those secrets; store it
  like a database password, apart from database backups.
- **Setup code.** `BIGRAG_SECRET_KEY` (at least 32 bytes) derives, through HKDF, the code that the first-run page asks
  for, so nobody who merely reaches a fresh instance can claim it. The server prints the code at startup when it runs in a
  terminal, and `bigrag setup-code` prints it anywhere. Setup closes once the first admin exists.
- **Passwords** are hashed with argon2id. **Sessions** are random tokens kept as digests, sent in the `bigrag_session`
  cookie (`HttpOnly`, `SameSite=Lax` unless an admin changes it, `Secure` when `BIGRAG_URL` is https). **API keys** (`bigrag_sk_…`) are 256-bit
  random values stored as SHA-256 digests and shown once.
- **Requests.** The server refuses any `Host` other than `BIGRAG_URL`'s, against DNS rebinding. Mutating requests
  that carry a session cookie must send an `Origin` equal to `BIGRAG_URL` or a configured `cors_origins` entry. The
  admin UI is served with a strict Content-Security-Policy.
- **Outbound requests.** URLs that people supply (webhook targets, OpenAI-compatible base URLs, S3 endpoints) are
  checked before every request and on every redirect: http or https only, no credentials in the URL, and no private,
  loopback, link-local or reserved addresses unless an admin allows them (`allow_private_embedding_base_urls`,
  `allow_private_chat_base_urls`, `allow_local_webhooks`, or the base URL allowlists).
- **Errors.** Responses never carry an internal error's text; unexpected errors answer "Something went wrong." with a
  request id that matches the server log. Errors stored on documents, connectors and deliveries are sanitized of
  secrets and URLs.
- **Audit.** Changes are recorded in the audit log in the same transaction as the change; every API request is in the
  access log, kept for `access_log_retention_days`.

## Deploying safely

- Serve bigRAG over https and set `BIGRAG_URL` to its https address.
- Keep Postgres and docling-serve on a private network; neither should be reachable from the internet.
- Generate `BIGRAG_SECRET_KEY` with `openssl rand -hex 64` and `BIGRAG_SECRETS_KEY` with `openssl rand -base64 32`,
  and keep them out of the repository and the image.
- Give API keys the narrowest scopes they need, and pin keys to a collection where you can.
- Keep bigRAG on the latest release.
