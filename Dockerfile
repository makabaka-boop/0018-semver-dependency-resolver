# syntax=docker/dockerfile:1

# Build stage: compile the static binary for the target platform.
FROM golang:1.22-alpine AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src

# Cache module downloads before copying source.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -ldflags="-s -w" -o /out/resolver ./cmd/server

# Runtime stage: minimal distroless-like image.
FROM alpine:3.20
RUN addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY --from=build /out/resolver /app/resolver

# The service persists a SQLite file under /app/data.
RUN mkdir -p /app/data && chown -R app:app /app/data
USER app

ENV PORT=8080
ENV DB_PATH=/app/data/resolver.db
EXPOSE 8080
ENTRYPOINT ["/app/resolver"]
