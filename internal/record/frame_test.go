package record

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"testing/iotest"
)

func TestReadErrors(t *testing.T) {
	b := Frame([]byte("abc"))
	bad := errors.New("disk error")
	if _, e := Read(io.MultiReader(bytes.NewReader(b[:17]), iotest.ErrReader(bad))); e != bad {
		t.Fatal(e)
	}
	for i := 1; i < len(b); i++ {
		if _, e := Read(bytes.NewReader(b[:i])); e != io.ErrUnexpectedEOF {
			t.Fatal(i, e)
		}
	}
	b[7] ^= 1
	if _, e := Read(bytes.NewReader(b)); e != Corrupt {
		t.Fatal(e)
	}
}
