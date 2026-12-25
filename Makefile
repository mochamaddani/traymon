BIN       := $(HOME)/.local/bin/traymon
AUTOSTART := $(HOME)/.config/autostart/traymon.desktop

.PHONY: build test install restart

build:
	go build -o traymon .

test:
	go vet ./...
	go test ./...

install: build
	install -Dm755 traymon "$(BIN)"
	install -d "$(dir $(AUTOSTART))"
	sed 's|%h|$(HOME)|' traymon.desktop > "$(AUTOSTART)"

# Installs first, then stops the running copy (if any) and starts the new one.
restart: install
	@pkill -u "$$(id -u)" -x traymon || true
	@for i in $$(seq 50); do \
		pgrep -u "$$(id -u)" -x traymon >/dev/null || break; sleep 0.1; \
	done; \
	if pgrep -u "$$(id -u)" -x traymon >/dev/null; then \
		echo "traymon did not stop" >&2; exit 1; \
	fi
	@setsid -f "$(BIN)" >/dev/null 2>&1 </dev/null
	@echo "traymon restarted"
