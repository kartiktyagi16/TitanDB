package kv

import (
	"bytes"
	"hash/fnv"
	"sync"
)

// Direct mapping bounds memory without maintaining an eviction list.
type slot struct {
	mu  sync.Mutex
	key string
	v   item
}

func (s *Store) Cache(size int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache = make([]slot, size)
}
func (s *Store) slot(k string) *slot {
	if len(s.cache) == 0 {
		return nil
	}
	h := fnv.New32a()
	h.Write([]byte(k))
	return &s.cache[int(h.Sum32())%len(s.cache)]
}
func (s *Store) lookup(k string) (item, bool, error) {
	if v, ok := s.mem[k]; ok {
		return v, true, nil
	}
	p := s.slot(k)
	if p == nil {
		return s.diskLookup(k)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.key == k {
		return p.v, true, nil
	}
	v, ok, e := s.diskLookup(k)
	if ok && e == nil {
		p.key = k
		p.v = v
	}
	return v, ok, e
}

// Batch syncs a group of standalone mutations. A crash can replay a prefix.
func (s *Store) Batch(cs []Command) error {
	if len(cs) > 128 {
		return Invalid
	}
	var buf bytes.Buffer
	for _, c := range cs {
		if c.Validate() != nil || (c.Op != "SET" && c.Op != "DELETE") {
			return Invalid
		}
		buf.Write(encode(c.Key, item{c.Value, c.Op == "DELETE"}))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failed != nil {
		return s.failed
	}
	if s.wal != nil {
		_, s.failed = s.wal.Write(buf.Bytes())
		if s.failed == nil {
			s.failed = s.wal.Sync()
		}
		if s.failed != nil {
			return s.failed
		}
	}
	for _, c := range cs {
		s.mem[c.Key] = item{c.Value, c.Op == "DELETE"}
		if p := s.slot(c.Key); p != nil {
			p.key = ""
		}
	}
	s.written += buf.Len()
	if s.wal != nil && s.written >= 1<<20 {
		s.failed = s.flush()
	}
	return s.failed
}
