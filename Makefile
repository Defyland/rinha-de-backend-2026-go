.PHONY: run test test-race verify docker-config fetch-official-resources

run:
	go run ./cmd/rinha

test:
	go test ./...

test-race:
	go test -race ./...

verify:
	test -z "$$(gofmt -l .)"
	go vet ./...
	go test ./...
	go test -race ./...

docker-config:
	docker compose config >/dev/null

fetch-official-resources:
	./scripts/fetch-official-resources.sh
