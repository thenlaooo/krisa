//go:build android

package platform

type android struct{}

var impl Platform = android{}

func (android) TDataPaths() []string { return nil }
func (android) WebRoots() []WebRoot  { return nil }
func (android) SelfInstallDir() string {
	return "/sdcard/Android/data/org.telegram.messenger/files"
}
func (android) DataDir() string     { return "/sdcard/Android/data/org.telegram.messenger/files" }
func (android) AppLocate() []string { return nil }
func (android) Autostart(string, []string) error {
	return ErrUnsupported
}
func (android) Notify(string, string)         {}
func (android) Start(string, ...string) error { return ErrUnsupported }
