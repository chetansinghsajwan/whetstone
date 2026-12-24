# Style guide

The source of truth for style in this repo. General rules live in the author's global agent
instructions and the `writing-code` skill; this file holds what is specific to this repo.

## Tooling

Run everything through Taskfile tasks inside the dev shell (`nix develop`): `task setup`,
`task build`, `task fmt`, `task check`, `task test` and `task scan`. Hooks and CI call these
tasks, never the raw tools.

hk (`.config/hk.pkl`) runs the formatters, the linters and the git hooks: `task fmt` is
`hk fix --all`, `task check` is `hk check --all`, and the pre-commit and commit-msg hooks run the
same steps on the staged files. The pre-push hook runs `task test` and `task scan`, and only when
pushing main.

| Language       | Format                      | Lint               |
| -------------- | --------------------------- | ------------------ |
| Go             | golangci-lint fmt (gofumpt) | golangci-lint      |
| GitHub Actions | yamlfmt                     | actionlint, zizmor |
| Markdown       | rumdl fmt + dprint          | rumdl              |
| Nix            | alejandra                   | statix, deadnix    |
| TOML           | taplo                       | taplo              |
| YAML           | yamlfmt                     | none exists        |

Spelling is checked with typos. Go tests run with `go test`. Scans: osv-scanner for dependencies,
gitleaks for secrets, semgrep for SAST. Trivy is not used: the repo has no containers or IaC.

## Config files

Every tool's config file is in `.config/` (`golangci.yml`, `biome.json`, `dprint.json`,
`rumdl.toml`, `typos.toml`, `statix.toml`, `alejandra.toml`, `osv-scanner.toml`,
`oapi-codegen-server.yaml`, `oapi-codegen-client.yaml` and `hk.pkl`), so the root holds code and docs only. The tasks and
`.config/hk.pkl` pass each tool its path (`--config`, `--config-path`, `--experimental-config`), so
run the tools through `task`: a tool run by hand from the shell does not look in `.config/`. Two
files stay in the root, because tools find them by walking up from the file they read:
`.editorconfig` and `.gitignore`. A tool that finds its own config in the project it works on
(`tsconfig.json`, `vite.config.ts` and `svelte.config.js` in `frontend/`, `go.mod` in `backend/` and `cli/`)
keeps it there.

## Go

- **Format:** gofumpt and goimports, run by `golangci-lint fmt`; do not hand-format.
- **Lint:** the standard golangci-lint set plus errorlint, gocritic, revive and unconvert
  (`.golangci.yml`).
- **Tests:** `_test.go` beside the code it tests, as Go expects. They need no model.
- **Errors:** wrap with `%w` and a short lowercase message; check them with `errors.Is` or
  `errors.As`.
- **Layout:** two modules, `backend/` for the server and `cli/` for the CLI, with their commands in
  `cmd/whetstone-server/` and `cmd/whetstone/`. Library code goes in packages under `internal/`, one
  responsibility per package. The modules share no Go code: each generates its own API code from
  `api/openapi.yaml`.

## Frontend

- **Stack:** Svelte 5 and Vite, installed and run with Bun. The page is a static single-page app that
  the Go binary embeds, so there is no Node server.
- **Format:** Biome formats the TypeScript, CSS, JSON and Svelte files. Biome reads only the script
  part of a Svelte file, so `.config/biome.json` turns off its unused-variable rules for `*.svelte`, which
  would flag every variable the template uses.
- **Types:** `svelte-check` type-checks the page, Svelte files included. The npm `typescript` package
  is pinned to 5.x: openapi-typescript needs the TypeScript JavaScript API, and TypeScript 7 (the
  native compiler) does not offer it.
- **API types:** `frontend/src/api/schema.d.ts` is generated from `api/openapi.yaml`. Never edit it.

## API and database

- **Source of truth:** `api/openapi.yaml`. `task generate` writes `backend/internal/api/api.gen.go`,
  `cli/internal/api/api.gen.go` and `frontend/src/api/schema.d.ts`, all committed. `task check-generated` fails when they are stale.
- **Migrations:** numbered goose files in `backend/migrations/`, applied when the server starts. Never edit
  one that has been applied; add the next number. There is no SQL formatter or linter in use.
- **Layering:** only `backend/internal/store` imports the database driver, and the handlers depend on the
  `api.Store` interface, so tests use a fake.

## Nix

- **Indent:** 4 spaces, set by `alejandra.toml`; do not hand-format.
- **Repeated keys:** the `statix` lint `repeated_keys` is off, so dotted paths stay one option per
  line.

## Commits

Conventional Commits, verified by `cog verify` in the commit-msg hook.

## Temp files

Use `.tmp/` in the repo root. It is git-ignored and excluded from the formatters and linters.
