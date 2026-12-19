.PHONY: dev down test test-integration verify

dev:
	docker compose up --build -d --wait
	curl --fail --retry 10 --retry-connrefused --retry-delay 1 http://127.0.0.1:$${RELAYLAB_PORT:-8080}/readyz

down:
	docker compose down

test:
	docker build --target build -t relaylab-checks .
	docker run --rm relaylab-checks sh -ec 'test -z "$$(gofmt -l cmd internal)" && go vet ./... && go test -race -v ./...'

test-integration:
	sh scripts/check-health.sh

verify: test test-integration
