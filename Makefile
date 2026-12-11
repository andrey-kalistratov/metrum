GOLANGCI_LINT_VERSION := v2.16.0

.PHONY: lint test

# Проверка Go-кода линтерами.
lint:
	docker run --rm \
		--mount "type=bind,source=$(CURDIR),target=/app,readonly" \
		--mount "type=volume,source=golangci-lint-cache,target=/cache" \
		--env GOCACHE=/cache/go-build \
		--env GOMODCACHE=/cache/go-mod \
		--env GOLANGCI_LINT_CACHE=/cache/$(GOLANGCI_LINT_VERSION) \
		--workdir /app \
		golangci/golangci-lint:$(GOLANGCI_LINT_VERSION) golangci-lint run ./...

# Запуск юнит тестов.
test:
	go test ./...
