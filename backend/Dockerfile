# ================================
# Stage 1: Python Algorithm Layer
# ================================
FROM python:3.11-slim as python-base

WORKDIR /app/python
COPY python/requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY python/ .

# ================================
# Stage 2: Go Build Layer
# ================================
FROM golang:1.22-alpine as go-builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /build
COPY go/go.mod go/go.sum ./
RUN go mod download

COPY go/ .
RUN CGO_ENABLED=1 GOOS=linux go build \
    -ldflags="-w -s -X main.Version=${VERSION:-dev}" \
    -o /build/server ./cmd/server

# ================================
# Stage 3: Development Environment
# ================================
FROM golang:1.22-alpine as development

RUN apk add --no-cache python3 py3-pip sqlite ca-certificates

WORKDIR /app
COPY --from=python-base /usr/local/lib/python3.11 /usr/local/lib/python3.11
COPY --from=python-base /app/python /app/python
COPY --from=go-builder /build/server /app/server

ENV PYTHONPATH=/app/python
ENV PATH="/usr/local/bin:${PATH}"

EXPOSE 8080
CMD ["/app/server"]

# ================================
# Stage 4: Production Environment (Minimal)
# ================================
FROM alpine:3.19 as production

RUN apk add --no-cache python3 sqlite ca-certificates tzdata && \
    rm -rf /var/cache/apk/*

WORKDIR /app
COPY --from=python-base /usr/local/lib/python3.11/site-packages /usr/lib/python3.11/site-packages
COPY --from=python-base /app/python /app/python
COPY --from=go-builder /build/server /app/server

# Security: non-root user
RUN adduser -D -u 1000 appuser && \
    mkdir -p /app/data && \
    chown -R appuser:appuser /app
USER appuser

ENV PYTHONPATH=/app/python
ENV TZ=Asia/Shanghai

EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=10s --start-period=15s --retries=3 \
    CMD wget -q --spider http://localhost:8080/health || exit 1

CMD ["/app/server"]
