APPS    := gst gst-tui gst-web
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE    ?= $(shell date -u +'%Y-%m-%dT%H:%M:%SZ')
# -X paths are case-sensitive; must match the vars in cmd/*/main.go and .goreleaser.yaml.
LDFLAGS := -ldflags "-s -w -X main.Version=$(VERSION) -X main.Commit=$(COMMIT) -X main.Date=$(DATE)"
# Keep in lockstep with the version pinned in .github/workflows/ci.yml.
GOLANGCI_VERSION := v2.16.0

.PHONY: build $(APPS) test vet lint lint-install fmt fmt-check docs run-tui run-web clean

build: $(APPS)

$(APPS):
	go build $(LDFLAGS) -o bin/$@ ./cmd/$@

test:
	go test ./... -race -cover

vet:
	go vet ./...

lint:
	golangci-lint run ./...

lint-install:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION)

fmt:
	gofmt -w .

fmt-check:
	@files="$$(gofmt -l .)"; \
	if [ -n "$$files" ]; then \
		echo "Go files are not formatted:"; echo "$$files"; exit 1; \
	fi

# docs/gst*.md is generated from the cobra commands; never edit it by hand.
docs:
	go run ./cmd/create-docs

run-tui: gst-tui
	./bin/gst-tui

run-web: gst-web
	./bin/gst-web

clean:
	rm -rf bin/
