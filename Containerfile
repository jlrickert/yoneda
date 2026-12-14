# Local checkouts of modules this one is built against, in place of the
# versions pinned in go.mod: one directory each. It is empty by default.
# `mise run image` fills it from go.work, when there is one, and passes it
# as `--build-context work=<dir>`, which replaces this stage.
FROM scratch AS work

FROM docker.io/library/golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
# The checkouts are copied in, not mounted, so the stages built from this
# one see the same workspace.
RUN --mount=type=bind,from=work,target=/mnt/work \
    if ls /mnt/work/*/go.mod >/dev/null 2>&1; then \
      echo "building against the local checkouts in the work build context"; \
      cp -R /mnt/work /work && go work init . /work/*; \
    else \
      echo "building against the versions pinned in go.mod"; \
    fi \
 && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/yonedad ./cmd/yonedad \
 && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/yoneda ./cmd/yoneda

# The development image: what `mise run stack` runs beside yonedad to seed
# its database. It is never released. A plain build stops at the last stage
# and does not build this one.
FROM build AS dev-build
RUN CGO_ENABLED=0 go build -trimpath -o /out/devseed ./scripts/devseed

FROM docker.io/library/alpine:3.22 AS dev
RUN adduser -D -H -u 10001 yoneda \
 && mkdir -p /run/devseed/state \
 && chown -R yoneda:yoneda /run/devseed
COPY --from=build /out/yonedad /out/yoneda /usr/local/bin/
COPY --from=dev-build /out/devseed /usr/local/bin/
USER yoneda
ENV DEVSEED_STATE_DIR=/run/devseed/state
CMD ["devseed"]

FROM docker.io/library/alpine:3.22
ARG VERSION=dev
ARG REVISION=unknown
ARG SOURCE=https://github.com/jlrickert/yoneda
LABEL org.opencontainers.image.title="yoneda" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${REVISION}" \
      org.opencontainers.image.source="${SOURCE}" \
      org.opencontainers.image.licenses="Apache-2.0"
RUN apk add --no-cache ca-certificates && adduser -D -H -u 10001 yoneda
COPY --from=build /out/yonedad /out/yoneda /usr/local/bin/
USER yoneda
ENV YONEDA_LISTEN=0.0.0.0:8090 \
    YONEDA_LOG_FORMAT=json
EXPOSE 8090
ENTRYPOINT ["/usr/local/bin/yonedad"]
CMD ["serve"]
