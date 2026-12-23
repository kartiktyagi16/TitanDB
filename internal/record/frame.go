// Package record frames WAL, table and Raft records with separate length and payload CRCs.
package record

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"syscall"
)

var Corrupt = errors.New("TitanDB: invalid record")
var be = binary.BigEndian

const Max = 8 << 20

func Frame(p []byte) []byte {
	b := make([]byte, 16+len(p))
	copy(b, "TDB1")
	be.PutUint32(b[4:], uint32(len(p)))
	be.PutUint32(b[8:], crc32.ChecksumIEEE(b[:8]))
	be.PutUint32(b[12:], crc32.ChecksumIEEE(p))
	copy(b[16:], p)
	return b
}
func Read(r io.Reader) ([]byte, error) {
	var h [16]byte
	if _, e := io.ReadFull(r, h[:]); e != nil {
		return nil, e
	}
	n := be.Uint32(h[4:])
	if string(h[:4]) != "TDB1" || n > Max || n == 0 || be.Uint32(h[8:]) != crc32.ChecksumIEEE(h[:8]) {
		return nil, Corrupt
	}
	b := make([]byte, n)
	if _, e := io.ReadFull(r, b); e != nil {
		if e != io.EOF {
			return nil, e
		}
		return nil, io.ErrUnexpectedEOF
	}
	if crc32.ChecksumIEEE(b) != be.Uint32(h[12:]) {
		return nil, Corrupt
	}
	return b, nil
}
func DirSync(dir string) error {
	d, e := os.Open(dir)
	if e != nil {
		return e
	}
	defer d.Close()
	return d.Sync()
}
func Lock(name string) (*os.File, error) {
	f, e := os.OpenFile(name, os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		f.Close()
		return nil, e
	}
	return f, nil
}
func Replay(f *os.File, apply func([]byte) error) error {
	var off int64
	for {
		p, e := Read(f)
		if e == io.EOF {
			return nil
		}
		if e == io.ErrUnexpectedEOF {
			if e = f.Truncate(off); e != nil {
				return e
			}
			if _, e = f.Seek(off, 0); e != nil {
				return e
			}
			return f.Sync()
		}
		if e != nil {
			return e
		}
		if e = apply(p); e != nil {
			return e
		}
		off += int64(16 + len(p))
	}
}
