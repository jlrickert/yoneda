FROM docker.io/library/golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/yonedad ./cmd/yonedad \
 && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/yoneda ./cmd/yoneda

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
