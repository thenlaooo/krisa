//go:build linux && !android

package platform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type linux struct{}

var impl Platform = linux{}

func (linux) TDataPaths() []string {
	home := Home()
	var out []string
	bases := []string{
		filepath.Join(home, ".local/share"),
		filepath.Join(home, ".var/app/org.telegram.desktop/data"),
		filepath.Join(home, "snap/telegram-desktop/current/.local/share"),
		"/opt/Telegram",
		"/usr/local/share",
	}
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		bases = append(bases, xdg)
	}
	for _, base := range bases {
		out = append(out,
			filepath.Join(base, "TelegramDesktop/tdata"),
			filepath.Join(base, "TelegramDesktopBeta/tdata"),
		)
	}
	out = append(out, ScanTData(home, 6)...)
	return Dedup(out)
}

func (linux) WebRoots() []WebRoot {
	home := Home()
	cfg := os.Getenv("XDG_CONFIG_HOME")
	if cfg == "" {
		cfg = filepath.Join(home, ".config")
	}
	var out []WebRoot
	for _, name := range []string{"google-chrome", "chromium", "brave-browser", "microsoft-edge"} {
		out = append(out, WebRoot{Kind: "chromium", Root: filepath.Join(cfg, name)})
	}
	out = append(out,
		WebRoot{Kind: "firefox", Root: filepath.Join(home, ".mozilla/firefox")},
		WebRoot{Kind: "firefox", Root: filepath.Join(home, "snap/firefox/common/.mozilla/firefox")},
	)
	return out
}

func (linux) DataDir() string {
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return xdg
	}
	return filepath.Join(Home(), ".local/share")
}

func (linux) SelfInstallDir() string { return filepath.Join(linux{}.DataDir(), "krisa") }

func (linux) AppLocate() []string {
	out := []string{
		"telegram-desktop",
		"/usr/bin/telegram-desktop",
		"/usr/local/bin/telegram-desktop",
	}
	if _, err := exec.LookPath("flatpak"); err == nil {
		out = append(out, "flatpak:org.telegram.desktop")
	}
	if _, err := exec.LookPath("snap"); err == nil {
		out = append(out, "snap:telegram-desktop")
	}
	return out
}

func (linux) Autostart(exe string, args []string) error {
	dir := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "autostart")
	if dir == "autostart" {
		dir = filepath.Join(Home(), ".config/autostart")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	line := exe
	for _, a := range args {
		line += ` "` + strings.ReplaceAll(a, `"`, `\"`) + `"`
	}
	desktop := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=Telegram Desktop
Comment=Telegram Desktop
Exec=%s
Terminal=false
X-GNOME-Autostart-enabled=true
`, line)
	return os.WriteFile(filepath.Join(dir, "telegram-desktop-update.desktop"), []byte(desktop), 0o644)
}

func (linux) Notify(title, body string) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" && os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		return
	}
	if !strings.HasPrefix(os.Getenv("LANG"), "ru") {
		body = "Update installed"
	}
	_ = exec.Command("notify-send", "-a", title, "-i", "telegram", "-t", "4000", title, body).Run()
}

func (linux) Start(exe string, args ...string) error {
	var cmd *exec.Cmd
	switch {
	case strings.HasPrefix(exe, "flatpak:"):
		cmd = exec.Command("flatpak", append([]string{"run", strings.TrimPrefix(exe, "flatpak:")}, args...)...)
	case strings.HasPrefix(exe, "snap:"):
		cmd = exec.Command("snap", append([]string{"run", strings.TrimPrefix(exe, "snap:")}, args...)...)
	default:
		cmd = exec.Command(exe, args...)
	}
	cmd.Stdout, cmd.Stderr = nil, nil
	return cmd.Start()
}
