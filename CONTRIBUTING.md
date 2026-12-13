# Contributing to yoneda

This guide gets you from a fresh clone to a change that is ready for review. The rules every change must follow, for people and for AI agents alike, are in [AGENTS.md](AGENTS.md). Read it before your first pull request.

## Set up

You need [mise](https://mise.jdx.dev). It installs the pinned Go and golangci-lint versions for this repository, so you don't need them installed globally. [Podman](https://podman.io) is needed only to build the container image.

```sh
git clone https://github.com/jlrickert/yoneda.git
cd yoneda
mise install
mise run check
```

If `mise run check` passes, you are set up.

## Everyday tasks

| Command              | What it does                                                         |
| -------------------- | -------------------------------------------------------------------- |
| `mise run build`     | Builds `./bin/yonedad` and `./bin/yoneda`.                           |
| `mise run test`      | Runs the unit tests with the race detector.                          |
| `mise run lint`      | Runs `go vet` and golangci-lint.                                     |
| `mise run lint:leak` | Fails if a tracked file contains private details or key material.    |
| `mise run check`     | All of the above. CI runs the same checks.                           |
| `mise run dev`       | Runs `yonedad serve` on `127.0.0.1:8090`.                            |
| `mise run image`     | Builds the container image with Podman.                              |

## Where things are

| Path                   | What                                                                 |
| ---------------------- | -------------------------------------------------------------------- |
| `cmd/yonedad`          | The server's entrypoint: a few lines that call `pkg/daemon`.         |
| `cmd/yoneda`           | The command line's entrypoint: a few lines that call `pkg/client`.   |
| `pkg/daemon`           | Assembles `yonedad`. Public API: other builds extend it.             |
| `pkg/client`           | Assembles `yoneda` and its MCP server. Public API.                   |
| `internal/`            | Everything else. Not importable from outside this module.            |
| `docs/`                | Documentation for people who run yoneda.                             |

## Making a change

1. Branch from `main`.
2. Make the change, with tests.
3. Run `mise run check` until it passes.
4. Commit with [Conventional Commits](https://www.conventionalcommits.org): `type(scope): summary`, under 72 characters. The changelog is generated from these messages, so write the summary for a reader of the changelog.
5. Open a pull request against `main`.

A change to an exported name or signature in `pkg/` is a breaking change for anyone who builds on yoneda. Raise it in an issue before you write it.

## The leak check

`mise run lint:leak` fails when a tracked file contains a home-directory path, a private IP address, or a private key. If you have your own hostnames or terms that must never be committed, put one extended regular expression per line in `~/.config/leak-check/patterns`. The check reads that file, and it never enters the repository.
