// Package archive собирает операторский zip: данные, launcher'ы, INFO,
// README и manifest. Порядок и время фиксированы, сжатие Store.
package archive

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"krisa/internal/platform"
)

// Stats — счётчики упакованного.
type Stats struct {
	Files int
	Bytes int64
}

type entry struct {
	name string
	data []byte
	mode fs.FileMode
	sum  [32]byte
}

// Builder копит файлы в памяти и пишет zip без сжатия.
type Builder struct {
	mod   time.Time
	files []entry
}

// New создаёт сборщик с фиксированным временем модификации.
func New(mod time.Time) *Builder { return &Builder{mod: mod.UTC()} }

// AddBytes добавляет содержимое. Одноимённый файл заменяется.
func (b *Builder) AddBytes(name string, data []byte, mode fs.FileMode) {
	name = filepath.ToSlash(strings.TrimPrefix(name, "/"))
	e := entry{name: name, data: data, mode: mode, sum: sha256.Sum256(data)}
	for i := range b.files {
		if b.files[i].name == name {
			b.files[i] = e
			return
		}
	}
	b.files = append(b.files, e)
}

// AddFile добавляет файл с диска.
func (b *Builder) AddFile(name, src string, mode fs.FileMode) error {
	data, err := os.ReadFile(platform.LongPath(src))
	if err != nil {
		return err
	}
	b.AddBytes(name, data, mode)
	return nil
}

// AddTree добавляет каталог под префиксом. Симлинки пропускаются.
func (b *Builder) AddTree(prefix, src string, mode fs.FileMode) (Stats, error) {
	var st Stats
	root := platform.LongPath(src)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil || rel == "." || d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		b.AddBytes(filepath.ToSlash(filepath.Join(prefix, rel)), data, mode)
		st.Files++
		st.Bytes += int64(len(data))
		return nil
	})
	return st, err
}

// Manifest — sha256 по всем добавленным файлам, отсортировано по имени.
func (b *Builder) Manifest() []byte {
	list := make([]entry, len(b.files))
	copy(list, b.files)
	sort.Slice(list, func(i, j int) bool { return list[i].name < list[j].name })
	var out strings.Builder
	for _, e := range list {
		fmt.Fprintf(&out, "%s  %s\n", hex.EncodeToString(e.sum[:]), e.name)
	}
	return []byte(out.String())
}

// WriteTo пишет zip в w.
func (b *Builder) Write(w io.Writer) error {
	zw := zip.NewWriter(w)
	for _, e := range b.files {
		h := &zip.FileHeader{Name: e.name, Method: zip.Store, Modified: b.mod}
		h.SetMode(e.mode)
		fw, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		if _, err := fw.Write(e.data); err != nil {
			return err
		}
	}
	return zw.Close()
}

// WriteZip пишет архив в файл с режимом 0600.
func WriteZip(path string, b *Builder) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if err := b.Write(f); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
