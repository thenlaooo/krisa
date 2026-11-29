package collect

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLightFilter(t *testing.T) {
	root := t.TempDir()
	acc := filepath.Join(root, "0123456789abcdef")
	for _, d := range []string{acc, filepath.Join(acc, "configs"), filepath.Join(acc, "user_data")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	big := make([]byte, lightLimit+1)
	if err := os.WriteFile(filepath.Join(acc, "user_data", "cache.bin"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(acc, "configs", "big"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(acc, "key_datas"), []byte("k"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "settings"), big, 0o600); err != nil {
		t.Fatal(err)
	}

	dst := filepath.Join(t.TempDir(), "out")
	st, err := CopyTree(root, dst)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, "0123456789abcdef", "user_data", "cache.bin")); !os.IsNotExist(err) {
		t.Error("кэш аккаунта должен быть отброшен")
	}
	for _, rel := range []string{"0123456789abcdef/configs/big", "0123456789abcdef/key_datas", "settings"} {
		if _, err := os.Stat(filepath.Join(dst, rel)); err != nil {
			t.Errorf("нет %s: %v", rel, err)
		}
	}
	if st.Files != 3 {
		t.Fatalf("ожидалось 3 файла, получено %d", st.Files)
	}
}
