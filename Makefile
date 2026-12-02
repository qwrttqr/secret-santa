.PHONY: all windows linux macos

GO ?= go
DIST ?= dist

all: windows linux macos

windows: | $(DIST)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -o "$(DIST)/secret-santa-windows-amd64.exe" ./cmd
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 $(GO) build -o "$(DIST)/secret-santa-windows-arm64.exe" ./cmd

linux: | $(DIST)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -o "$(DIST)/secret-santa-linux-amd64" ./cmd
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -o "$(DIST)/secret-santa-linux-arm64" ./cmd

macos: | $(DIST)
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GO) build -o "$(DIST)/secret-santa-macos-amd64" ./cmd
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GO) build -o "$(DIST)/secret-santa-macos-arm64" ./cmd

$(DIST):
	mkdir -p "$@"
