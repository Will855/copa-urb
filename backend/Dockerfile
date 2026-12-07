# syntax=docker/dockerfile:1
#
# Imagen de produccion de la API FutsalPro (Go, CGO desactivado).
#
# Multi-stage:
#   builder  -> compila los tres binarios (api, migrate, seed) con CGO_ENABLED=0
#   runtime  -> alpine minimo, usuario no root, sin toolchain ni codigo fuente
#
# No lleva ningun secreto: toda la configuracion llega por variables de
# entorno en tiempo de ejecucion (ver .env.example en la raiz del repo).

# ---------------------------------------------------------------------------
# builder
# ---------------------------------------------------------------------------
FROM golang:1.26-alpine AS builder

WORKDIR /src

# Las dependencias primero: esta capa solo se invalida si cambian go.mod/go.sum.
COPY go.mod go.sum ./
RUN go mod download

# El resto del codigo (las migraciones SQL van embebidas con go:embed, asi que
# no hay que montar el directorio migrations/ en tiempo de ejecucion).
COPY . .

ARG TARGETOS=linux
ARG TARGETARCH=amd64

# -trimpath y -ldflags="-s -w": binario reproducible y sin tabla de simbolos.
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
        go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
        go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate \
 && CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
        go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed

# ---------------------------------------------------------------------------
# runtime
# ---------------------------------------------------------------------------
FROM alpine:3.21 AS runtime

# ca-certificates: TLS saliente (la API no lo usa hoy, pero es barato).
# tzdata: la API maneja fechas de partido con zona horaria.
# wget (busybox): para el HEALTHCHECK.
RUN apk add --no-cache ca-certificates tzdata \
 && addgroup -S app \
 && adduser -S -G app -H -s /sbin/nologin app

WORKDIR /app

COPY --from=builder /out/api /out/migrate /out/seed /app/

# Puerto interno de escucha. HTTP_ADDR debe terminar en :8080 (o ajustar
# HEALTHCHECK_PORT y el mapeo de puertos en docker-compose.prod.yml).
ENV HEALTHCHECK_PORT=8080

USER app

EXPOSE 8080

# Liveness: /healthz no toca dependencias, asi que basta para saber si el
# proceso responde. La readiness real (Postgres + Redis) es /readyz.
HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD wget -q -O /dev/null "http://127.0.0.1:${HEALTHCHECK_PORT}/healthz" || exit 1

ENTRYPOINT ["/app/api"]
