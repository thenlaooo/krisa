package agent

import (
	"bytes"
	"strings"
	"testing"
)

func TestHTAEmbed(t *testing.T) {
	out := HTA([]byte("hello"))
	if bytes.Contains(out, []byte("__PAYLOAD__")) {
		t.Fatal("маркер payload не заменён")
	}
	if !bytes.Contains(out, []byte("aGVsbG8=")) {
		t.Fatal("base64 payload отсутствует")
	}
	for _, want := range []string{"MSXML2.DOMDocument", "ADODB.Stream", "HTA:APPLICATION"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("нет фрагмента %s", want)
		}
	}
}
