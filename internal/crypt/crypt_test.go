package crypt

import (
	"bytes"
	"strings"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	src := bytes.Repeat([]byte("telegram-session-"), 10000)
	var enc bytes.Buffer
	if _, err := Encrypt(bytes.NewReader(src), &enc, "secret"); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(enc.Bytes(), []byte(magic)) {
		t.Fatal("нет магии формата")
	}
	var dec bytes.Buffer
	if _, err := Decrypt(&enc, &dec, "secret"); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(src, dec.Bytes()) {
		t.Fatal("round-trip не совпал")
	}
}

func TestWrongPass(t *testing.T) {
	var enc bytes.Buffer
	if _, err := Encrypt(strings.NewReader("data"), &enc, "right"); err != nil {
		t.Fatal(err)
	}
	var dec bytes.Buffer
	if _, err := Decrypt(&enc, &dec, "wrong"); err == nil {
		t.Fatal("неверный пароль принят")
	}
}
