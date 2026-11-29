//go:build !windows

package platform

// LongPath на не-Windows ничего не меняет.
func LongPath(p string) string { return p }
