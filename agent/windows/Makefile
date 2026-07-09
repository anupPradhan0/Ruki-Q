.PHONY: build build-linux build-windows build-windows7 run run-server run-local localhost localhost-stop install-ngrok live live-stop package-windows purge-fake tidy

BINARY_LINUX ?= agent-linux
BINARY_WIN ?= release/windows/Ruki-Q-Agent.exe
BINARY_WIN7 ?= release/windows7/Ruki-Q-windows7-amd64.exe
DIST ?= ../../server/agent-dist
SERVER ?= server
NGROK_BIN ?= ./bin/ngrok

# The main module targets go 1.20 (Windows 7 lane). GOWORK=off keeps every build
# on the module's own go.mod so a stray parent go.work can never pull in a newer
# toolchain's deps.
NOWORK ?= GOWORK=off

# Go 1.20 is the LAST toolchain that emits Windows 7-capable binaries (Go 1.21+
# requires Win10). Install it once with:
#   go install golang.org/dl/go1.20.14@latest && go1.20.14 download
GO_WIN7 ?= go1.20.14

# Per-variant version from the committed manifest (single source of truth shared
# with the server). Built in node so a missing node/manifest degrades to an empty
# flag (Go's built-in default stands) rather than blanking the version. The
# Variant string is injected literally in each build target below.
VERSPKG ?= rukiq/agent/pkg/version
MANIFEST ?= $(DIST)/versions.json
WIN_LDX := $(shell node -p "'-X $(VERSPKG).Version='+require('$(MANIFEST)')['windows']" 2>/dev/null)
WIN7_LDX := $(shell node -p "'-X $(VERSPKG).Version='+require('$(MANIFEST)')['windows7']" 2>/dev/null)

# Linux binaries (for dev server on Linux only)
build: build-linux build-server

build-linux:
	@if [ -f cmd/agent/resource.syso ]; then mv cmd/agent/resource.syso cmd/agent/.resource.syso.bak; fi
	$(NOWORK) go build -o $(BINARY_LINUX) ./cmd/agent/
	@if [ -f cmd/agent/.resource.syso.bak ]; then mv cmd/agent/.resource.syso.bak cmd/agent/resource.syso; fi

build-server:
	$(NOWORK) go build -o $(SERVER) ./cmd/server/

# Real Windows 64-bit executable (activity only, no live streaming) — legacy target.
build-windows: windows-versioninfo
	@mkdir -p release/windows/configs
	$(NOWORK) GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o $(BINARY_WIN) ./cmd/agent/
	@echo "Built Windows agent: $(BINARY_WIN)"
	@file $(BINARY_WIN)

# Windows 7 lane: SAME source, built with Go 1.20 (the last Win7-capable Go).
# Selected at compile time by build tags (pkg/logger has a !go1.21 twin). The
# resulting exe runs on Win7/8/8.1/10/11. Serve it via GET /download/agent/windows7.
build-windows7: windows-versioninfo
	@command -v $(GO_WIN7) >/dev/null 2>&1 || { \
		echo "ERROR: $(GO_WIN7) not found. Install it once with:"; \
		echo "  go install golang.org/dl/go1.20.14@latest && go1.20.14 download"; \
		exit 1; }
	@mkdir -p $(dir $(BINARY_WIN7))
	$(NOWORK) GOOS=windows GOARCH=amd64 $(GO_WIN7) build -ldflags="-s -w $(WIN7_LDX) -X $(VERSPKG).Variant=windows7" -o $(BINARY_WIN7) ./cmd/agent/
	@rm -f cmd/agent/resource.syso   # transient; embedded at link time. Leaving it breaks native `go build ./...`
	@echo "Built Windows 7 agent: $(BINARY_WIN7)"
	@file $(BINARY_WIN7)
	@echo "Serve it:  cp $(BINARY_WIN7) ../../server/agent-dist/Ruki-Q-windows7-amd64.exe"

# Embeds FileDescription "Ruki-Q Agent" for Task Manager (Details -> Description)
windows-versioninfo:
	@echo "Generating Windows version info..."
	@go run github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.4.1 \
		-o cmd/agent/resource.syso cmd/agent/versioninfo.json

package-windows: build-windows
	@cp configs/config.ngrok.yaml release/windows/configs/config.yaml 2>/dev/null || cp configs/config.ngrok.example.yaml release/windows/configs/config.yaml
	@cp $(BINARY_WIN) release/windows/InstallAgent.exe
	@echo Ruki-Q Windows package > release/windows/BUILD_ID.txt
	@echo Build: $$(date -u +%Y-%m-%dT%H:%M:%SZ) >> release/windows/BUILD_ID.txt
	@echo INSTALL.bat Step 2 must say Copying files NOT Ruki-Q-Agent.exe -install >> release/windows/BUILD_ID.txt
	@echo "Hidden autostart: powershell in schtasks TR; no schtasks /Run on install" >> release/windows/BUILD_ID.txt
	@echo Slim modules: heartbeat apptimeline browser screenshot systemevents >> release/windows/BUILD_ID.txt
	@test -f release/windows/WINDOWS-TROUBLESHOOT.md
	@mkdir -p dist
	@rm -f dist/Ruki-Q-Windows.zip
	@cd release/windows && zip -qr ../../dist/Ruki-Q-Windows.zip .
	@ls -la dist/Ruki-Q-Windows.zip
	@echo "Windows package ready: release/windows/"
	@echo "  SHARE THIS ZIP: dist/Ruki-Q-Windows.zip"
	@echo "  Or folder:      release/windows/"
	@echo "  Run on Windows: Ruki-Q-Agent.exe -config configs\\config.yaml"

tidy:
	go mod tidy

run:
	go run ./cmd/agent/ -config configs/config.example.yaml

run-server:
	go run ./cmd/server/ -addr :8080 -data ./data

# Kill port 8080 if busy, build server binary, run dashboard (fast)
localhost:
	@chmod +x scripts/start-localhost.sh scripts/stop-localhost.sh
	@./scripts/start-localhost.sh

localhost-stop:
	@chmod +x scripts/stop-localhost.sh
	@./scripts/stop-localhost.sh

run-local:
	go run ./cmd/agent/ -config configs/config.local.yaml

run-all:
	@echo "Start server in one terminal: make run-server"
	@echo "Start agent in another:       make run-local"

install-ngrok:
	@mkdir -p bin
	@curl -sSL https://bin.equinox.io/c/bNyj1mQVY4c/ngrok-v3-stable-linux-amd64.tgz -o /tmp/ngrok.tgz
	@tar -xzf /tmp/ngrok.tgz -C bin ngrok
	@chmod +x bin/ngrok
	@echo "ngrok installed to $(NGROK_BIN)"

live:
	@chmod +x scripts/start-live.sh scripts/stop-live.sh
	@NGROK_BIN=$(NGROK_BIN) ./scripts/start-live.sh

live-stop:
	@./scripts/stop-live.sh

# Delete test / install-probe / empty system rows from telemetry.json and running server
purge-fake:
	@chmod +x scripts/purge-fake-telemetry.sh
	@./scripts/purge-fake-telemetry.sh
