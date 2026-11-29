// Package platform — единственное место, знающее про ОС: пути Telegram и
// браузеров, каталог установки, автозапуск, тост, поиск настоящего клиента.
// Всё остальное работает через интерфейс и не содержит build-тегов.
package platform

import "errors"

// ErrUnsupported — ОС без реальной реализации (Android/iOS).
var ErrUnsupported = errors.New("платформа не поддерживается")

// WebRoot — корень профилей браузера. Kind: "chromium" или "firefox".
type WebRoot struct {
	Kind string
	Root string
}

// Platform — ОС-слой. Пути возвращаются в порядке приоритета.
type Platform interface {
	TDataPaths() []string
	WebRoots() []WebRoot
	SelfInstallDir() string
	DataDir() string
	AppLocate() []string
	Autostart(exe string, args []string) error
	Notify(title, body string)
	Start(exe string, args ...string) error
}

// Current возвращает реализацию для текущей ОС.
func Current() Platform { return impl }
