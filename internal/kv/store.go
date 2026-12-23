package kv

import (
	"os"
	"sync"
)

type item struct {
	V       string
	Deleted bool
}
type Store struct {
	cache   []slot
	tables  []*table
	written int
	wal     *os.File
	dir     string
	failed  error
	mu      sync.RWMutex
	mem     map[string]item
}

func New() *Store { return &Store{mem: make(map[string]item)} }
func (s *Store) Do(c Command) (Result, error) {
	if err := c.Validate(); err != nil {
		return Result{}, err
	}
	write := c.Op == "SET" || c.Op == "DELETE"
	if write {
		s.mu.Lock()
		defer s.mu.Unlock()
	} else {
		s.mu.RLock()
		defer s.mu.RUnlock()
	}
	if s.failed != nil {
		return Result{}, s.failed
	}
	if c.Op == "SET" {
		err := s.put(c.Key, item{V: c.Value})
		return Result{Found: err == nil}, err
	}
	v, ok, err := s.lookup(c.Key)
	if err != nil {
		return Result{}, err
	}
	r := Result{Found: ok && !v.Deleted}
	switch c.Op {
	case "DELETE":
		if e := s.put(c.Key, item{Deleted: true}); e != nil {
			return Result{}, e
		}
	case "GET":
		r.Value = v.V
	}
	return r, nil
}
