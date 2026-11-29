package platform

import (
	"os"
	"path/filepath"
	"strings"
)

// HasKeys сообщает, похож ли каталог на настоящий tdata: нужен непустой
// key_datas. Пустой каталог-обманка не считается.
func HasKeys(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, "key_datas"))
	return err == nil && fi.Mode().IsRegular() && fi.Size() > 0
}

// ScanTData ищет tdata с ключами не глубже maxDepth. Служебные деревья
// пропускаются, чтобы обход профиля не занимал минуты.
func ScanTData(root string, maxDepth int) []string {
	var out []string
	seen := map[string]bool{}
	root = filepath.Clean(root)
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil || rel == "." {
			return nil
		}
		depth := strings.Count(rel, string(os.PathSeparator)) + 1
		if !d.IsDir() {
			return nil
		}
		if depth > maxDepth {
			return filepath.SkipDir
		}
		switch d.Name() {
		case ".cache", ".git", "node_modules", "venv", ".venv", "site-packages",
			".mozilla", ".steam", "Steam", "proc", "sys", "dev":
			return filepath.SkipDir
		}
		if d.Name() == "tdata" && HasKeys(path) {
			if !seen[path] {
				seen[path] = true
				out = append(out, path)
			}
			return filepath.SkipDir
		}
		return nil
	})
	return out
}

// Dedup чистит повторы и хвостовые разделители.
func Dedup(paths []string) []string {
	seen := map[string]bool{}
	out := paths[:0]
	for _, p := range paths {
		p = strings.TrimRight(p, `/\`)
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}

// Home — домашний каталог или пустая строка.
func Home() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return h
}
