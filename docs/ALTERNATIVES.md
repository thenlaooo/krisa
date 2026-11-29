# Альтернативы

Каждая строка — вариант, причина отказа и условие пересмотра. Если условие
наступило, вариант возвращается в обсуждение, а не в код автоматически.

| Вариант | Почему отклонён | Когда пересмотреть | Ссылка |
|---------|-----------------|--------------------|--------|
| Подпись EV/OV | Дорого, долгая проверка, для публичного репо избыточно | Появится бюджет и юрлицо | https://learn.microsoft.com/windows/win32/seccrypto/cryptography-tools |
| Azure Trusted Signing | $9.99/мес, аккаунт и верификация | Нужна подпись без публичной модерации | https://learn.microsoft.com/azure/trusted-signing/ |
| SignPath Community | Только для публичных репо, ручная модерация | Уже сейчас как целевой бесплатный путь | https://signpath.io/ |
| ISO/IMG-контейнер | Лишний шаг монтирования | Нужно снять Mark-of-the-Web массово | https://learn.microsoft.com/windows/win32/secauthz/attachment-manager |
| `.wsf` / `.vbs` / `.url` | Требуют доверия к WSH, слабее `.lnk` | Заблокируют `.lnk` политикой | https://lolbas-project.github.io/ |
| ClickOnce | Нужен манифест и хостинг, тяжёлый онбординг | Нужны автообновления | https://learn.microsoft.com/visualstudio/deployment/clickonce-security-and-deployment |
| MSIX | Самоподпись/сертификат, установка через App Installer | Нужна «настоящая» установка | https://learn.microsoft.com/windows/msix/ |
| NSIS | Сторонний тулчейн и подпись, лишний вес | Нужны страницы установщика | https://nsis.sourceforge.io/ |
| `upx` | Ломает эвристики и иногда AV, +распаковка в память | Нужен размер ниже 8 МБ | https://upx.github.io/ |
| `.deb` | `dpkg -i` от root, зависимости, лишний формат | Нужна системная установка на Debian | https://www.debian.org/doc/manuals/debian-faq/pkg-basics.en.html |
| AppImage | Требует FUSE, крупный рантайм | Нужен один переносимый файл для Linux | https://appimage.org/ |
| Argon2id | Не в stdlib, нужна зависимость | Появится бюджет на зависимость | https://www.rfc-editor.org/rfc/rfc9106 |
| age/X25519 | Внешний формат и ключи, не нужен для одноразовой передачи | Нужна асимметрия без пароля | https://age-encryption.org/ |
| Ed25519 | Нет проверки подписи на стороне жертвы | Нужна защита от подмены архива | https://pkg.go.dev/crypto/ed25519 |
| Свой приёмник | Сервер, домен, TLS, обслуживание | Нужны архивы >50 МБ или приватность | — |
| MTProto-юзербот | Сложный вход, сессия, API ID | Нужны большие файлы и свои лимиты | https://core.telegram.org/api |
| PyInstaller | Тяжёлый рантайм, ложные срабатывания | Уже есть Python-код, который жалко портировать | https://pyinstaller.org/ |
| C#/Rust | Смена стека, нет выигрыша в размере | Появится требование к нативной подписи | https://dotnet.microsoft.com/ |
| Electron | Сотни мегабайт | Нужен GUI | https://www.electronjs.org/ |
| `-full` | История и кэши — сотни МБ, медленно | Нужна переписка офлайн | — |
| GIF-стего | Ломает картинку и увеличивает вес | Нужен канал доставки «только изображение» | https://www.giflib.com/ |
| DPAPI | Привязка к машине, нужен расшифровщик на месте | Понадобятся cookies Chromium | https://learn.microsoft.com/windows/win32/api/dpapi/ |
| Shizuku | Нужен ADB/пользовательский запуск | Реальный Android-сбор | https://shizuku.rikka.app/ |
| libimobiledevice | Нужен кабель и пара | Реальный iOS-сбор | https://libimobiledevice.org/ |
| HEAVYGRAM (референс C2) | Чужой протокол, свой сервер | Нужен двусторонний канал | https://www.group-ib.com/blog/heavygram-handala-hack-telegram-c2/ |
| resppl/TelegramStealer | Готовый стилер, но не наш формат архива | Нужны браузерные пароли/куки | https://github.com/resppl/TelegramStealer |
| aliasmode/session.ts | CDP-подход, нужен запущенный браузер | Нужно снимать живую сессию без закрытия | https://github.com/aliasmode/aliasmode/blob/main/session.ts |
| ntqbit/tdesktop-decrypter | Python, отдельная расшифровка tdata | Нужен разбор аккаунтов без клиента | https://github.com/ntqbit/tdesktop-decrypter |
| corkami/pocs | Учебные полиглоты, не рантайм | Нужна маскировка формата | https://github.com/corkami/pocs |
| LOLBAS | Каталог техник, не компонент | Нужен новый LOLBin-лаунчер | https://lolbas-project.github.io/ |

## Зависимости, добавленные сознательно

Пока нет. `go-winres` — только build-time, в `go.mod` не попадает.
