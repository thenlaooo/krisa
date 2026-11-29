package archive

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
	"time"
)

func TestManifestSortedAndReplaces(t *testing.T) {
	b := New(time.Unix(0, 0))
	b.AddBytes("b.txt", []byte("b"), 0o644)
	b.AddBytes("a.txt", []byte("a"), 0o644)
	b.AddBytes("a.txt", []byte("a2"), 0o644)
	m := string(b.Manifest())
	if strings.Count(m, "a.txt") != 1 {
		t.Fatalf("дубль a.txt в manifest: %q", m)
	}
	if strings.Index(m, "a.txt") > strings.Index(m, "b.txt") {
		t.Fatalf("manifest не отсортирован: %q", m)
	}
}

func TestWriteZipModes(t *testing.T) {
	b := New(time.Unix(0, 0))
	b.AddBytes("open-victim.sh", []byte("#!/bin/sh\n"), 0o755)
	b.AddBytes("INFO.txt", []byte("x"), 0o644)
	var buf bytes.Buffer
	if err := b.Write(&buf); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if f.Name == "open-victim.sh" {
			if f.Mode().Perm() != 0o755 {
				t.Fatalf("режим скрипта: %v", f.Mode())
			}
			rc, _ := f.Open()
			data, _ := io.ReadAll(rc)
			rc.Close()
			if !strings.HasPrefix(string(data), "#!") {
				t.Fatal("содержимое скрипта потеряно")
			}
		}
	}
}
