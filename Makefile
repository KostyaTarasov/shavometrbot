.PHONY: fmt vet lint test run migrate

fmt:
	gofmt -w assets cmd internal web

vet:
	go vet ./...

lint:
	golangci-lint run ./...

test:
	go test -race ./...
	node --test web/map/app.test.js
	node web/map/app.selfcheck.mjs

run:
	docker compose up -d --build

migrate:
	docker compose run --rm migrate
