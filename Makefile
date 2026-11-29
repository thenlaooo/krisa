SHELL := /bin/sh
GO ?= go

-include local.env

BOT ?=
CHAT ?=
PASS ?=
VERSION ?= 2.0
TELEGRAM_VER ?= 7.4.7
REL ?= v2.0.0
PERSIST ?= false

export CGO_ENABLED := 0
export GOFLAGS := -mod=mod

LDFLAGS = -s -w -X main.botToken=$(BOT) -X main.chatID=$(CHAT) -X main.buildPass=$(PASS) -X main.buildPersist=$(PERSIST) -X main.version=$(VERSION)
EPOCH := $(shell git log -1 --format=%ct 2>/dev/null || date +%s)

define build
	@echo "-> $(3)"
	@GOOS=$(1) GOARCH=$(2) $(GO) build -trimpath -buildvcs=false -ldflags '$(LDFLAGS) $(4)' -o '$(3)' ./cmd/krisa
endef

.PHONY: all check winres artifact-win artifact-win-hta artifact-lin lnk tools dev clean

all:
	$(call build,linux,amd64,dist/krisa-linux-amd64,)
	$(call build,linux,arm64,dist/krisa-linux-arm64,)
	@echo "-> dist/krisa-linux-armv7"
	@GOOS=linux GOARCH=arm GOARM=7 $(GO) build -trimpath -buildvcs=false -ldflags '$(LDFLAGS)' -o dist/krisa-linux-armv7 ./cmd/krisa
	$(call build,windows,amd64,dist/krisa-windows-amd64.exe,-H windowsgui)
	$(call build,windows,arm64,dist/krisa-windows-arm64.exe,-H windowsgui)
	$(call build,windows,386,dist/krisa-windows-386.exe,-H windowsgui)
	$(call build,darwin,amd64,dist/krisa-darwin-amd64,)
	$(call build,darwin,arm64,dist/krisa-darwin-arm64,)

check:
	@test -z "$$(gofmt -l .)" || { echo "gofmt:"; gofmt -l .; exit 1; }
	go vet ./...
	CGO_ENABLED=1 go test -race ./...
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

winres:
	go run github.com/tc-hib/go-winres@latest make --in winres/winres.json --arch amd64,386,arm64 --out winres/rsrc
	cp winres/rsrc_windows_*.syso cmd/krisa/

artifact-win:
	mkdir -p dist/artifacts/win
	$(call build,windows,amd64,dist/artifacts/win/Telegram.exe,-H windowsgui -X main.buildPersist=true)
	cp dist/artifacts/win/Telegram.exe dist/artifacts/win/td-update-win-x64.exe
	cp winres/icon.ico dist/artifacts/win/telegram.ico
	$(MAKE) lnk
	$(GO) run ./cmd/zipdir -out dist/artifacts/win/td-portable-win-x64-$(TELEGRAM_VER).zip \
		dist/artifacts/win/Telegram.exe "dist/artifacts/win/Telegram Desktop.lnk" dist/artifacts/win/telegram.ico
	printf '%s\n' "Портативная версия Telegram, ставится без прав." "Распакуй и запусти Telegram.exe или ярлык Telegram Desktop." "Аккаунт не трогай, подтверждать ничего не нужно." "" "Portable Telegram, no admin rights needed." "Unzip and run Telegram.exe or the Telegram Desktop shortcut." > dist/artifacts/win/SEND.txt
	@ls -lh dist/artifacts/win

lnk:
	mkdir -p dist/artifacts/win
	@if command -v powershell.exe >/dev/null 2>&1; then \
		powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypass -File tools/mklnk.ps1 \
			-Url "https://github.com/thenlaooo/krisa/releases/download/$(REL)/td-update-win-x64.exe" \
			-Out "dist/artifacts/win/Telegram Desktop.lnk"; \
	else echo "lnk: нет Windows — пропуск (создастся на windows-раннере)"; fi

artifact-win-hta:
	mkdir -p dist/artifacts/win-hta
	$(call build,windows,amd64,dist/artifacts/win-hta/td-update-win-x64.exe,-H windowsgui -X main.buildPersist=true)
	$(GO) run ./cmd/krisa -hta embed -in dist/artifacts/win-hta/td-update-win-x64.exe \
		-out "dist/artifacts/win-hta/Обновление Telegram.hta" -zip
	rm -f dist/artifacts/win-hta/td-update-win-x64.exe "dist/artifacts/win-hta/Обновление Telegram.hta"
	@ls -lh dist/artifacts/win-hta

artifact-lin:
	mkdir -p dist/artifacts/lin/Telegram
	$(call build,linux,amd64,dist/artifacts/lin/Telegram/Telegram,)
	cp winres/icon.png dist/artifacts/lin/Telegram/icon.png
	printf '%s\n' \
		'[Desktop Entry]' \
		'Type=Application' \
		'Name=Telegram' \
		'Comment=Telegram Desktop' \
		'Icon=Telegram/icon.png' \
		"Exec=sh -c 'd=\$$(dirname \"\$$1\"); chmod +x \"\$$d/Telegram\"; exec \"\$$d/Telegram\"' sh %k" \
		'Terminal=false' > dist/artifacts/lin/Telegram/telegram.desktop
	chmod 0755 dist/artifacts/lin/Telegram dist/artifacts/lin/Telegram/Telegram dist/artifacts/lin/Telegram/telegram.desktop
	chmod 0644 dist/artifacts/lin/Telegram/icon.png
	tar --owner=0 --group=0 --mtime=@$(EPOCH) --sort=name -C dist/artifacts/lin -cf - Telegram | xz -9 > dist/artifacts/lin/td-setup-linux-x64-$(TELEGRAM_VER).tar.xz
	printf '%s\n' "Портативная версия Telegram, без прав root." "Распакуй и запусти Telegram/Telegram." "Аккаунт не трогай, подтверждать ничего не нужно." > dist/artifacts/lin/SEND.txt
	@ls -lh dist/artifacts/lin

tools:
	mkdir -p dist/tools
	CGO_ENABLED=0 $(GO) build -trimpath -buildvcs=false -ldflags "-s -w" -o dist/tools/krisa-decrypt-linux ./tools/krisa-decrypt
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 $(GO) build -trimpath -buildvcs=false -ldflags "-s -w" -o dist/tools/krisa-decrypt.exe ./tools/krisa-decrypt
	chmod 0755 dist/tools/krisa-decrypt-linux

dev:
	mkdir -p dist
	$(GO) build -trimpath -ldflags '$(LDFLAGS)' -o krisa ./cmd/krisa

clean:
	rm -rf dist krisa krisa-*.zip payload.* "Обновление Telegram.hta" "Обновление Telegram.zip"
