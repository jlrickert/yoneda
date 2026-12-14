# Contributing to yoneda

This guide gets you from a fresh clone to a change that is ready for review. The rules every change must follow, for people and for AI agents alike, are in [AGENTS.md](AGENTS.md). Read it before your first pull request.

## Set up

You need [mise](https://mise.jdx.dev). It installs the Go, golangci-lint, deadcode and jq this repository uses, and the Node that runs the browser tests, so you don't need them installed globally. You also need [Podman](https://podman.io) with `podman compose`: the database tests and the development stack run in containers.

```sh
git clone https://github.com/jlrickert/yoneda.git
cd yoneda
mise install
mise run check
```

If `mise run check` passes, you are set up.

## Everyday tasks

| Command                    | What it does                                                                                                        |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| `mise run build`           | Builds `./bin/yonedad` and `./bin/yoneda`.                                                                          |
| `mise run test`            | Runs the unit tests with the race detector. Tests that need PostgreSQL skip.                                        |
| `mise run test:pg`         | Runs every test, against a throwaway PostgreSQL in a container.                                                     |
| `mise run e2e:install`     | Installs the browser tests' packages and browsers. Run it once, and after the packages change.                      |
| `mise run test:e2e`        | Runs the browser tests in `e2e/` against the same PostgreSQL.                                                       |
| `mise run test:all`        | Everything CI runs: `check`, `test:pg`, then `test:e2e`.                                                            |
| `mise run db:test:up`      | Starts that PostgreSQL on its own. `test:pg` starts it for you.                                                     |
| `mise run lint`            | Runs `go vet` and golangci-lint.                                                                                    |
| `mise run lint:leak`       | Fails if a tracked file contains private details or key material.                                                   |
| `mise run lint:migrations` | Fails if a released migration was changed, two share a version, or a new one is numbered below a released one.      |
| `mise run test:gate`       | Tests the push gate, `scripts/pre-push-gate.sh`.                                                                    |
| `mise run check`           | Build, lint, unit tests, the gate's tests, and both checks. CI runs the same, plus the database and browser tests.  |
| `mise run stack`           | Runs PostgreSQL, the migrations and `yonedad` in containers on `127.0.0.1:8090`, and seeds the fixture seeded last. |
| `mise run stack:solo`      | Starts the stack over with a new database, seeded with the fixture `solo`. Also `stack:team` and `stack:full`.      |
| `mise run ui`              | Runs `yonedad` from source on `127.0.0.1:8089` against the stack's database, for work on the web interface.         |
| `mise run stack:logs`      | Follows the containerized `yonedad`'s logs.                                                                         |
| `mise run down`            | Stops every container of this project. The database is kept.                                                        |
| `mise run image`           | Builds the container images with Podman.                                                                            |
| `mise run work <path>`     | Builds against a local checkout of a module, such as cli-toolkit, through a git-ignored `go.work`.                  |

## Where things are

| Path                      | What                                                                 |
| ------------------------- | -------------------------------------------------------------------- |
| `cmd/yonedad`             | The server's entrypoint: a few lines that call `pkg/daemon`.         |
| `cmd/yoneda`              | The command line's entrypoint: a few lines that call `pkg/client`.   |
| `pkg/daemon`              | Assembles `yonedad`. Public API: other builds extend it.             |
| `pkg/client`              | Assembles `yoneda` and its MCP server. Public API.                   |
| `internal/`               | Everything else. Not importable from outside this module.            |
| `internal/migrations/sql` | The database migrations.                                             |
| `internal/ui`             | The web interface. Its conventions are in [DESIGN.md](DESIGN.md).    |
| `e2e/`                    | The browser tests: a Node project of its own, never released.        |
| `scripts/devseed`         | Seeds the stack's fixtures of made-up data.                          |
| `.claude/`                | The pre-push review agents, the `/pre-push` skill and the push gate. |
| `docs/`                   | Documentation for people who run yoneda.                             |

## Making a change

1. Branch from `main`.
2. Make the change, with tests.
3. Run `mise run check` until it passes, `mise run test:pg` if you touched anything that uses the database, and `mise run test:e2e` if you touched the web interface.
4. Commit with [Conventional Commits](https://www.conventionalcommits.org): `type(scope): summary`, under 72 characters. The changelog is generated from these messages, so write the summary for a reader of the changelog.
5. Before you push, run `/pre-push` in Claude Code (see below).
6. Open a pull request against `main`.

A change to an exported name or signature in `pkg/` is a breaking change for anyone who builds on yoneda. Raise it in an issue before you write it.

## The development stack

`mise run stack` builds the images and runs everything in containers: PostgreSQL, a container that applies the migrations, and `yonedad`. Then it seeds a fixture: made-up data to try yoneda against. `mise run stack:<fixture>` deletes the stack's database, starts over and seeds the fixture named. After that, `mise run stack` seeds the same fixture again.

| Fixture | What it seeds                                       |
| ------- | --------------------------------------------------- |
| `solo`  | You alone. The default.                             |
| `team`  | You and made-up people sharing skills. Nothing yet. |
| `full`  | Every fixture together. Nothing yet.                |

The fixtures are the table in `scripts/devseed/main.go`. When you build a memory feature, add its made-up data to the fixtures it belongs in. Ports and the default fixture can be changed in a `.env`: see `.env.example`.

## The web interface

`yonedad` serves its own web interface, from `internal/ui`: pages rendered on the server with `html/template`, one hand-written stylesheet, and htmx for moving between pages without loading the shell again. There is no build step. [DESIGN.md](DESIGN.md) says how a page is structured, which components it may use, and how the stylesheet and the templates are written. Read it before you add a page or a component.

`mise run stack` shows the component gallery at `/admin/components`: every component in each of its states. It is the place to look at a change to the stylesheet. A server shows it only when `YONEDA_DEV_GALLERY=1`.

To work on the interface, edit and load the page again. `mise run stack` reads the templates, the stylesheet and the scripts from `internal/ui` on every request, so a change to one of them shows on the next load, with no rebuild. Go code is compiled in: after a change to a `.go` file, use `mise run ui`, which runs `yonedad` from source on `127.0.0.1:8089` with the same live files; stop it and run it again to pick the change up. A template that does not parse answers 500, and the log says why. In the containers, a file saved within a second of the last page load can be missing for a moment, which also answers 500: load the page again. The setting behind this is `YONEDA_DEV_UI_DIR`; a deployment never sets it.

The browser tests in `e2e/` drive the interface in Chromium and Firefox, on a phone's screen and with scripts off, and check every page with axe against WCAG 2.2 A and AA. See [e2e/README.md](e2e/README.md).

## Migrations

Migrations are goose SQL files in `internal/migrations/sql/`, embedded in the binary. `yonedad migrate up` applies them, and `yonedad serve` refuses to start while any are pending. A migration that is in a release (a `v*` tag) is never edited, renamed or removed: add a new one. Migrations no release has yet may be edited or folded together. `mise run lint:migrations` enforces this.

## Before you push

`/pre-push` is a Claude Code skill in this repository. It runs `mise run check`, then a set of review agents in `.claude/agents/` in parallel, each looking at one thing in the commits your branch adds: whether the history should be tidied, dead code, released migrations, docs that no longer match, the `pkg/` API, the rules in AGENTS.md, test quality, how many round trips a task takes (APIs are shaped around workflows, not data), and whether a REST API change respects which endpoints are stable (every REST endpoint is unstable unless an ADR declares it stable). When none of them fails, it records a pass for that commit.

A hook in `.claude/settings.json` stops Claude Code from running `git push`, `gh pr create` or `gh pr merge` until a pass is recorded for HEAD. It judges the repository the command acts on, so a session opened here can push another repository on that one's own review, and a repository with no `/pre-push` skill is not gated. It judges by HEAD even when you push some other branch. It does not stop a push you make yourself from a terminal.

## The leak check

`mise run lint:leak` fails when a tracked file contains a home-directory path, a private IP address, or a private key. If you have your own hostnames or terms that must never be committed, put one extended regular expression per line in `~/.config/leak-check/patterns`. The check reads that file, and it never enters the repository.
