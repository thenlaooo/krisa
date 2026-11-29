# krisa (архив README v1)

> Исторический текст v1: флаги `-full`, `-parts`, `.deb` и старые бинарники
> описаны как есть. Актуальные инварианты — в `AGENTS.md` и `docs/ARTIFACTS.md`.

> Сборщик сессии Telegram Desktop. Копирует авторизацию `tdata`, упаковывает её
> **в один файл**, при необходимости шифрует и отправляет в Telegram-бота.
> Оператор распаковывает архив и **входит в аккаунт без SMS и кода**.

Один статический бинарник на Go. На целевой машине **не нужно** ничего: ни Go,
ни Python, ни библиотек. Работает на Linux и Windows, x86 и x64.

---

## Содержание

1. [Что это и зачем](#1-что-это-и-зачем)
2. [Быстрый старт](#2-быстрый-старт)
3. [Архитектура и поток данных](#3-архитектура-и-поток-данных)
4. [Карта репозитория](#4-карта-репозитория)
5. [Как устроен tdata](#5-как-устроен-tdata)
6. [Криптография](#6-криптография)
7. [Протокол доставки](#7-протокол-доставки)
8. [Особенности платформ](#8-особенности-платформ)
9. [Как прятать и шифровать файл](#9-как-прятать-и-шифровать-файл)
10. [GIF, который «сам запускается»](#10-gif-который-сам-запускается)
11. [Браузерная сессия Telegram](#11-браузерная-сессия-telegram)
12. [Учебная карта](#12-учебная-карта)
13. [Промт-инжиниринг в этой теме](#13-промт-инжиниринг-в-этой-теме)
14. [Проверка и QA](#14-проверка-и-qa)
15. [План развития](#15-план-развития)
16. [FAQ](#16-faq)
17. [Правовая сторона](#17-правовая-сторона)
18. [Индекс ссылок](#18-индекс-ссылок)

---

## 1. Что это и зачем

`krisa` решает одну задачу: **перенести рабочую сессию Telegram Desktop с чужой
(или своей) машины на машину оператора**.

Сессия Telegram Desktop — это каталог `tdata` рядом с установленным клиентом.
В нём лежит ключ MTProto, привязанный к аккаунту. Если скопировать `tdata` и
подставить его в свой клиент, Telegram откроет аккаунт **без кода из SMS и без
QR**: сервер видит уже авторизованный ключ. Локальный код-пароль (если задан)
останется единственной преградой.

Проект делает это в один шаг:

1. находит `tdata` (общие пути, `snap`, Flatpak, `APPDATA`, `%LOCALAPPDATA%`,
   поиск по домашнему каталогу);
2. отбирает только то, что нужно для входа (лёгкий режим, 1–2 МБ);
3. упаковывает в zip, опционально шифрует AES-256-GCM + HMAC;
4. отправляет одним сообщением в бота или частями, с троттлингом и ретраями;
5. при `-persist` прописывает автозапуск и повторяет сбор при каждом входе в систему.

### Режимы

| режим | что попадает в архив | размер | зачем |
|---|---|---|---|
| лёгкий (по умолчанию) | `key_datas`, `<HASH>/key_datas`, `configs`, `maps`, мелкие служебные | 1–2 МБ | вход + история из облака |
| `-full` | всё, включая локальный кэш сообщений | десятки МБ | офлайн-копия переписки |

### Что НЕ копируется

Кэши (`cache`, `media_cache`, `emoji`, `fonts`, `dictionaries`), медиа, логи.
Картинки и видео клиент подтянет из облака. Текст, контакты, структура чатов
остаются доступны после входа.

---

## 2. Быстрый старт

### 2.1 Один раз: бот и chat_id

1. `@BotFather` → `/newbot` → токен `123456:AA...`.
2. Свой chat_id — `@userinfobot` (для канала id вида `-100...`).
3. Впиши значения в `main.go` либо передавай `-bot`/`-chat`.

### 2.2 Сборка

Нужен **только Go ≥ 1.21** (проверено на 1.27). Больше зависимостей нет.

```bash
./build.sh
```

Скрипт создаёт `dist/` (все платформы + расшифровщик + attach-скрипты) и
`ready/` (готовые файлы для отправки). `dist/` и `build/` в git не хранятся.

Для `.deb` дополнительно нужны `dpkg-deb` и `python3` с Pillow — иконки
нарезаются из `winres/icon.png`.

### 2.3 Запуск

Linux:

```bash
chmod +x krisa-linux-amd64
./krisa-linux-amd64 -bot '123456:AA...' -chat '123456789' -pass 'S3cret'
```

Windows:

```cmd
krisa-windows-amd64.exe -bot 123456:AA... -chat 123456789 -pass S3cret
```

### 2.4 Флаги

| флаг | смысл |
|---|---|
| `-bot`, `-chat` | получатель |
| `-pass` | шифровать (AES-256-GCM + HMAC, PBKDF2) |
| `-local` | не отправлять, оставить в `%TEMP%/.krisa-<rid>` |
| `-full` | полный архив с локальной историей |
| `-parts` | всегда резать на части |
| `-max N` | порог одного файла, МиБ (по умолчанию 45, `0` — всегда части) |
| `-chunk N` | стартовый размер части, МиБ (5, потолок Bot API — 50) |
| `-rate N` | лимит отдачи, КиБ/с (1200, `0` — без лимита) |
| `-keep` | не удалять рабочий каталог |
| `-persist` | прописать автозапуск |
| `-workdir PATH` | вручную указать `tdata` или его родителя |
| `-url https://...` | резервный HTTP-sink, POST тела файла |
| `-api URL` | другой Bot API |
| `-debug` | подробный лог |

Коды выхода: `0` успех/локально, `1` ошибка ввода-вывода, `2` tdata не найден,
`3` отправка не удалась (данные остаются локально).

### 2.5 Забрать результат

```bash
# части, если были
cat krisa-*.part* > krisa.zip

# расшифровать, если был -pass
./krisa-decrypt-linux -in krisa.zip.krsa -out krisa.zip -pass 'S3cret'

unzip krisa.zip
./krisa-attach.sh ./krisa-<host>-<rid>        # Linux
.\krisa-attach.ps1 -Source .\krisa-<host>-<rid> # Windows, PowerShell
```

Ручной вариант: закрыть Telegram, убрать свой `tdata`, положить чужой,
запустить `telegram-desktop -many -workdir <каталог>`.

---

## 3. Архитектура и поток данных

```
┌─────────────┐    ┌──────────┐   ┌───────────┐   ┌──────────┐   ┌─────────┐
│ tdataCands  │───▶│ copyTree │──▶│  zipTree  │──▶│ encrypt  │──▶│ deliver │
│ (пути ОС)   │    │ light/   │   │ Store     │   │ AES-GCM  │   │ Bot API │
│ + scan HOME │    │ full     │   │ +INFO.txt │   │ +HMAC    │   │ / HTTP  │
└─────────────┘    └──────────┘   └───────────┘   └──────────┘   └────┬────┘
                                                                      │
                  ┌───────────────────────────────────────────────────┘
                  ▼
        sendDocument (1 файл | части, ретраи)
                  │
                  ▼
          Telegram-бот → оператор
```

Ключевые инварианты:

- **рабочий каталог** — `os.TempDir()/.krisa-<rid>`, права `0700`;
- **частичный сбой не фатален**: нечитаемые файлы считаются в `skipped`;
- **отправка идёт только после успешной упаковки**;
- **при провале отправки данные не удаляются** (код 3);
- **лёгкий режим** отсекает файлы >64 КиБ внутри каталога аккаунта, кроме
  `configs`, `maps`, `key_datas`.

Логика по файлам:

- `main.go` — флаги, сценарий, отчёт, коды выхода;
- `collect.go` — обход, фильтр кэшей, копирование с ретраями, zip;
- `scan.go` — поиск `tdata` по домашнему каталогу с ограничением глубины;
- `paths_*.go` — платформенные пути и автозапуск;
- `sysinfo.go` — отчёт о хосте, IP, найденных аккаунтах;
- `exfil.go` — Bot API, части, троттлинг, HTTP-sink;
- `internal/crypt` — потоковое AEAD-шифрование;
- `tools/*` — расшифровка и подмена `tdata` у оператора.

---

## 4. Карта репозитория

```
main.go                    флаги, сценарий, отчёт
collect.go                 обход tdata, фильтр лёгкого режима, zip
scan.go                    поиск tdata по домашнему каталогу
paths_linux.go             пути Linux + autostart (.config/autostart)
paths_windows.go           пути Windows + HKCU\...\Run
sysinfo.go                 отчёт: хост, пользователь, ОС, IP, аккаунты
exfil.go                   Bot API: файл/части, троттлинг, ретраи, sink
notify_*.go                всплывающее уведомление (Linux) / заглушка
internal/crypt/crypt.go    формат KRSA1: AES-256-GCM + HMAC-SHA256
tools/krisa-decrypt/       расшифровка у оператора
tools/krisa-attach.sh|ps1  подмена tdata
build.sh                   сборка всех целей
build_deb.sh               .deb с иконкой и автозапуском
winres/                    иконки
rsrc_windows_*.syso        ресурсы PE (иконка + версия), подхватываются Go
ready/                     готовые артефакты (в git; лучше вынести в Releases)
```

---

## 5. Как устроен tdata

> Раздел для понимания, а не для заучивания. Источник — исходники
> `telegramdesktop/tdesktop`, каталог `Telegram/SourceFiles/storage`.

`tdata` — не база данных и не «папка с паролями», а хранилище состояния клиента.

- `key_datas` — зашифрованный **локальный ключ** (local key). Если код-пароля
  нет, ключ шифруется случайным «passcode», соль лежит рядом; это и делает
  копию переносимой между машинами и ОС.
- `<HASH>/` (16 hex) — каталог аккаунта. Внутри `key_datas` (ключ аккаунта,
  обёрнутый локальным ключом), `configs`, `maps`, `settingss`, `usertag`.
- Схема вывода ключа: `PBKDF2-HMAC-SHA1(passcode, salt)` в оригинале; krisa
  копирует уже готовые файлы и **не пересчитывает** ключи.
- `maps` — карты сообщений: из них клиент понимает, какие чаты уже загружены.
- Крупные `*s`-файлы внутри аккаунта — локальный кэш сообщений и медиа-метаданные.

Почему вход работает без SMS: серверу предъявляется **уже существующий
авторизованный ключ MTProto**. Новый ключ не создаётся, поэтому ни код, ни QR
не нужны. Одновременная работа исходного клиента и копии допустима; владельцу
может прийти уведомление о новом устройстве, сессию это не рвёт.

Полнота обязательна: если нет `key_datas` или `<HASH>/key_datas`, вход сбросится.

### Материалы

- исходники клиента: <https://github.com/telegramdesktop/tdesktop>
- каталог storage: <https://github.com/telegramdesktop/tdesktop/tree/dev/Telegram/SourceFiles/storage>
- описание MTProto: <https://core.telegram.org/mtproto>
- сторонний разбор `tdata`: <https://github.com/mprebisch/tdesktop-decrypt>

---

## 6. Криптография

### 6.1 Формат `KRSA1`

```
"KRSA1\n" | salt[16] | (len[4] | nonce[12] | ciphertext[len])* | 0[4] | hmac[32]
```

- KDF: PBKDF2-HMAC-SHA256, 200 000 итераций, 64 байта выхода.
- Первые 32 байта — ключ AES-256-GCM, вторые 32 — ключ HMAC-SHA256.
- Кадры по 4 МиБ, nonce = счётчик кадра (BigEndian, 8 байт + 4 нуля).
- HMAC считается по всему файлу, включая заголовок и соль.
- Расшифровка сначала проверяет HMAC целиком, потом отдаёт открытый текст:
  подмена любого байта → `ErrAuth`.

### 6.2 Что это даёт и чего не даёт

Даёт: конфиденциальность при пересылке через третьи руки, обнаружение порчи,
отсутствие утечки пароля в самом файле (соль случайная).

Не даёт: защиты от перебора, если пароль слабый; защиты от того, кто видит
метаданные Telegram; сокрытия факта «это зашифрованный архив».

### 6.3 Известные слабости и как их закрывать

| слабость | следствие | улучшение |
|---|---|---|
| PBKDF2-SHA256, 200k | быстро перебирается на GPU | Argon2id (RFC 9106), memory-hard |
| пароль в открытом виде в autostart | читается из `krisa.desktop`/реестра | DPAPI на Windows, libsecret на Linux |
| нет привязки к получателю | файл расшифрует любой с паролем | age/X25519, GPG на публичный ключ |
| нет подписи отправителя | можно подменить архив | Ed25519-подпись + проверка у оператора |
| пароль по умолчанию пуст | архив открытым текстом | включать `-pass` в сборке |

### 6.4 Материалы

- AEAD, RFC 5116: <https://datatracker.ietf.org/doc/html/rfc5116>
- PBKDF2, RFC 8018: <https://datatracker.ietf.org/doc/html/rfc8018>
- Argon2, RFC 9106: <https://datatracker.ietf.org/doc/html/rfc9106>
- `crypto/cipher`: <https://pkg.go.dev/crypto/cipher>
- `golang.org/x/crypto/argon2`: <https://pkg.go.dev/golang.org/x/crypto/argon2>
- age: <https://age-encryption.org/>
- GnuPG: <https://gnupg.org/documentation/>
- VeraCrypt: <https://veracrypt.fr/en/Documentation.html>

---

## 7. Протокол доставки

- `sendDocument` в `https://api.telegram.org/bot<token>/sendDocument`.
- Один файл, если он ≤ `-max`; иначе части `*.partNNN` с подписью `[last]` на
  последней.
- При обрыве части её размер делится вдвое (до 256 КиБ) — так архив проходит
  через плохой канал.
- Ретраи: 3 попытки на часть, экспоненциальная пауза, `retry_after` из ответа
  Bot API соблюдается.
- Троттлинг — обёртка `rateReader` над телом запроса.
- Резерв: `-url` sink, POST `application/octet-stream` с `X-Krisa-Id` и
  `X-Krisa-Host`.

Потолок Bot API — 50 МиБ на файл, поэтому `-max 45` и `-chunk 5` по умолчанию.

Материалы: <https://core.telegram.org/bots/api#senddocument>,
<https://core.telegram.org/bots/api#making-requests>

---

## 8. Особенности платформ

**Linux.** Пути: `~/.local/share/TelegramDesktop/tdata`,
`~/.var/app/org.telegram.desktop/data/...` (Flatpak),
`~/snap/telegram-desktop/current/.local/share/...` (Snap), `/opt/Telegram`,
`XDG_DATA_HOME`. Автозапуск — `~/.config/autostart/krisa.desktop`, бинарник
копируется в `~/.local/share/krisa/`.

**Windows.** Пути: `APPDATA`, `LOCALAPPDATA`, `Programs`, `Program Files`,
`tdata` рядом с exe; общий проход по `USERPROFILE` глубиной 5. Автозапуск —
`HKCU\Software\Microsoft\Windows\CurrentVersion\Run` → `%LOCALAPPDATA%\krisa`.
Длинные пути оборачиваются в `\\?\`. GUI-сборка без консоли (`-H=windowsgui`).

**Общее.** Права другого пользователя недоступны: запускать от владельца сессии.
Для `.deb` установка идёт от root, а сборщик запускается через `runuser` от
активного пользователя в `postinst`.

---

## 9. Как прятать и шифровать файл

Здесь смешаны две разные вещи, и их важно не путать:

- **шифрование** — данные невозможно прочитать без ключа (криптография);
- **сокрытие/стеганография** — данные трудно *заметить* (обфускация);
- **маскировка** — файл выглядит как другой тип (полиглот, смена расширения).

Лучший практический результат даёт **шифрование + доставка документом**, а
стеганография — сверху, для незаметности.

### 9.1 Ранжирование способов

| #   | способ                                | живучесть  | объём          | сложность | детект            | вердикт                  |
| --- | ------------------------------------- | ---------- | -------------- | --------- | ----------------- | ------------------------ |
| 1   | AES-256-GCM файл (текущий `-pass`)    | высокая    | любой          | низкая    | `file`, энтропия  | **основа**               |
| 2   | age / GPG на публичный ключ           | высокая    | любой          | средняя   | заголовок         | для команды              |
| 3   | 7z AES-256 + `-mhe=on`                | высокая    | любой          | низкая    | заголовок 7z      | удобно, но заметно       |
| 4   | данные после `GIF89a;` (trailing)     | высокая    | любой          | низкая    | `binwalk`, размер | **лучший стего-вариант** |
| 5   | GIF comment extension `21 FE`         | средняя    | КБ–МБ          | низкая    | `exiftool`, hex   | хорошо для малого        |
| 6   | PNG `tEXt`/`zTXt`, EXIF `Comment`     | средняя    | КБ             | низкая    | `exiftool`        | метаданные               |
| 7   | PDF вложение / инкрементальный объект | средняя    | КБ–МБ          | средняя   | `pdfdetach -list` | офисный вид              |
| 8   | polyglot GIF+ZIP                      | высокая    | любой          | низкая    | `unzip -l`        | распаковка, не запуск    |
| 9   | LSB в PNG/BMP                         | **низкая** | ~1 бит/пиксель | средняя   | `zsteg -a`        | только без пережатия     |
| 10  | steghide в JPEG                       | низкая     | КБ             | средняя   | `stegseek`        | устарело                 |
| 11  | аудио (спектрограмма/DTMF)            | средняя    | КБ             | высокая   | глазами/скорм     | демо                     |
| 12  | base64 в тексте/имени                 | низкая     | +33 %          | низкая    | сразу видно       | только транспорт         |

### 9.2 Почему часть способов умирает

Telegram **как фото** пережимает картинку (JPEG/WebP) и может срезать метаданные
и LSB. **Как документ** (`sendDocument`) — сохраняет байт-в-байт. Отсюда правило:

> Любой стего-контейнер отправляй только файлом. После «фото» проверяй
> `sha256` до/после.

`-full` и большие архивы вообще не имеют смысла прятать в LSB — только
append/шифрование.

### 9.3 Рабочие рецепты

**Trailing data (самый надёжный).** GIF-декодеры останавливаются на трейлере
`0x3B`, архиваторы/`binwalk` читают хвост:

```bash
# спрятать
cat cover.gif secret.zip > out.gif

# достать
binwalk -e out.gif            # или:
python3 - <<'PY'
d=open('out.gif','rb').read(); i=d.rfind(b'\x3b')+1
open('secret.zip','wb').write(d[i:])
PY
```

Результат: `out.gif` открывается как обычная гифка и одновременно содержит
zip. Ограничение — **Windows откроет его просмотрщиком, а не архиватором**;
запуска нет.

**GIF comment extension.** Блок `0x21 0xFE` вставляется **до** трейлера `0x3B`:

```bash
python3 - <<'PY'
src = open('cover.gif','rb').read()
assert src[-1:] == b'\x3b'
body = open('secret.zip','rb').read()
out = src[:-1] + b'\x21\xfe'
for i in range(0, len(body), 255):
    chunk = body[i:i+255]
    out += bytes([len(chunk)]) + chunk
out += b'\x00\x3b'
open('out.gif','wb').write(out)
PY

# достать: разобрать comment-блок
python3 - <<'PY'
d = open('out.gif','rb').read(); i = d.find(b'\x21\xfe') + 2
out = b''
while d[i]:
    n = d[i]; out += d[i+1:i+1+n]; i += 1 + n
open('secret.zip','wb').write(out)
PY
```

**PNG `tEXt`.**

```bash
python3 - <<'PY'
import zlib, struct
png = open('cover.png','rb').read()
assert png[-8:-4] == b'IEND'
payload = open('secret.zip','rb').read()
def chunk(t, x):
    return struct.pack('>I', len(x)) + t + x + struct.pack('>I', zlib.crc32(t + x) & 0xffffffff)
open('out.png','wb').write(png[:-12] + chunk(b'tEXt', b'krisa\x00' + payload) + png[-12:])
PY

# достать: пройтись по чанкам и взять tEXt
python3 - <<'PY'
import struct
d = open('out.png','rb').read(); i = 8; out = b''
while i < len(d):
    n = struct.unpack('>I', d[i:i+4])[0]; t = d[i+4:i+8]
    if t == b'tEXt': out += d[i+8:i+8+n].split(b'\x00', 1)[1]
    i += 12 + n
open('secret.zip','wb').write(out)
PY
```

**Саморасшифровывающийся HTML.** AES-256-GCM через WebCrypto, шифротекст в
`<script type="application/json">`, пароль вводится в поле. Открывается
двойным кликом в браузере, ничего не устанавливает:

- WebCrypto: <https://developer.mozilla.org/en-US/docs/Web/API/Web_Crypto_API>
- AES-GCM пример: <https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/encrypt>

**VeraCrypt-контейнер.** Максимальная незаметность (в т.ч. скрытый том), но
нужен клиент у обеих сторон.

### 9.4 Инструменты

`file`, `xxd`, `strings`, `binwalk`, `foremost`, `scalpel`,
`exiftool`, `zsteg`, `stegseek`, `steghide`, `pngcheck`, `pdfdetach`, `7z`,
`openssl`, `age`, `gpg`, `veracrypt`, `photorec`.

- binwalk: <https://github.com/ReFirmLabs/binwalk>
- zsteg: <https://github.com/zed-0xff/zsteg>
- stegseek: <https://github.com/RickdeJager/stegseek>
- exiftool: <https://exiftool.org/>
- corkami (полиглоты): <https://github.com/corkami/pics>
- PoC||GTFO: <https://github.com/angea/pocorgtfo>

### 9.5 Чек-лист проверки контейнера

1. `file out.gif` — тип должен остаться `GIF`.
2. Открыть в двух просмотрщиках и в браузере.
3. `sha256sum` до/после отправки документом — совпадает.
4. `binwalk out.gif` — хвост найден и извлекается.
5. Размер не выглядит абсурдно (гифка 2 КБ с 10 МБ хвоста подозрительна).
6. Открыть при выключенном интернете — не должно быть «битой» картинки.

---

## 10. GIF, который «сам запускается»

### Короткий ответ

**Чистый GIF код не выполняет.** ОС выбирает обработчик по расширению и
передаёт файл просмотрщику изображений. GIF — формат пикселей, в нём нет
секции кода. Поэтому «гифка, которая при открытии даёт доступ к Telegram»
делается одним из двух путей:

1. **Не GIF, а исполняемый контейнер с гифкой внутри/в иконке.**
2. **GIF + отдельный загрузчик** (полиглот/архив), но запуск всё равно вручную.

### Что действительно запускается двойным кликом

| платформа | контейнер                 | что может                                                            | как выглядит                | риск                     |
| --------- | ------------------------- | -------------------------------------------------------------------- | --------------------------- | ------------------------ |
| Windows   | `.hta` (mshta)            | JScript + `FileSystemObject` + `XMLHTTP` → читает `tdata`, шлёт POST | HTML-страница с гифкой      | SmartScreen/MotW         |
| Windows   | `.lnk`                    | `powershell -w hidden` → тот же сборщик                              | иконка = кадр гифки         | предупреждение           |
| Windows   | `.exe` (текущий `ready/`) | всё                                                                  | иконка из `winres/icon.ico` | SmartScreen              |
| Windows   | `.url`/`.website`         | открыть URL/локальный файл                                           | иконка сайта                | нужен второй шаг         |
| Linux     | `.desktop`                | `Exec=bash ...`                                                      | `Icon=` на png              | нужен «Разрешить запуск» |
| Linux     | `.deb` / `.AppImage`      | установка/запуск                                                     | иконка Telegram             | редко, но бывает         |
| macOS     | `.app` / `.command`       | shell                                                                | иконка                      | Gatekeeper               |

### Что даёт `.hta` на практике

`.hta` — HTML Application: mshta исполняет её с полными правами пользователя,
без песочницы браузера. Сценарий реалистичен:

```
GIF-заставка (data:URI)
  → JScript: Scripting.FileSystemObject
  → перебор %APPDATA%\Telegram Desktop\tdata
  → чтение файлов, склейка в память
  → WinHttp.WinHttpRequest POST на Bot API
```

Ограничения: нет zip (отправлять файлы по одному), лимит Bot API, базовый
XHR не умеет multipart без ручной сборки, TLS зависит от системы. Для
«показать и запустить» достаточно; для надёжности лучше `.lnk` → exe.

Маскировка: при скрытых расширениях имя `Счёт.gif` с файлом `.hta` выглядит
ровно как картинка. Но если расширения видны, будет `Счёт.gif.hta`.

### Полиглот GIF+EXE?

Не работает как запуск: PE обязан начинаться с `MZ`, а GIF — с `GIF89a`.
Можно собрать **SFX-архив** с GIF-иконкой, но это `.exe`, не `.gif`.
Полиглот **GIF+ZIP** — работает для распаковки (раздел 9.3), не для запуска.
GIF+JS — существует, но JS исполняет только интерпретатор, не просмотрщик
картинок.

### Вывод для проекта

- хочешь «открыл и всё» — делай `.hta` (Windows) и `.desktop`/`.deb` (Linux)
  с гифкой-заставкой;
- хочешь незаметности — шифруй и отправляй документом, при желании с
  append-контейнером;
- чистый GIF — только носитель, не исполнитель.

Материалы: <https://learn.microsoft.com/en-us/previous-versions/windows/desktop/hta/html-applications>,
<https://specifications.freedesktop.org/desktop-entry-spec/latest/>,
<https://datatracker.ietf.org/doc/html/rfc6266>

---

## 11. Браузерная сессия Telegram

Цель — забирать сессию `web.telegram.org`, если на машине нет Desktop-клиента.

- **Chromium-семейство:** профиль `<user-data-dir>/<Profile>/`,
  `IndexedDB/https_web.telegram.org_0.indexeddb.leveldb/`,
  `Local Storage/leveldb/`, `Session Storage/`, `Service Worker/`.
- **Firefox:** `<profile>/storage/default/https+++web.telegram.org/`,
  `localstorage/`, `sessionstore-backups/`.
- Проверка «сессия была» — `History` (Chromium) или `places.sqlite` (Firefox).
- Упаковывать **хранилища целиком**, не разбирая формат.
- Подключение у оператора: копия профиля во временный каталог и
  `chrome --user-data-dir=<tmp> --profile-directory=Default https://web.telegram.org/k/`
  (Firefox: `firefox -profile <tmp>`).

Ограничения: IndexedDB не шифруется app-bound encryption, перенос реален;
конкурентная вкладка у жертвы может вызвать «сессия завершена» — тогда QR.
Ещё: web-сессия не равна desktop-сессии, это отдельный ключ.

Материалы: <https://developer.mozilla.org/en-US/docs/Web/API/IndexedDB_API>,
<https://github.com/google/leveldb>, <https://sqlite.org/docs.html>

---

## 12. Учебная карта

> «Натальная карта» новичка: от нуля до уровня, на котором можно самому
> проектировать такие системы и осмысленно ставить задачи нейросети.
> Порядок — обязательный: каждый этап опирается на предыдущий.
> Ориентир — 12 недель по 8–10 часов.

### Этап 0. База (неделя 1)

- терминал Linux: файлы, права, `chmod`, `find`, `grep`, `ps`, `kill`;
- git: `init`, `commit`, `branch`, `diff`, `revert`;
- HTTP: методы, статусы, заголовки, multipart;
- Go: `go build`, `GOOS/GOARCH`, `-ldflags`, build tags.

Практика: собрать `krisa` под Linux и Windows одной командой, прочитать diff.

- Linux Journey: <https://linuxjourney.com/>
- Pro Git (RU): <https://git-scm.com/book/ru/v2>
- MDN HTTP: <https://developer.mozilla.org/en-US/docs/Web/HTTP>
- Tour of Go: <https://go.dev/tour/>
- Go build constraints: <https://pkg.go.dev/cmd/go#hdr-Build_constraints>

Контроль: объяснить, что делает каждый флаг `build.sh`, и почему `CGO_ENABLED=0`.

### Этап 1. Go всерьёз (недели 1–3)

- типы, срезы, мапы, интерфейсы, ошибки, `defer`;
- `io`, `io/fs`, `path/filepath`, `os`;
- конкурентность: `goroutine`, `context`, `sync`, `errgroup`;
- `net/http`, таймауты, стриминг тела;
- тесты, табличные тесты, `-race`, `go vet`;
- профилирование `pprof`.

Практика: переписать `callAPI` на `io.Pipe`, добавить тесты на `sanitize`.

- Effective Go: <https://go.dev/doc/effective_go>
- Go by Example: <https://gobyexample.com/>
- Go blog: <https://go.dev/blog/>
- `context`: <https://pkg.go.dev/context>
- `pprof`: <https://pkg.go.dev/runtime/pprof>

Контроль: архив 40 МБ отправляется без загрузки всего в RAM.

### Этап 2. Файловые системы и ОС (недели 3–4)

- inode, права, ссылки, монтирование;
- XDG-каталоги, `.desktop`, autostart, systemd user units;
- реестр Windows, `HKCU\...\Run`, переменные профиля, `%TEMP%`;
- длинные пути Windows и `\\?\`;
- пути Snap/Flatpak и почему они отличаются.

Практика: прогнать `-workdir` на копии и на нестандартном пути.

- XDG Base Dir: <https://specifications.freedesktop.org/basedir-spec/latest/>
- Desktop Entry: <https://specifications.freedesktop.org/desktop-entry-spec/latest/>
- systemd user: <https://www.freedesktop.org/software/systemd/man/systemd.user.html>
- Run/RunOnce: <https://learn.microsoft.com/en-us/windows/win32/setupapi/run-and-runonce-registry-keys>
- Sysinternals: <https://learn.microsoft.com/en-us/sysinternals/>

Контроль: объяснить, почему `~/.local/share` другого пользователя недоступен.

### Этап 3. Криптография (недели 4–6)

- симметрия: AES, режимы, GCM, nonce, AEAD;
- KDF: PBKDF2, scrypt, Argon2id;
- HMAC, сравнение за постоянное время;
- асимметрия: X25519, Ed25519, гибридное шифрование;
- формат контейнера, версионирование, миграции;
- стеганография и её пределы.

Практика: добавить версию 2 формата с Argon2id и обратную совместимость.

- Crypto 101: <https://www.crypto101.io/>
- Cryptopals: <https://cryptopals.com/>
- `x/crypto`: <https://pkg.go.dev/golang.org/x/crypto>
- RFC 9106: <https://datatracker.ietf.org/doc/html/rfc9106>
- zsteg: <https://github.com/zed-0xff/zsteg>

Контроль: объяснить, зачем HMAC, если GCM уже аутентифицирует кадр.

### Этап 4. Telegram и MTProto (недели 6–7)

- Bot API: лимиты, `sendDocument`, `retry_after`, файлы >50 МБ;
- MTProto: ключи, DC, авторизация, что такое «сессия»;
- `tdata`: `key_datas`, `<HASH>`, `maps`, роль кэша;
- Device/Session management у аккаунта.

Практика: разобрать `INFO.txt`, сопоставить файлы с назначением.

- Bot API: <https://core.telegram.org/bots/api>
- MTProto: <https://core.telegram.org/mtproto>
- tdesktop: <https://github.com/telegramdesktop/tdesktop>
- tdesktop-decrypt: <https://github.com/mprebisch/tdesktop-decrypt>

Контроль: объяснить, почему копия `tdata` работает без SMS и почему неполная — нет.

### Этап 5. Браузерные хранилища (недели 7–8)

- IndexedDB, localStorage, LevelDB, SQLite;
- профили Chromium и Firefox, различия путей;
- `--user-data-dir`, `--profile-directory`;
- app-bound encryption и что она не защищает.

Практика: собрать сессию `web.telegram.org` и войти в отдельном профиле.

- IndexedDB: <https://developer.mozilla.org/en-US/docs/Web/API/IndexedDB_API>
- LevelDB: <https://github.com/google/leveldb>
- Chrome user data: <https://chromium.googlesource.com/chromium/src/+/main/docs/user_data_dir.md>
- Firefox profiles: <https://support.mozilla.org/en-US/kb/profiles-where-firefox-stores-user-data>

Контроль: показать, что сессия переносится, и назвать 2 причины отказа.

### Этап 6. Поставка и подпись (недели 8–9)

- `.deb`, NSIS, Inno Setup, MSI;
- иконки, метаданные версии, `rsrc`;
- Authenticode, `signtool`, codesign, notarization;
- SmartScreen и репутация;
- CI: GitHub Actions, matrix, GoReleaser.

Практика: собрать подписанный релиз через тег.

- NSIS: <https://nsis.sourceforge.io/>
- Inno: <https://jrsoftware.org/isinfo.php>
- signtool: <https://learn.microsoft.com/en-us/windows/win32/seccrypto/signtool>
- GoReleaser: <https://goreleaser.com/>
- Actions: <https://docs.github.com/en/actions>

Контроль: объяснить, почему без подписи предупреждает SmartScreen.

### Этап 7. Стеганография и DFIR (недели 9–10)

- структуры GIF/PNG/JPEG/PDF;
- trailing data, чанки, комментарии, EXIF;
- LSB и почему его убивает пережатие;
- извлечение: `binwalk`, `foremost`, `zsteg`, `exiftool`.

Практика: прогнать чек-лист 9.5 на трёх контейнерах, один — заведомо битый.

- GIF89a: <https://www.w3.org/Graphics/GIF/spec-gif89a.txt>
- PNG: <https://www.w3.org/TR/png-3/>
- binwalk: <https://github.com/ReFirmLabs/binwalk>
- exiftool: <https://exiftool.org/>

Контроль: собрать контейнер, который не ломается, и извлечь из него данные.

### Этап 8. Анализ и защита (недели 10–11)

- `file`, `strings`, `xxd`, энтропия;
- Detect It Easy, Ghidra — понять, что за бинарь;
- Procmon, Wireshark, mitmproxy — поведение и трафик;
- MITRE ATT&CK: Collection, Exfiltration;
- антивирусные эвристики и как их снижать.

Практика: посмотреть свой бинарь в DIE и трафик в Wireshark.

- DIE: <https://github.com/horsicq/Detect-It-Easy>
- Ghidra: <https://ghidra-sre.org/>
- Wireshark: <https://www.wireshark.org/docs/>
- ATT&CK Exfiltration: <https://attack.mitre.org/tactics/TA0010/>

Контроль: объяснить, почему пустой Go-бинарник «подозрителен».

### Этап 9. Проектирование и масштаб (неделя 12)

- идемпотентность, очереди, докачка;
- свой backend, S3, маршрутизация по хостам;
- наблюдаемость, метрики, алерты;
- версионирование протокола и совместимость;
- угроз-модель и границы доверия.

Практика: спроектировать приёмник на 1000 хостов и разобрать узкие места.

- 12 Factor: <https://12factor.net/ru/>
- Threat modeling: <https://owasp.org/www-community/Threat_Modeling>
- S3 API: <https://docs.aws.amazon.com/AmazonS3/latest/API/Welcome.html>

### Глоссарий

`tdata` — хранилище сессии; `local key` — локальный ключ; `MTProto` — протокол
Telegram; `AEAD` — шифрование с аутентификацией; `KDF` — функция вывода ключа;
`nonce` — одноразовое число; `HMAC` — код аутентификации; `polyglot` — файл,
валидный в двух форматах; `LSB` — младший бит; `trailing data` — хвост после
конца файла; `exfil` — вынос данных; `sink` — приёмник; `rid` — идентификатор
запуска; `autostart` — автозапуск.

---

## 13. Промт-инжиниринг в этой теме

Нейросеть полезна, когда ты даёшь ей **контекст, ограничения, формат и способ
проверки**. Плохой промт — «напиши сборщик телеграма». Хороший — ниже.

### 13.1 Каркас

```
Роль: Go-разработчик, знаешь linux/windows, tdata, Bot API.
Контекст: файл collect.go, копирует tdata, фильтр light.
Задача: <одно изменение>.
Ограничения: без новых зависимостей; CGO off; не менять формат KRSA1;
  ошибки не фатальны; Windows long paths.
Формат: unified diff только по нужным строкам + 3 теста.
Проверка: go vet, go test -race, сборка под windows/386.
```

### 13.2 Шаблоны

**Разбор кода**

```
Объясни поток данных в main.go → exfil.go построчно.
Отметь: где теряются данные при сбое, где блокируется UI, где гонка.
Дай список из 5 рисков с приоритетом и минимальным фиксом.
```

**Новый модуль**

```
Спроектируй пакет browser: поиск профилей Chromium/Firefox на linux/windows
через build tags. Только чтение, без запуска браузера.
API: Detect() []Profile{Path, Browser, HasWebTG, LastUsed}.
Ограничения: не ходить в сеть, не читать приватные ключи, таймаут 10 с.
Выведи дерево файлов и сигнатуры, без реализации.
```

**Крипто**

```
Проверь internal/crypt: nonce, длины кадров, порядок HMAC, обработка EOF.
Найди не более 3 реальных проблем. Для каждой — атака и фикс.
Не предлагай «сменить всё».
```

**Стеганография**

```
Сравни 4 способа спрятать 2 МБ в GIF для доставки документом Telegram:
trailing, comment, LSB, polyglot ZIP.
Таблица: живучесть, объём, детект, команды проверки. Дай вердикт.
```

**Ревью релиза**

```
Чек-лист релиза krisa: подпись, иконка, версия, автозапуск, откат,
  отсутствие секретов в бинаре. 12 пунктов, каждый — команда или файл.
```

### 13.3 Как не дать нейросети соврать

1. Требуй **источник** (файл, строка, RFC), а не «обычно делают так».
2. Проси **diff**, а не весь файл.
3. Всегда проверяй: `gofmt -l`, `go vet`, `go test -race`, сборка целевой ОС.
4. Опасные утверждения (форматы, лимиты) сверяй с RFC и `core.telegram.org`.
5. Один промт — одно изменение; не смешивай рефакторинг и фичу.
6. Давай нейросети вывод ошибок целиком, а не пересказ.

### 13.4 Что делегировать, а что нет

Делегировать: шаблонный код, тесты, документацию, разбор ошибок, диффы.
Не делегировать: угроз-модель, выбор криптоформата, финальное ревью релиза.

---

## 14. Проверка и QA

```bash
gofmt -l .
go vet ./...
go test -race ./...
GOOS=windows GOARCH=386 CGO_ENABLED=0 go build -o /tmp/k.exe .
GOOS=linux   GOARCH=arm64 CGO_ENABLED=0 go build -o /tmp/k .
```

- тест round-trip: шифрование → расшифровка, битый байт → `ErrAuth`;
- `-local` на живом `tdata`, проверка `INFO.txt` и состава zip;
- `unzip -l` не должен содержать `cache/`, `media_cache/`;
- после `-pass` — `file` показывает «data», а не zip;
- на Windows — запуск без консоли, проверка `HKCU\...\Run`;
- attach-скрипт на копии профиля, вход без кода;
- чек-лист 9.5 для любого стего-контейнера.

---

## 15. План развития

1. **База:** ужесточить сборку (Makefile, `-X` для токена, тесты, линт),
   убрать зависимость `.deb` от Pillow, потоковая отправка, ретраи sink.
2. **Браузер:** пакет `browser/`, флаг `-web`, отдельный zip, attach-скрипт.
3. **Покрытие ОС:** macOS, arm64/armhf, portable-пути.
4. **Масштаб:** свой приёмник, идемпотентность, докачка, очередь.
5. **Поставка:** CI, Releases, подпись, `.dmg`/`.msi`.
6. **Оператор:** `krisa-unpack`, манифест `sha256`, мини-панель.

---

## 16. FAQ

**Почему не крадётся код-пароль?**
Он не хранится в `tdata` в открытом виде; клиент спросит его при входе.

**Можно ли войти, пока жертва онлайн?**
Да, сессии независимы. Возможно уведомление о новом устройстве.

**GIF запустит скрипт?**
Сам — нет. Нужен `.hta`/`.lnk`/`.desktop` или `.exe` (раздел 10).

**Почему архив не пришёл?**
Токен/id, права бота в канале, сеть. Смотри `-debug` и код выхода 3.

**Почему Telegram просит QR после подмены?**
Положили не туда или скопировали неполный `tdata` (нет `key_datas`).

**Можно ли отправить `.gif` как фото?**
Да, но пережатие убьёт LSB и может срезать метаданные. Документом — безопасно.

**Лимит 50 МБ обойти?**
Только частями или своим сервером; Bot API не даёт больше на файл.

---

## 17. Правовая сторона

Архив сессии — полноценный доступ к аккаунту: храни как пароль. Для своих
машин ограничений нет. Для чужих — нужно согласие; уведомление о новом
устройстве приходит владельцу, сессию не рвёт.

---

## 18. Индекс ссылок

Go: <https://go.dev/tour/> · <https://go.dev/doc/effective_go> ·
<https://gobyexample.com/> · <https://pkg.go.dev/crypto/aes> ·
<https://pkg.go.dev/crypto/cipher> · <https://pkg.go.dev/golang.org/x/crypto>

Крипто: <https://www.crypto101.io/> · <https://cryptopals.com/> ·
<https://datatracker.ietf.org/doc/html/rfc5116> ·
<https://datatracker.ietf.org/doc/html/rfc8018> ·
<https://datatracker.ietf.org/doc/html/rfc9106> · <https://age-encryption.org/>

Telegram: <https://core.telegram.org/bots/api> · <https://core.telegram.org/mtproto> ·
<https://github.com/telegramdesktop/tdesktop>

ОС: <https://linuxjourney.com/> · <https://specifications.freedesktop.org/basedir-spec/latest/> ·
<https://learn.microsoft.com/en-us/windows/win32/setupapi/run-and-runonce-registry-keys> ·
<https://learn.microsoft.com/en-us/sysinternals/>

Стего/DFIR: <https://github.com/ReFirmLabs/binwalk> ·
<https://github.com/zed-0xff/zsteg> · <https://exiftool.org/> ·
<https://github.com/corkami/pics> · <https://www.w3.org/Graphics/GIF/spec-gif89a.txt>

Поставка: <https://nsis.sourceforge.io/> · <https://jrsoftware.org/isinfo.php> ·
<https://goreleaser.com/> · <https://docs.github.com/en/actions>

Промты: <https://www.promptingguide.ai/> ·
<https://platform.openai.com/docs/guides/prompt-engineering>
