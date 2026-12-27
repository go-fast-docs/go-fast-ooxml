// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package opc

import (
	"bufio"
	"bytes"
	"io"
	"strings"
)

// isVML reports whether a part is a VML drawing, by its name or its type.
func (p *Package) isVML(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".vml") || strings.HasSuffix(p.ContentType(name), ".vmlDrawing")
}

// unconditional reads a VML drawing with a space for each byte of the
// conditional comments in it, <![if gte mso 9]> and <![endif]>. PowerPoint
// writes them around the picture of a control. They are none of XML's
// markup, at which a scanner stops, and what is between them is for Office.
type unconditional struct {
	io.ReadCloser
	r  *bufio.Reader
	in bool // in one, up to its end
}

func (u *unconditional) Read(b []byte) (int, error) {
	n, err := u.r.Read(b)
	for rest := b[:n]; len(rest) > 0; {
		if !u.in {
			i := bytes.IndexByte(rest, '<')
			if i < 0 {
				break
			}
			rest = rest[i:]
			if !u.begins(rest) {
				rest = rest[1:]
				continue
			}
			u.in = true
		}
		end := bytes.IndexByte(rest, '>') + 1
		if u.in = end == 0; u.in {
			end = len(rest)
		}
		for i := range rest[:end] {
			rest[i] = ' '
		}
		rest = rest[end:]
	}
	return n, err
}

// begins reports whether what is read begins with such a comment: b, and
// then what is not read yet.
func (u *unconditional) begins(b []byte) bool {
	const long = len("<![endif]>")
	if len(b) < long {
		next, _ := u.r.Peek(long - len(b))
		b = append(append(make([]byte, 0, long), b...), next...)
	}
	b = bytes.ToLower(b[:min(len(b), long)])
	return bytes.HasPrefix(b, []byte("<![if ")) || bytes.Equal(b, []byte("<![endif]>"))
}
