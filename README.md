# whetstone

Tests for agent skills and agents. whetstone runs a real agent against a skill, checks what the
agent did, and records every result so you can see whether an edit made the skill sharper or
duller.

**Status:** slice 2 of the build. `whetstone run` runs the cases of a skills repo against a real agent
(the Claude Code CLI), checks the work, and uploads the run, tokens and cost included. Repeated runs, the
compare view, the size check and login are still to come. The design comes from the Python framework in the
[agents](https://github.com/chetansinghsajwan/agents) repo, which whetstone replaces.

## How it fits together

Two binaries:

| Binary             | What it does                                                                                                                                              |
| ------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `whetstone`        | The CLI. `run` runs the tests, saves the run to a local outbox, and uploads it. `push` uploads the saved runs, for when the server was down during `run`. |
| `whetstone-server` | The HTTP server: stores runs in Postgres, serves the API and the page.                                                                                    |

Only the server talks to Postgres. The server never runs tests, since a test run costs money and
runs commands from case files, so its binary holds no runner code. Uploading a run twice stores it once, because the CLI chooses the run's
id. The API is defined in `api/openapi.yaml`, and the Go and TypeScript code is generated from it. The server is
in `backend/`, the CLI in `cli/`, the Svelte page in `frontend/`, and every tool's config in `.config/`.

## What it will test

- Whether the agent loads a skill for the prompts it should serve, and leaves it alone for
  near-misses.
- Whether the answer and the files the agent leaves meet the assertions.
- Whether the agent followed the procedure (which tools it called, in what order).
- Size limits on the skill itself.
- Cost and time per run, tokens, USD and INR.
- Each run several times, since the agent's answers vary.

Every run is stored in Postgres with the git commit and a hash of the skill, so results can be
compared across edits and models.

## Development

Needs Nix with flakes.

```sh
nix develop
task setup
task start-database                  # the local Postgres, in .tmp/postgres
task serve                           # builds the page and both binaries, then runs whetstone-server on 127.0.0.1:8080
export WHETSTONE_TOKEN=dev-token-local-only                        # the fixed token `task serve` and `task start-server` use
bin/whetstone run --repo ~/agents --skill writing-commit-messages   # in another terminal: a real run (it costs tokens), uploaded to the server
bin/whetstone run --repo ~/agents --dry-run                         # builds the workspaces and checks the cases, at no cost
task test                            # no model calls
task check                           # format and lint
```

Run the tools through `task`. Their config files are in `.config/`, and the tasks pass each tool its
path, so a tool run by hand from the shell will not find its config.

For work on the page, run `task start-server` and `task start-frontend` side by side. The server
listens on `WHETSTONE_ADDR` (default `127.0.0.1:8080`) and needs `WHETSTONE_DATABASE_URL` and
`WHETSTONE_TOKEN` (at least 16 characters). The CLI uploads to `WHETSTONE_SERVER` (default
`http://127.0.0.1:8080`) and sends its own `WHETSTONE_TOKEN`. Every `/api/v1` route needs that token
as a bearer token, and the page asks for it once. One token gives full read and write access, so
give a deployed server its own secret, never the dev token.
