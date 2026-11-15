.PHONY: fmt vet lint test run migrate

fmt:
	gofmt -w cmd internal web

vet:
	go vet ./...

lint:
	golangci-lint run ./...

test:
	go test -race ./...

run:
	docker compose up -d --build

migrate:
	docker compose run --rm migrate
