FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web/map ./web/map
COPY assets/assets.go assets/logo.jpg assets/profile.jpg ./assets/
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    mkdir -p /out && CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/ ./cmd/bot ./cmd/import-osm

FROM alpine:3.21
RUN apk add --no-cache tzdata && adduser -D -H -u 10001 app
COPY --from=build /out/bot /app/bot
COPY --from=build /out/import-osm /app/import-osm
USER app
ENTRYPOINT ["/app/bot"]
