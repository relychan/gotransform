.PHONY: format
format:
	gofmt -w -s .

.PHONY: test
test:
	go test -v -race -timeout 3m -coverprofile=coverage.out ./...

# Install golangci-lint tool to run lint locally
# https://golangci-lint.run/usage/install
.PHONY: lint
lint:
	golangci-lint run

.PHONY: lint-fix
lint-fix:
	golangci-lint run --fix


.PHONY: bench
bench:
	go test -run '^$$' -bench . -benchmem ./...

# Fuzz each config decoder for FUZZTIME (default 1m). Failing inputs are saved under testdata/fuzz.
FUZZTIME ?= 1m

.PHONY: fuzz
fuzz:
	go test -run '^$$' -fuzz 'FuzzTemplateTransformerConfig_JSON$$' -fuzztime $(FUZZTIME) .
	go test -run '^$$' -fuzz 'FuzzTemplateTransformerConfig_YAML$$' -fuzztime $(FUZZTIME) .

.PHONY: build-jsonschema
build-jsonschema:
	./jsonschema/build.sh
