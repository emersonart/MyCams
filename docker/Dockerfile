# Stage 1: Frontend build
FROM node:22-alpine AS web-builder
WORKDIR /web
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Backend Go build
FROM golang:1.24-alpine AS go-builder
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/mycams ./cmd/server

# Stage 3: Minimal runtime
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata wget \
    && addgroup -S mycams \
    && adduser -S -G mycams mycams

WORKDIR /app
COPY --from=go-builder /out/mycams /app/mycams
COPY --from=web-builder /web/dist /app/web

RUN chown -R mycams:mycams /app
USER mycams

EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/api/health >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/app/mycams"]
