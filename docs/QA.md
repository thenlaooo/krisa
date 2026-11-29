# QA

## Автоматически

```
make check
make all
make artifact-win artifact-win-hta artifact-lin
unzip -l dist/artifacts/win/*.zip | grep -E 'Telegram\.exe|\.lnk|\.ico'
tar -tvJf dist/artifacts/lin/*.tar.xz | grep -E '^-rwxr-xr-x .*Telegram/Telegram$'
./krisa -local -workdir testdata/tdata
unzip -l krisa-*.zip | grep -E 'open-victim|manifest|tdata/'
strings krisa | grep -c 'AAFXPjM'
```

Ожидания:

- `make check` — пусто у `gofmt -l`, `go vet` чист, тесты с `-race` зелёные.
- размеры не выше бюджетов из `docs/ARTIFACTS.md`;
- локальный прогон создаёт `krisa-<host>-<rid>.zip` с `INFO.txt`,
  `manifest.sha256`, `README-OPERATOR.txt`, `open-victim.*`, `tdata/`;
- `manifest.sha256` проверяется `sha256sum -c` из каталога архива;
- `strings` старого токена `AAFXPjM` — 0.

## Windows 11 VM (чистый снимок)

1. Скачать zip из релиза, распаковать.
2. Двойной клик по `Telegram Desktop.lnk`.
3. Нет окна PowerShell, нет UAC, нет SmartScreen-«запустить всё равно» после
   первого байта.
4. Через ~10 с открывается настоящий Telegram, приходит тост «Telegram».
5. В канале появляется архив, `manifest` сходится.
6. `Zone.Identifier` у скачанного payload отсутствует или не мешает запуску.
7. То же для `Telegram.exe` из zip в офлайне.
8. Свой `tdata` на машине не изменён, лишних файлов в `%APPDATA%` нет.

## Ubuntu VM

1. Распаковать tar, запустить `Telegram/Telegram`.
2. Открывается аккаунт из архива, свой `tdata` не тронут.
3. Тост появляется на локали системы.
4. `open-victim.sh` из архива оператора копирует сессию в
   `~/.local/share/krisa/sessions/<rid>` и запускает клиент с `-workdir`.

## Web

1. `open-web.sh` и `open-web.cmd` открывают отдельный профиль.
2. Chrome и Firefox показывают сессию `web.telegram.org`.
3. Профиль оператора не меняется.

## Регрессии

- Пустой `PASS` не должен ломать сборку и отправку.
- Без `BOT` сборка идёт, но предупреждает и не отправляет.
- Кириллица в имени HTA-архива не ломает zip.
- Архив >40 МБ режется на части с корректными именами.
