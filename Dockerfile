# Stage 1: Build Vue 3 Console
FROM node:22-alpine AS web-builder
WORKDIR /src/web
COPY web/package.json web/package-lock.json* ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Stage 2: Build static Go single binary (pure-Go SQLite, CGO_ENABLED=0)
FROM golang:alpine AS go-builder
ENV GOTOOLCHAIN=auto
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY --from=web-builder /src/internal/web/dist ./internal/web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/loomy-gateway ./cmd/loomy-gateway

# Stage 3: Minimal hardened runtime
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
 && addgroup -S loomy && adduser -S -G loomy loomy \
 && mkdir -p /app/data && chown -R loomy:loomy /app
WORKDIR /app
COPY --from=go-builder --chown=loomy:loomy /out/loomy-gateway /app/loomy-gateway
USER loomy
EXPOSE 17890
VOLUME ["/app/data"]
ENTRYPOINT ["/app/loomy-gateway", "serve", "-config", "/app/data/config.json"]
