# yoneda documentation

This directory holds documentation for people who run yoneda: how to install, configure, and use it.

There is little to document yet. Yoneda is an early scaffold.

## Configuration

`yonedad` is configured only through environment variables.

| Variable                      | Default               | Meaning                                                                                 |
| ----------------------------- | --------------------- | --------------------------------------------------------------------------------------- |
| `YONEDA_LISTEN`               | `127.0.0.1:8090`      | Address the HTTP server binds. `yonedad serve --addr` overrides it.                     |
| `YONEDA_DATABASE_URL`         | none; required        | PostgreSQL connection URL that `yonedad` serves from.                                   |
| `YONEDA_MIGRATE_DATABASE_URL` | `YONEDA_DATABASE_URL` | PostgreSQL connection URL that `yonedad migrate` uses, for a role that owns the schema. |
| `YONEDA_LOG_FORMAT`           | text                  | Set to `json` for JSON log lines.                                                       |
| `YONEDA_LOG_LEVEL`            | info                  | Set to `debug` for debug output.                                                        |

Both database URLs contain a password, so each can be given as a file instead: `YONEDA_DATABASE_URL_FILE` or `YONEDA_MIGRATE_DATABASE_URL_FILE` names a file that holds the URL. For each URL, set one form or the other, not both. `yonedad` removes both from its environment once it has read them.

`yonedad` speaks plain HTTP. Put a reverse proxy in front of it to terminate TLS. `GET /healthz` returns `200 ok` while the process is up. `GET /readyz` returns `200 ready` while it can also reach its database, and `503` otherwise.

## Stability

Yoneda has no stable REST API yet. Any REST endpoint may change without notice until it is explicitly declared stable. The health probes `/healthz` and `/readyz` are not part of the REST API.

## The database

`yonedad` needs PostgreSQL. It keeps everything in the schema `yoneda`. Before the first start, and after every upgrade, apply the migrations:

```sh
yonedad migrate up
```

`yonedad serve` refuses to start while a migration is pending. `yonedad migrate status` shows the applied version and how many are pending.

## Running in a container

No image is published yet. Build one from a checkout, apply the migrations, and run it:

```sh
podman build --file Containerfile --tag localhost/yoneda:dev .
podman run --rm -e YONEDA_DATABASE_URL localhost/yoneda:dev migrate up
podman run --rm -p 8090:8090 -e YONEDA_DATABASE_URL localhost/yoneda:dev
```

Set `YONEDA_DATABASE_URL` in your shell first, for example to `postgres://yoneda:PASSWORD@db.example.internal:5432/yoneda`. The image runs `yonedad serve` as a non-root user, listening on port 8090 with JSON logs.
