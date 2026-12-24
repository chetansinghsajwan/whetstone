# AGENTS.md

Guidance for AI coding agents working in this repository.

## What this is

whetstone tests agent skills and agents. It runs a real agent against each skill, checks what the
agent did, and keeps every result in Postgres so skills can be compared over time. It is written in
Go with a Svelte page. It starts as a port of the Python `evals/` framework in the author's `agents`
repo, which holds the skills it tests.

Two binaries, two Go modules, no shared Go code. `whetstone` (the CLI, in `cli/`) runs the tests
(`run`) and uploads saved results (`push`). `whetstone-server` (in `backend/`) is the HTTP server that
stores them in Postgres and serves the page. Only the server talks to Postgres. The server never runs
tests, and its binary holds no runner code. The two meet only at the HTTP API, which
`api/openapi.yaml` defines: each module generates its own Go code from it.

## Layout

- `backend/` — the server, a Go module (`github.com/chetansinghsajwan/whetstone/backend`):
  - `cmd/whetstone-server/` — the server command.
  - `internal/api/` — the server side of the API: generated code (`api.gen.go`) and the handlers
    (`server.go`).
  - `internal/store/` — Postgres, the only package that talks to the database; runs the migrations.
  - `internal/server/` — builds the handler: the API at `/api/v1` and the page at `/`.
  - `internal/web/` — embeds the built page (`dist/`).
  - `internal/apitest/` — sample API values for the tests.
  - `migrations/` — goose migrations of the database.
- `cli/` — the CLI, a Go module (`github.com/chetansinghsajwan/whetstone/cli`):
  - `cmd/whetstone/` — the command (cobra) and its subcommands, `run`, `push` and `version`.
  - `internal/api/` — the client of the API, generated.
  - `internal/testcase/` — reads the TOML case files (`skills/<name>/tests/cases/*.toml`).
  - `internal/workspace/`, `internal/skill/` — build the folder an agent works in; install and hash a skill.
  - `internal/agent/` — runs the Claude Code CLI headless and reads its stream-json events.
  - `internal/check/`, `internal/judge/` — the assertions, and the model that grades a rubric.
  - `internal/runner/` — runs the cases and produces the run. `internal/report/` prints it.
  - `internal/git/`, `internal/rate/` — the commit of the tested repo, and the USD to INR rate.
  - `internal/outbox/`, `internal/push/` — runs saved to disk, and their upload.
- `frontend/` — the Svelte page (Vite, Bun). It builds into `backend/internal/web/dist`.
- `api/openapi.yaml` — the API definition, the source of truth for the Go and TypeScript types.
- `.config/` — the config file of every tool (golangci-lint, biome, dprint, rumdl, typos, statix,
  alejandra, osv-scanner, oapi-codegen, hk). Only `.editorconfig` and `.gitignore` stay in the root,
  because the tools that read them look for them there.
- `docs/style-guide.md` — the style and tooling rules, the source of truth for style.
- `flake.nix`, `Taskfile.yml` — the dev shell and the tasks. `.github/workflows/ci.yml` — CI.

## Commands

Run inside `nix develop`.

- `task setup` — install the Go modules, the frontend packages and the git hooks.
- `task start-database` / `task stop-database` — the local Postgres, in `.tmp/postgres`.
- `task start-server` — `whetstone-server` from source, against the local Postgres.
- `task start-frontend` — the page with live reload, sending API calls to the server.
- `task serve` — build the page and both binaries, then run `bin/whetstone-server` as in production.
- `task generate` — regenerate the server's and the CLI's Go code and the page's TypeScript types
  after changing `api/openapi.yaml`.
- `task build`, `task fmt`, `task check`, `task test`, `task scan`.

## Conventions

- Follow `docs/style-guide.md` and the `writing-code` skill.
- Change the API in `api/openapi.yaml` first, then run `task generate` and commit the generated
  files. CI fails when they are out of date. Never edit a generated file.
- Change the database only with a new numbered migration in `backend/migrations/`.
- Run the tools through `task`. Each tool's config is in `.config/`, and the tasks and
  `.config/hk.pkl` pass its path with a flag, so a tool run by hand from the shell will not find
  its config. When adding a tool, put its config in `.config/` and pass the path in `hk.pkl` or the
  Taskfile.
- A change to the code gets a `_test.go` beside it. The store test uses the local Postgres and
  skips when it is not running.
- Keep the modules apart: `backend/` never imports `cli/` and the reverse. Code both need goes in
  `api/openapi.yaml`, not in a shared package.
- Keep local agent notes out of the repo (see the global instructions); `.tmp/` is for temp files.
