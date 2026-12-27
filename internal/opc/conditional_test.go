// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package opc

import (
	"bufio"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

// TestUnconditional: the conditional comments of a VML drawing are read as
// white space of the same length, wherever a read ends, and nothing else is.
func TestUnconditional(t *testing.T) {
	const in = `<a><![if gte mso 9]><b x="1"/><![endif]><![CDATA[<![x> a]]><!-- < --><![IF !vml]>t<![ENDIF]><![ifs]><![`
	want := in
	for _, c := range []string{"<![if gte mso 9]>", "<![endif]>", "<![IF !vml]>", "<![ENDIF]>"} {
		want = strings.Replace(want, c, strings.Repeat(" ", len(c)), 1)
	}
	for name, how := range map[string]func(io.Reader) io.Reader{
		"whole":     func(r io.Reader) io.Reader { return r },
		"by byte":   iotest.OneByteReader,
		"by halves": iotest.HalfReader,
		"with data": iotest.DataErrReader,
	} {
		for size := 1; size < 40; size++ {
			u := &unconditional{r: bufio.NewReader(how(strings.NewReader(in)))}
			var got []byte
			b := make([]byte, size)
			for {
				n, err := u.Read(b)
				got = append(got, b[:n]...)
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			if string(got) != want {
				t.Errorf("%s, reads of %d:\n%s\nwant:\n%s", name, size, got, want)
			}
		}
	}
}
