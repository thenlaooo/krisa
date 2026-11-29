// Package agent содержит заготовку HTA-артефакта и её сборку.
package agent

import (
	_ "embed"
	"encoding/base64"
	"strings"
)

//go:embed templates/hta.tmpl
var htaTemplate string

// HTA собирает самодостаточный файл с base64-payload внутри.
func HTA(payload []byte) []byte {
	b64 := base64.StdEncoding.EncodeToString(payload)
	return []byte(strings.Replace(htaTemplate, "__PAYLOAD__", b64, 1))
}
