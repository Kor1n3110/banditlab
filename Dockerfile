# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS build
RUN --mount=type=bind,target=/src,readonly --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    apk add --no-cache gcc musl-dev && cd /src && \
    CGO_ENABLED=1 go build -mod=readonly -tags sqlite_omit_load_extension -trimpath -o /out/server ./cmd/server && \
    apk del gcc musl-dev
FROM alpine:3.22
RUN mkdir /data && chown 65532:65532 /data
COPY --from=build /out/server /usr/local/bin/banditlab
ENV ADDR=:8080 DATABASE_PATH=/data/banditlab.db
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/banditlab"]
