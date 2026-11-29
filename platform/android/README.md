# Android

Заглушка: `internal/platform/android.go` возвращает пути
`/sdcard/Android/data/org.telegram.messenger/files`, но сборка под `GOOS=android`
не выпускается.

Что нужно для реальной версии:

- `gomobile bind` или `c-shared` + тонкая Java-обёртка;
- чтение `/data/data/org.telegram.messenger/files` (доступ ограничен, нужен
  Shizuku/root);
- web-хранилища недоступны без root;
- эксфил — тот же Bot API.

Сборка: `GOOS=android GOARCH=arm64 CGO_ENABLED=1 go build -buildmode=c-shared`.
