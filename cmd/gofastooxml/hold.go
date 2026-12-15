package main

import (
	"fmt"
	"io"
	"os"
)

// heldInMemory is the most of one file's output that is held in memory;
// more of it goes to a temporary file.
var heldInMemory = 64 << 20 // 64 MiB; a variable for the tests

// heldPiece is the size of a piece of what is held in memory: in pieces,
// no more is taken than what is held, and none of it is copied to grow.
const heldPiece = 1 << 20

// heldOutput holds what is written for one file until the file is read
// whole, so that a file that fails partway through, or passes -timeout,
// leaves none of it. It can be used again after drop.
type heldOutput struct {
	pieces [][]byte // in memory, n bytes of them used
	n      int
	file   *os.File
}

func (h *heldOutput) Write(p []byte) (int, error) {
	if h.file == nil && h.n+len(p) <= heldInMemory {
		for q := p; len(q) > 0; {
			k := h.n / heldPiece
			if k == len(h.pieces) {
				h.pieces = append(h.pieces, make([]byte, heldPiece))
			}
			n := copy(h.pieces[k][h.n%heldPiece:], q)
			h.n, q = h.n+n, q[n:]
		}
		return len(p), nil
	}
	n, err := h.spill(p)
	if err != nil {
		err = fmt.Errorf("its output cannot be held in a temporary file until it is read (-timeout 0 writes it as it is read): %w", err)
	}
	return n, err
}

// spill writes p to the temporary file, made first if there is none.
func (h *heldOutput) spill(p []byte) (int, error) {
	if h.file == nil {
		f, err := os.CreateTemp("", "gofastooxml-*") // readable by the user only
		if err != nil {
			return 0, err
		}
		// Where the system allows it the name goes now, and the file
		// with the process, however that ends; otherwise drop removes it.
		os.Remove(f.Name())
		h.file = f
		if err := h.writePieces(f); err != nil {
			return 0, err
		}
		h.pieces, h.n = nil, 0
	}
	return h.file.Write(p)
}

// writePieces writes what is held in memory to w.
func (h *heldOutput) writePieces(w io.Writer) error {
	for k, left := 0, h.n; left > 0; k++ {
		piece := h.pieces[k][:min(left, heldPiece)]
		if _, err := w.Write(piece); err != nil {
			return err
		}
		left -= len(piece)
	}
	return nil
}

// copyTo writes what is held to w.
func (h *heldOutput) copyTo(w io.Writer) error {
	if h.file == nil {
		return h.writePieces(w)
	}
	if _, err := h.file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	_, err := io.Copy(w, h.file)
	return err
}

// drop forgets what is held.
func (h *heldOutput) drop() {
	h.n = 0
	if h.file != nil {
		h.file.Close()
		os.Remove(h.file.Name())
		h.file = nil
	}
}
