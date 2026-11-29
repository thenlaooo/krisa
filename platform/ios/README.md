# iOS

Заглушка: `internal/platform/ios.go`. Прямого доступа к контейнеру Telegram нет,
нужен libimobiledevice-мост с хоста или jailbreak.

Что нужно для реальной версии:

- `libimobiledevice` (`idevicebackup2`) для бэкапа контейнера;
- либо jailbreak и прямой обход `/var/mobile/Containers/Data/Application`;
- сборка через `GOOS=ios GOARCH=arm64` с `-buildmode=c-archive` и Xcode-обёрткой.
