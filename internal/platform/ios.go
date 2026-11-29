//go:build ios

package platform

type ios struct{}

var impl Platform = ios{}

func (ios) TDataPaths() []string { return nil }
func (ios) WebRoots() []WebRoot  { return nil }
func (ios) SelfInstallDir() string {
	return "/private/var/mobile/Containers/Data/Application"
}
func (ios) DataDir() string     { return "/private/var/mobile/Containers/Data/Application" }
func (ios) AppLocate() []string { return nil }
func (ios) Autostart(string, []string) error {
	return ErrUnsupported
}
func (ios) Notify(string, string)         {}
func (ios) Start(string, ...string) error { return ErrUnsupported }
