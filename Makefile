.PHONY: dev down test test-integration verify

dev:
	docker compose up -d --wait db
	sh scripts/migrate-local.sh
	docker compose up --build -d --wait api
	curl --fail --retry 10 --retry-connrefused --retry-delay 1 http://127.0.0.1:$${RELAYLAB_PORT:-8080}/readyz

down:
	docker compose down

test:
	docker build --target build -t relaylab-checks .
	docker run --rm relaylab-checks sh -ec 'files=$$(gofmt -l cmd internal); if [ -n "$$files" ]; then echo "Format: $$files"; exit 1; fi; go vet ./...; go test -race -v ./...'

test-integration:
	sh scripts/check-integration.sh

verify: test test-integration

# Gitleaks v8.24.3. Limit scanner access to this checkout and disable networking.
GITLEAKS = docker run --rm --network none -v "$(CURDIR):/repo:ro" -w /repo \
	-e GIT_CONFIG_COUNT=1 -e GIT_CONFIG_KEY_0=safe.directory -e GIT_CONFIG_VALUE_0=/repo \
	zricethezav/gitleaks@sha256:e1b35e12a8c6fa8901f060459cfb6b2fc4c484d3afbe3b029733a3bbfab07055

.PHONY: scan-staged scan-history
scan-staged:
	@$(GITLEAKS) git --redact --staged .

scan-history:
	@$(GITLEAKS) git --redact --log-opts=--all .
