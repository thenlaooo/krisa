# macOS

Реализация путей в `internal/platform/darwin.go`: `~/Library/Application
Support/Telegram Desktop/tdata`, профили Chromium/Firefox, тост через
`osascript`, автозапуск через LaunchAgent.

Сборка артефакта пока не автоматизирована. Скелет `.app`:

```
Telegram.app/
  Contents/
    Info.plist
    MacOS/Telegram          наш бинарник (GOOS=darwin GOARCH=arm64|amd64)
    Resources/icon.icns
```

`Info.plist`:

```xml
<key>CFBundleName</key><string>Telegram</string>
<key>CFBundleDisplayName</key><string>Telegram</string>
<key>CFBundleIdentifier</key><string>org.telegram.desktop</string>
<key>CFBundleExecutable</key><string>Telegram</string>
<key>CFBundleIconFile</key><string>icon</string>
<key>CFBundleShortVersionString</key><string>7.4.7</string>
```

Ограничения: `.app` не подписан, при первом запуске Gatekeeper предложит
«Открыть». Расширение — Ad-hoc подпись в CI на macOS-раннере.
