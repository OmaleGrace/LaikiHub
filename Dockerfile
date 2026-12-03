# syntax=docker/dockerfile:1
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/laikihub .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata wget \
 && addgroup -S app && adduser -S -G app app
WORKDIR /app
# Templates, schema and migrations are embedded in the binary; static files are served from disk.
COPY --from=build /out/laikihub /app/laikihub
COPY static /app/static
USER app
ENV PORT=8080 TZ=Africa/Lagos
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
  CMD wget -qO- "http://127.0.0.1:${PORT}/healthz" >/dev/null || exit 1
ENTRYPOINT ["/app/laikihub"]
