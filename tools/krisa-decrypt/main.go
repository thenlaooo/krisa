// krisa-decrypt — расшифровка архива, снятого с -pass.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"krisa/internal/crypt"
)

func main() {
	in := flag.String("in", "", "входной .krsa")
	out := flag.String("out", "", "выходной .zip")
	pass := flag.String("pass", "", "пароль")
	flag.Parse()

	if *in == "" || *out == "" || *pass == "" {
		fmt.Println("usage: krisa-decrypt -in file.krsa -out file.zip -pass <пароль>")
		os.Exit(2)
	}
	f, err := os.Open(*in)
	if err != nil {
		fatal(err)
	}
	defer f.Close()
	o, err := os.OpenFile(*out, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		fatal(err)
	}
	bw := bufio.NewWriterSize(o, 1<<20)
	if _, err := crypt.Decrypt(f, bw, *pass); err != nil {
		o.Close()
		if err == crypt.ErrAuth {
			fatal(fmt.Errorf("неверный пароль или файл повреждён"))
		}
		fatal(err)
	}
	if err := bw.Flush(); err != nil {
		fatal(err)
	}
	if err := o.Close(); err != nil {
		fatal(err)
	}
	fmt.Printf("готово: %s\n", *out)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "krisa-decrypt:", strings.TrimSpace(err.Error()))
	os.Exit(1)
}
