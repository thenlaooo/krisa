package archive

import (
	"archive/tar"
	"io"
	"os"
	"path/filepath"
	"time"

	"krisa/internal/platform"
)

// WriteTar пишет дерево src под префиксом prefix в tar без сжатия.
// Владелец 0:0 и время mod — для детерминизма; сжатие делает вызывающая сторона.
func WriteTar(w io.Writer, prefix, src string, mod time.Time) error {
	tw := tar.NewWriter(w)
	root := platform.LongPath(src)
	err := filepath.Walk(root, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil || rel == "." {
			return nil
		}
		name := filepath.ToSlash(filepath.Join(prefix, rel))
		if info.IsDir() {
			return tw.WriteHeader(&tar.Header{
				Typeflag: tar.TypeDir, Name: name + "/", Mode: 0o755,
				ModTime: mod, Uid: 0, Gid: 0, Uname: "root", Gname: "root",
			})
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		h := &tar.Header{
			Typeflag: tar.TypeReg, Name: name, Mode: int64(info.Mode().Perm()),
			Size: info.Size(), ModTime: mod, Uid: 0, Gid: 0, Uname: "root", Gname: "root",
		}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		_, cerr := io.Copy(tw, f)
		f.Close()
		return cerr
	})
	if err != nil {
		return err
	}
	return tw.Close()
}
