package main

import (
	"io"
	"os"
	"strings"
)

type rot13Reader struct {
	r io.Reader
}

func (r rot13Reader) Read(s []byte) (int, error) {
	n, err := r.r.Read(s)
	for i := range n {
		if 'A' <= s[i] && s[i] <= 'Z' {
			s[i] = (s[i]-65+13)%26 + 65
		} else if 'a' <= s[i] && s[i] <= 'z' {
			s[i] = (s[i]-97+13)%26 + 97
		}
	}
	return n, err
}

func main() {
	s := strings.NewReader("Lbh penpxrq gur pbqr!")
	r := rot13Reader{s}
	io.Copy(os.Stdout, &r)
}
