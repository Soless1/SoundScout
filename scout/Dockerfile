FROM golang:1.25-alpine AS builder
WORKDIR /app/scout
COPY scout/go.mod scout/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY scout/ ./
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -o /bin/scout ./cmd/app

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata chromium \
    && addgroup -g 10001 scout && adduser -D -u 10001 -G scout scout
ENV HOME=/home/scout
WORKDIR /app
COPY --from=builder /bin/scout ./scout
USER 10001
CMD ["./scout"]
