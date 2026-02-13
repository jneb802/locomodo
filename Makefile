VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
LDFLAGS  = -X github.com/benjmarston/locomodo/cmd/locomodo/commands.Version=$(VERSION) \
           -X github.com/benjmarston/locomodo/cmd/locomodo/commands.Commit=$(COMMIT)

.PHONY: build install clean

build:
	go build -ldflags "$(LDFLAGS)" -o locomodo ./cmd/locomodo/

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/locomodo/

clean:
	rm -f locomodo

.PHONY: lint
lint:
	go vet ./...
