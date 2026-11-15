FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web/map ./web/map
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/bot ./cmd/bot

FROM alpine:3.21
RUN apk add --no-cache tzdata && adduser -D -H -u 10001 app
COPY --from=build /out/bot /app/bot
USER app
ENTRYPOINT ["/app/bot"]
