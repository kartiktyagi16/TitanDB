package kv

import (
	"bufio"
	"fmt"
	"hash/fnv"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"titandb/internal/record"
)

type point struct {
	k   string
	off int64
}
type table struct {
	path  string
	id    int
	index []point
	bits  [2048]byte
}

// A zero bit rules a key out. Positive matches still require a disk lookup.
func (t *table) filter(k string, add bool) bool {
	h := fnv.New64a()
	h.Write([]byte(k))
	x := h.Sum64()
	for i := 0; i < 4; i++ {
		bit := (x >> uint(i*16)) % 16384
		mask := byte(1 << (bit % 8))
		if add {
			t.bits[bit/8] |= mask
		} else if t.bits[bit/8]&mask == 0 {
			return false
		}
	}
	return true
}
func (t *table) scan(k string, visit func(string, item, int64) bool) error {
	f, e := os.Open(t.path)
	if e != nil {
		return e
	}
	defer f.Close()
	var off int64
	if k != "" {
		i := sort.Search(len(t.index), func(i int) bool { return t.index[i].k > k })
		if i == 0 {
			return nil
		}
		off = t.index[i-1].off
		if _, e = f.Seek(off, 0); e != nil {
			return e
		}
	}
	r := bufio.NewReader(f)
	for {
		b, e := record.Read(r)
		if e != nil {
			return e
		}
		if len(b) == 1 && b[0] == 2 {
			if _, e = r.ReadByte(); e != io.EOF {
				return record.Corrupt
			}
			return nil
		}
		key, v, e := decode(b)
		if e != nil {
			return e
		}
		if !visit(key, v, off) {
			return nil
		}
		off += int64(16 + len(b))
	}
}
func load(path string, id int) (*table, error) {
	t := &table{path: path, id: id}
	count := 0
	e := t.scan("", func(k string, _ item, off int64) bool {
		if count%32 == 0 {
			t.index = append(t.index, point{k, off})
		}
		t.filter(k, true)
		count++
		return true
	})
	return t, e
}
func (s *Store) tablesOpen() error {
	entries, e := os.ReadDir(s.dir)
	if e != nil {
		return e
	}
	for _, f := range entries {
		if strings.HasSuffix(f.Name(), ".sst") {
			id, e := strconv.Atoi(strings.TrimSuffix(f.Name(), ".sst"))
			if e != nil {
				return e
			}
			t, e := load(filepath.Join(s.dir, f.Name()), id)
			if e != nil {
				return e
			}
			s.tables = append(s.tables, t)
		}
	}
	return nil
}
func (s *Store) diskLookup(k string) (item, bool, error) {
	if v, ok := s.mem[k]; ok {
		return v, true, nil
	}
	for i := len(s.tables) - 1; i >= 0; i-- {
		t := s.tables[i]
		if !t.filter(k, false) {
			continue
		}
		var hit item
		var found bool
		e := t.scan(k, func(key string, v item, _ int64) bool {
			if key == k {
				hit = v
				found = true
			}
			return key < k
		})
		if e != nil || found {
			return hit, found, e
		}
	}
	return item{}, false, nil
}
func (s *Store) merge() (map[string]item, error) {
	all := make(map[string]item)
	for _, t := range s.tables {
		if e := t.scan("", func(k string, v item, _ int64) bool { all[k] = v; return true }); e != nil {
			return nil, e
		}
	}
	for k, v := range s.mem {
		all[k] = v
	}
	return all, nil
}
func (s *Store) flush() error {
	rows := s.mem
	compact := len(s.tables) >= 4
	if compact {
		var e error
		rows, e = s.merge()
		if e != nil {
			return e
		}
	}
	keys := make([]string, 0, len(rows))
	for k := range rows {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	id := 1
	if n := len(s.tables); n > 0 {
		id = s.tables[n-1].id + 1
	}
	path := filepath.Join(s.dir, fmt.Sprintf("%016d.sst", id))
	f, e := os.CreateTemp(s.dir, "pending-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	defer f.Close()
	w := bufio.NewWriter(f)
	for _, k := range keys {
		if _, e = w.Write(encode(k, rows[k])); e != nil {
			return e
		}
	}
	if _, e = w.Write(record.Frame([]byte{2})); e != nil {
		return e
	}
	if e = w.Flush(); e != nil {
		return e
	}
	if e = f.Sync(); e != nil {
		return e
	}
	if e = os.Rename(f.Name(), path); e != nil {
		return e
	}
	if e = record.DirSync(s.dir); e != nil {
		return e
	}
	t, e := load(path, id)
	if e != nil {
		return e
	}
	if e = s.wal.Truncate(0); e != nil {
		return e
	}
	if _, e = s.wal.Seek(0, 0); e != nil {
		return e
	}
	if e = s.wal.Sync(); e != nil {
		return e
	}
	if compact {
		for _, old := range s.tables {
			if e = os.Remove(old.path); e != nil {
				return e
			}
		}
		s.tables = nil
	}
	s.tables = append(s.tables, t)
	clear(s.mem)
	s.written = 0
	return nil
}
