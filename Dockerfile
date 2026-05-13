# ============================================================
# Stage 1: build frontend
# ============================================================
FROM node:20-alpine AS frontend

WORKDIR /app/frontend

COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci

COPY frontend/ ./
RUN npm run build

# ============================================================
# Stage 2: build backend
# ============================================================
FROM golang:1.26-alpine AS backend
WORKDIR /app/backend

COPY backend/ ./
COPY --from=frontend /app/frontend/dist ./cmd/server/web/dist

RUN CGO_ENABLED=0 GOOS=linux go build \
  -ldflags="-s -w" \
  -o /server \
  ./cmd/server

# ============================================================
# Stage 2: minimal runtime image
# ============================================================
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=backend /server /server

USER nonroot:nonroot
EXPOSE 8080

ENTRYPOINT ["/server"]