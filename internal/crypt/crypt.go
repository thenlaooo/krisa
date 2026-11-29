// Package crypt — потоковое шифрование архива (AES-256-GCM, кадры по 4 МиБ)
// с аутентификацией всего файла через HMAC-SHA256.
//
// Формат: "KRSA1\n" | salt[16] | (len[4] || nonce[12] || ciphertext[..])* | 0[4] | hmac[32]
package crypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	magic     = "KRSA1\n"
	saltLen   = 16
	nonceLen  = 12
	frameSize = 4 << 20
	iter      = 200000
	maxFrame  = frameSize + 64
)

var ErrAuth = errors.New("неверный пароль или повреждённый файл")

func pbkdf2(pass, salt []byte, iter, keyLen int) []byte {
	prf := hmac.New(sha256.New, pass)
	hashLen := prf.Size()
	blocks := (keyLen + hashLen - 1) / hashLen
	out := make([]byte, 0, blocks*hashLen)
	buf := make([]byte, 4)
	for block := 1; block <= blocks; block++ {
		prf.Reset()
		prf.Write(salt)
		binary.BigEndian.PutUint32(buf, uint32(block))
		prf.Write(buf)
		u := prf.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)
		for i := 1; i < iter; i++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(u[:0])
			for j := range t {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:keyLen]
}

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func nonceFor(ctr uint64) []byte {
	n := make([]byte, nonceLen)
	binary.BigEndian.PutUint64(n[:8], ctr)
	return n
}

// Encrypt шифрует r в w. Возвращает количество записанных байт.
func Encrypt(r io.Reader, w io.Writer, pass string) (int64, error) {
	var written int64
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return 0, err
	}
	km := pbkdf2([]byte(pass), salt, iter, 64)
	gcm, err := newGCM(km[:32])
	if err != nil {
		return 0, err
	}
	mac := hmac.New(sha256.New, km[32:])

	write := func(b []byte) error {
		n, err := w.Write(b)
		written += int64(n)
		if err == nil {
			mac.Write(b)
		}
		return err
	}
	if err := write([]byte(magic)); err != nil {
		return written, err
	}
	if err := write(salt); err != nil {
		return written, err
	}

	buf := make([]byte, frameSize)
	var ctr uint64
	for {
		n, rerr := io.ReadFull(r, buf)
		if rerr == io.EOF {
			break
		}
		if rerr != nil && rerr != io.ErrUnexpectedEOF {
			return written, rerr
		}
		ctr++
		nonce := nonceFor(ctr)
		ct := gcm.Seal(nil, nonce, buf[:n], nil)
		hdr := make([]byte, 4, 4+nonceLen)
		binary.BigEndian.PutUint32(hdr, uint32(len(ct)))
		hdr = append(hdr, nonce...)
		if err := write(hdr); err != nil {
			return written, err
		}
		if err := write(ct); err != nil {
			return written, err
		}
		if rerr == io.ErrUnexpectedEOF {
			break
		}
	}
	if err := write(make([]byte, 4)); err != nil {
		return written, err
	}
	if _, err := w.Write(mac.Sum(nil)); err != nil {
		return written, err
	}
	written += 32
	return written, nil
}

// Decrypt расшифровывает r в w, предварительно проверив HMAC.
func Decrypt(r io.Reader, w io.Writer, pass string) (int64, error) {
	var written int64
	hdr := make([]byte, len(magic)+saltLen)
	if _, err := io.ReadFull(r, hdr); err != nil {
		return 0, fmt.Errorf("чтение заголовка: %w", err)
	}
	if string(hdr[:len(magic)]) != magic {
		return 0, errors.New("это не файл krsa")
	}
	salt := hdr[len(magic):]
	km := pbkdf2([]byte(pass), salt, iter, 64)
	gcm, err := newGCM(km[:32])
	if err != nil {
		return 0, err
	}
	mac := hmac.New(sha256.New, km[32:])
	mac.Write(hdr)

	lenBuf := make([]byte, 4)
	for {
		if _, err := io.ReadFull(r, lenBuf); err != nil {
			return written, err
		}
		mac.Write(lenBuf)
		ctLen := binary.BigEndian.Uint32(lenBuf)
		if ctLen == 0 {
			break
		}
		if ctLen > maxFrame {
			return written, errors.New("битый кадр")
		}
		nonce := make([]byte, nonceLen)
		if _, err := io.ReadFull(r, nonce); err != nil {
			return written, err
		}
		mac.Write(nonce)
		ct := make([]byte, ctLen)
		if _, err := io.ReadFull(r, ct); err != nil {
			return written, err
		}
		mac.Write(ct)

		pt, oerr := gcm.Open(nil, nonce, ct, nil)
		if oerr != nil {
			return written, ErrAuth
		}
		n, werr := w.Write(pt)
		written += int64(n)
		if werr != nil {
			return written, werr
		}
	}
	want := mac.Sum(nil)
	got := make([]byte, len(want))
	if _, err := io.ReadFull(r, got); err != nil {
		return written, ErrAuth
	}
	if !hmac.Equal(got, want) {
		return written, ErrAuth
	}
	return written, nil
}
