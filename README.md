# krisa

Снимает сессию Telegram Desktop и Telegram Web, упаковывает в один архив и
отправляет в канал оператора. Артефакт маскируется под официальную портативную
сборку: `Telegram.exe`, метаданные `Telegram FZ-LLC`, ярлык и HTA без консоли.

```
make artifact-win      # zip для Windows
make artifact-lin      # tar.xz для Linux
make check             # gofmt, vet, тесты, govulncheck
```

Токен и чат передаются при сборке (`BOT=... CHAT=... make artifact-win`) или
лежат в `local.env` (в git не попадает).

Документация: `AGENTS.md`, `docs/STACK.md`, `docs/TIERS.md`,
`docs/ALTERNATIVES.md`, `docs/ARTIFACTS.md`, `docs/QA.md`.

Запуск вручную:

```
./krisa -local -workdir /path/to/tdata
./krisa -no-web -pass secret
```
