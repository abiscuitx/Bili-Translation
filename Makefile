GO ?= go
SWIFT ?= swift
SWIFT_ARCH_FLAGS ?=
APP_DIR ?= $(HOME)/Applications
DIST := dist
MENU := macos/MenuBar

.PHONY: build install build-app install-app install-menu-app uninstall-app test clean

build:
	mkdir -p "$(DIST)"
	CGO_ENABLED=0 $(GO) build -trimpath -o "$(DIST)/bili-trans" ./cmd/bili-trans

install: build
	mkdir -p "$(HOME)/.local/bin"
	/usr/bin/install -m 0755 "$(DIST)/bili-trans" "$(HOME)/.local/bin/bili-trans"

build-app:
	cd "$(MENU)" && $(SWIFT) build -c release $(SWIFT_ARCH_FLAGS)
	@set -eu; \
	bin_dir=$$(cd "$(MENU)" && $(SWIFT) build -c release $(SWIFT_ARCH_FLAGS) --show-bin-path); \
	mkdir -p "$(DIST)"; \
	stage=$$(mktemp -d "$(DIST)/.app-build.XXXXXX"); \
	trap 'rm -rf "$$stage"' EXIT; trap 'exit 1' HUP INT TERM; \
	app="$$stage/BiliTrans.app"; \
	mkdir -p "$$app/Contents/MacOS" "$$app/Contents/Resources"; \
	cp "$(MENU)/Resources/Info.plist" "$$app/Contents/Info.plist"; \
	cp "$(MENU)/Resources/AppIcon.icns" "$$app/Contents/Resources/AppIcon.icns"; \
	/usr/bin/install -m 0755 "$$bin_dir/BiliTransMenu" "$$app/Contents/MacOS/BiliTransMenu"; \
	/usr/bin/plutil -lint "$$app/Contents/Info.plist"; \
	/usr/bin/codesign --force --deep --sign - "$$app"; \
	rm -rf "$(DIST)/BiliTrans.app"; \
	mv "$$app" "$(DIST)/BiliTrans.app"

install-app: install
	$(MAKE) install-menu-app

install-menu-app: build-app
	@set -eu; \
	mkdir -p "$(APP_DIR)"; \
	stage=$$(mktemp -d "$(APP_DIR)/.bili-trans.XXXXXX"); \
	app="$(APP_DIR)/BiliTrans.app"; \
	trap 'if [ -e "$$stage/previous.app" ] && [ ! -e "$$app" ]; then mv "$$stage/previous.app" "$$app" || exit 1; fi; rm -rf "$$stage"' EXIT; \
	trap 'exit 1' HUP INT TERM; \
	/usr/bin/ditto "$(DIST)/BiliTrans.app" "$$stage/BiliTrans.app"; \
	/usr/bin/codesign --verify --strict "$$stage/BiliTrans.app"; \
	if [ -e "$$app" ] || [ -L "$$app" ]; then mv "$$app" "$$stage/previous.app"; fi; \
	mv "$$stage/BiliTrans.app" "$$app"

uninstall-app:
	@set -eu; \
	label=com.local.bili-trans.menubar; \
	target="gui/$$(/usr/bin/id -u)/$$label"; \
	if details=$$(LC_ALL=C /bin/launchctl print "$$target" 2>&1); then \
		LC_ALL=C /bin/launchctl bootout "$$target"; \
	else \
		case "$$details" in *"Could not find service"*) ;; *) printf '%s\n' "$$details" >&2; exit 1;; esac; \
	fi; \
	rm -f "$(HOME)/Library/LaunchAgents/$$label.plist"; \
	if [ -d "$(APP_DIR)" ]; then \
		app="$$(cd "$(APP_DIR)" && pwd -P)/BiliTrans.app"; \
		pids=$$(/bin/ps -axww -o pid=,comm= | BILI_APP_BIN="$$app/Contents/MacOS/BiliTransMenu" /usr/bin/awk '{pid=$$1; sub(/^[[:space:]]*[0-9]+[[:space:]]+/, ""); if ($$0 == ENVIRON["BILI_APP_BIN"]) print pid}'); \
		for pid in $$pids; do \
			kill "$$pid" 2>/dev/null || ! kill -0 "$$pid" 2>/dev/null; \
			for tick in 1 2 3 4 5 6 7 8 9 10; do \
				kill -0 "$$pid" 2>/dev/null || break; /bin/sleep 0.2; \
			done; \
			if kill -0 "$$pid" 2>/dev/null; then printf 'BiliTransMenu (PID %s) did not exit\n' "$$pid" >&2; exit 1; fi; \
		done; \
		rm -rf "$$app"; \
	fi

test:
	$(GO) test ./...
	cd "$(MENU)" && $(SWIFT) test

clean:
	rm -rf "$(DIST)" "$(MENU)/.build"
