# yoneda documentation

This directory holds documentation for people who run yoneda: how to install, configure, and use it.

There is little to document yet. Yoneda is an early scaffold.

## Configuration

`yonedad` is configured only through environment variables.

| Variable            | Default          | Meaning                                                             |
| ------------------- | ---------------- | ------------------------------------------------------------------- |
| `YONEDA_LISTEN`     | `127.0.0.1:8090` | Address the HTTP server binds. `yonedad serve --addr` overrides it. |
| `YONEDA_LOG_FORMAT` | text             | Set to `json` for JSON log lines.                                   |
| `YONEDA_LOG_LEVEL`  | info             | Set to `debug` for debug output.                                    |

`yonedad` speaks plain HTTP. Put a reverse proxy in front of it to terminate TLS. `GET /healthz` returns `200 ok` when the server is up.

## Running in a container

No image is published yet. Build one from a checkout and run it:

```sh
podman build --file Containerfile --tag localhost/yoneda:dev .
podman run --rm -p 8090:8090 localhost/yoneda:dev
```

The image runs `yonedad serve` as a non-root user, listening on port 8090 with JSON logs.
