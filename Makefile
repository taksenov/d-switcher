GO ?= go
BIN_DIR := bin
CLI := $(BIN_DIR)/d-switcher
MENUBAR := $(BIN_DIR)/d-switcher-menubar

.PHONY: all build build-cli build-menubar test tapcheck fmt vet check clean permission

all: build

build: build-cli build-menubar

build-cli:
	$(GO) build -o $(CLI) .

build-menubar:
	$(GO) build -o $(MENUBAR) ./cmd/d-switcher-menubar

test:
	$(GO) test ./...

# Posts real key presses into the frontmost application, so it is opt-in.
tapcheck:
	DSW_TAPCHECK=1 $(GO) test -count=1 -v ./internal/hotkey/tapcheck/ ./internal/app/

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

check: fmt vet test

# Opens the Accessibility pane of System Settings.
permission:
	open "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility"

clean:
	rm -rf bin
