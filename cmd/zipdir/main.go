// zipdir — детерминированная упаковка готовых файлов без внешнего zip.
package main

import (
	"archive/zip"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	out := flag.String("out", "", "выходной zip")
	mode := flag.Uint("mode", 0o644, "режим файлов")
	flag.Parse()
	if *out == "" {
		fmt.Fprintln(os.Stderr, "zipdir: нужен -out")
		os.Exit(2)
	}
	f, err := os.Create(*out)
	if err != nil {
		fatal(err)
	}
	zw := zip.NewWriter(f)
	for _, p := range flag.Args() {
		data, err := os.ReadFile(p)
		if err != nil {
			fmt.Fprintf(os.Stderr, "zipdir: пропуск %s: %v\n", p, err)
			continue
		}
		h := &zip.FileHeader{Name: filepath.Base(p), Method: zip.Deflate}
		h.SetMode(os.FileMode(*mode))
		w, err := zw.CreateHeader(h)
		if err != nil {
			fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		fatal(err)
	}
	if err := f.Close(); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "zipdir:", err)
	os.Exit(1)
}
