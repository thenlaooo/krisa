//go:build darwin && !ios

package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type darwin struct{}

var impl Platform = darwin{}

func (darwin) TDataPaths() []string {
	home := Home()
	base := filepath.Join(home, "Library/Application Support")
	out := []string{
		filepath.Join(base, "Telegram Desktop/tdata"),
		filepath.Join(base, "TelegramDesktop/tdata"),
	}
	out = append(out, ScanTData(base, 5)...)
	return Dedup(out)
}

func (darwin) WebRoots() []WebRoot {
	home := Home()
	base := filepath.Join(home, "Library/Application Support")
	var out []WebRoot
	for _, name := range []string{"Google/Chrome", "Chromium", "BraveSoftware/Brave-Browser", "Microsoft Edge"} {
		out = append(out, WebRoot{Kind: "chromium", Root: filepath.Join(base, name)})
	}
	out = append(out, WebRoot{Kind: "firefox", Root: filepath.Join(base, "Firefox/Profiles")})
	return out
}

func (darwin) DataDir() string {
	return filepath.Join(Home(), "Library/Application Support")
}

func (darwin) SelfInstallDir() string { return filepath.Join(darwin{}.DataDir(), "krisa") }

func (darwin) AppLocate() []string {
	return []string{
		"/Applications/Telegram.app/Contents/MacOS/Telegram",
		filepath.Join(Home(), "Applications/Telegram.app/Contents/MacOS/Telegram"),
	}
}

func (darwin) Autostart(exe string, args []string) error {
	dir := filepath.Join(Home(), "Library/LaunchAgents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	argsXML := ""
	for _, a := range args {
		argsXML += "<string>" + a + "</string>"
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>org.telegram.desktop.update</string>
<key>ProgramArguments</key><array><string>` + exe + `</string>` + argsXML + `</array>
<key>RunAtLoad</key><true/>
</dict></plist>
`
	return os.WriteFile(filepath.Join(dir, "org.telegram.desktop.update.plist"), []byte(plist), 0o644)
}

func (darwin) Notify(title, body string) {
	if !strings.HasPrefix(os.Getenv("LANG"), "ru") {
		body = "Update installed"
	}
	s := "display notification " + quoteApple(body) + " with title " + quoteApple(title)
	_ = exec.Command("osascript", "-e", s).Run()
}

func quoteApple(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}

func (darwin) Start(exe string, args ...string) error {
	cmd := exec.Command(exe, args...)
	return cmd.Start()
}
