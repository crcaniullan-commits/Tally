# Contexto de build esperado: Src/Backend
# (los COPY son relativos a esa carpeta, salvo entrypoint.sh, que viene del
# named context "scripts" = maquinas-virtuales/docker)
#
# Build manual, desde principal/:
#   docker build -f maquinas-virtuales/docker/Dockerfile \
#     --build-context scripts=maquinas-virtuales/docker \
#     -t app Src/Backend

# Build stage
FROM golang:1.27-alpine AS builder

WORKDIR /build

# Cache dependencies first
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY cmd ./cmd
COPY internal ./internal
COPY docs ./docs
COPY migrations ./migrations

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /server ./cmd \
    && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -tags 'postgres' -o /migrate github.com/golang-migrate/migrate/v4/cmd/migrate

# Test stage
# Debe ir ANTES del runtime: `docker build` sin --target usa la última etapa,
# y el servicio `app` de docker-compose depende de que esa siga siendo runtime.
FROM golang:1.27-alpine AS test

# El race detector necesita cgo, y cgo necesita un compilador C: la imagen
# alpine no trae gcc. Sin esto, "go test -race" aborta con
# "-race requires cgo; enable cgo by setting CGO_ENABLED=1".
RUN apk add --no-cache gcc musl-dev

ENV CGO_ENABLED=1

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

# Los _test.go viven dentro de internal/, así que este COPY los incluye
COPY cmd ./cmd
COPY internal ./internal
COPY docs ./docs
COPY migrations ./migrations

CMD ["go", "test", "-race", "-cover", "./..."]

# Runtime stage
FROM alpine:3.21 AS runtime

RUN apk add --no-cache ca-certificates \
    && adduser -D -u 10001 app

WORKDIR /app

COPY --from=builder /server /app/server
COPY --from=builder /migrate /app/migrate
COPY --from=builder /build/migrations /app/migrations
# Named context "scripts" = maquinas-virtuales/docker (definido en docker-compose.yml)
COPY --from=scripts /entrypoint.sh /app/entrypoint.sh

RUN chmod +x /app/entrypoint.sh \
    && mkdir -p /app/data/files \
    && chown -R app:app /app/data

USER app

EXPOSE 8080

ENTRYPOINT ["/app/entrypoint.sh"]
