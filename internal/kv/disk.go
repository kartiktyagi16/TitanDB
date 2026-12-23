package kv

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"titandb/internal/record"
)

func encode(k string, v item) []byte {
	b := make([]byte, 3+len(k)+len(v.V))
	if v.Deleted {
		b[0] = 1
	}
	binary.BigEndian.PutUint16(b[1:], uint16(len(k)))
	copy(b[3:], k)
	copy(b[3+len(k):], v.V)
	return record.Frame(b)
}
func decode(b []byte) (string, item, error) {
	if len(b) < 4 || b[0] > 1 {
		return "", item{}, record.Corrupt
	}
	n := int(binary.BigEndian.Uint16(b[1:]))
	if n == 0 || n > 1024 || n+3 > len(b) || len(b)-3-n > 65536 {
		return "", item{}, record.Corrupt
	}
	return string(b[3 : 3+n]), item{string(b[3+n:]), b[0] == 1}, nil
}
func Open(dir string) (*Store, error) {
	if e := os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	f, e := record.Lock(filepath.Join(dir, "store.wal"))
	if e != nil {
		return nil, e
	}
	s := New()
	s.wal = f
	s.dir = dir
	if e = s.tablesOpen(); e != nil {
		f.Close()
		return nil, e
	}
	if e = record.DirSync(dir); e == nil {
		e = record.Replay(f, func(b []byte) error {
			k, v, e := decode(b)
			if e == nil {
				s.mem[k] = v
				s.written += len(k) + len(v.V) + 19
			}
			return e
		})
	}
	if e != nil {
		f.Close()
		return nil, e
	}
	return s, nil
}
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failed = os.ErrClosed
	if s.wal != nil {
		return s.wal.Close()
	}
	return nil
}
func (s *Store) put(k string, v item) error {
	if p := s.slot(k); p != nil {
		p.key = ""
	}
	if s.wal != nil {
		_, s.failed = s.wal.Write(encode(k, v))
		if s.failed == nil {
			s.failed = s.wal.Sync()
		}
		if s.failed != nil {
			return s.failed
		}
	}
	s.mem[k] = v
	s.written += len(k) + len(v.V) + 19
	if s.wal != nil && s.written >= 1<<20 {
		s.failed = s.flush()
		return s.failed
	}
	return nil
}
