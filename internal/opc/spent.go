// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package opc

import (
	"errors"
	"io"
)

// Spent reports whether a read of the package has gone over the
// decompression budget since it was opened, whether or not the reader that
// asked for it took notice: a decoder of pictures, say, gives an error of
// its own for a header cut short. It stays so when the budget is put back
// (Restore): what was read of the package is then not all there is, and a
// reader that keeps some of it has to begin again on another.
func (p *Package) Spent() bool { return p.spent.Load() }

// note keeps that err is the end of the budget, and returns err.
func (p *Package) note(err error) error {
	if err != nil && errors.Is(err, ErrBudget) {
		p.spent.Store(true)
	}
	return err
}

// noting is the reader of a part that tells the package of the end of its
// budget (note).
type noting struct {
	io.ReadCloser
	p *Package
}

func (r *noting) Read(b []byte) (int, error) {
	n, err := r.ReadCloser.Read(b)
	return n, r.p.note(err)
}

// Open is go-fast-core's Open, noting the end of the budget (Spent); so
// are OpenPart, Chunks and Charge.
func (p *Package) Open(name string) (io.ReadCloser, error) {
	return p.noted(p.Package.Open(name))
}

// OpenPart is go-fast-core's OpenPart.
func (p *Package) OpenPart(name string, ahead bool) (io.ReadCloser, error) {
	return p.noted(p.Package.OpenPart(name, ahead))
}

// Chunks is go-fast-core's Chunks.
func (p *Package) Chunks(name string, ahead bool) (io.ReadCloser, error) {
	return p.noted(p.Package.Chunks(name, ahead))
}

func (p *Package) noted(rc io.ReadCloser, err error) (io.ReadCloser, error) {
	if err != nil {
		return nil, p.note(err)
	}
	return &noting{rc, p}, nil
}

// Charge is go-fast-core's Charge.
func (p *Package) Charge(n int64) bool {
	ok := p.Package.Charge(n)
	if !ok {
		p.spent.Store(true)
	}
	return ok
}
