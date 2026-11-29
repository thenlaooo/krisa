//go:build windows

package platform

import "strings"

// LongPath добавляет префикс \\?\ для обхода MAX_PATH.
func LongPath(p string) string {
	if strings.HasPrefix(p, `\\?\`) {
		return p
	}
	if strings.HasPrefix(p, `\\`) {
		return `\\?\UNC\` + strings.TrimPrefix(p, `\\`)
	}
	return `\\?\` + p
}
