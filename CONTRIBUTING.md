# Contributing to bigRAG

Thank you for helping. This guide covers setup, the checks a change must pass and how to send it.

## Setup

You need Go 1.27.5 or later, Node 24 or later with pnpm (through corepack), Docker, and shellcheck. `uv` is optional;
`bin/ci` uses it to lint the Python SDK.

```bash
git clone https://github.com/bigint/rag.computer.git
cd rag.computer
bin/setup   # Go modules and the packages of web/, website/ and the TypeScript SDK
bin/dev     # Postgres and docling-serve in Docker, Go on :4001, the admin UI on http://localhost:3000
```

The first-run page asks for the setup code the server prints when it starts. To test ingestion end to end without a
paid key, run an OpenAI-compatible embedding server locally, such as Hugging Face text-embeddings-inference, and add
it as an OpenAI-compatible preset.

The docs site runs with `pnpm dev:website` on http://localhost:3100.

## Layout

```
server/            the Go server: package main and one package per domain
  api/             HTTP handlers, one file per area
  model/           the API's JSON types, which generate web/lib/api/types.ts
  migrations/      0001_init.sql, embedded
  vectors/ search/ embed/ convert/ chunk/ ingest/ chat/ connectors/ webhooks/ mcp/ …
web/               the admin UI
website/           the docs site, content in website/content/docs
sdks/typescript/   @bigrag/client
sdks/python/       bigrag
bin/               setup, dev, ci
```

## Making changes

- Branch from `main` with a descriptive name: `feat/…`, `fix/…`, `refactor/…`, `docs/…`.
- Follow [AGENTS.md](AGENTS.md) and [STYLEGUIDE.md](STYLEGUIDE.md). In short: no comments, one thing per file, errors
  people read are full sentences, and the docs change with the code.
- After changing `server/model`, regenerate the web types: `pnpm --dir web generate`.
- After changing the schema, edit `server/migrations/0001_init.sql` in place until the first release.

### Checks

```bash
bin/ci
```

`bin/ci` runs everything CI runs, and CI runs exactly `bin/ci`: shellcheck, gofmt, `go mod tidy -diff`, `go vet`,
`go test`, govulncheck, the web types check, then `pnpm audit` for `web/` and `website/`, dead code for `web/`, lint,
types and build for `web/`, `website/` and the TypeScript SDK, and ruff for the Python SDK. Install the pre-commit
hooks once to format on commit:

```bash
uv tool install pre-commit   # or: brew install pre-commit
pre-commit install
```

Never skip hooks with `--no-verify`.

### Commit messages

Use [Conventional Commits](https://www.conventionalcommits.org/):

```
feat: add hybrid search fusion scoring
fix: keep chunk overlap within the window
docs: document the query filters
```

### Versions

Releases use [CalVer](https://calver.org/) `YYYY.M.D` without zero padding, so a release on May 23, 2026 is
`2026.5.23`. A platform release tags `v2026.5.23`, which publishes the `yoginth/bigrag` image with that version; the
SDKs can release on their own.

## Pull requests

1. Open an issue first for a significant change, to agree on the approach.
2. Make the change with its docs, and run `bin/ci`.
3. Open a pull request against `main` and answer review feedback.

A pull request needs CI green, one maintainer's approval and no conflicts with `main`.

## Reporting bugs

Open an issue with the bigRAG version (`bigrag -version`) and how you run it, the steps to reproduce, what you expected
and what happened, and the server log around it (`BIGRAG_LOG=debug` for more). Report vulnerabilities privately, as
[SECURITY.md](SECURITY.md) describes.

## License

By contributing, you agree that your contributions are licensed under the MIT License.
