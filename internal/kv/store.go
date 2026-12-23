package kv

import "sync"

type item struct {
	V       string
	Deleted bool
}
type Store struct {
	mu  sync.RWMutex
	mem map[string]item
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
	v, ok := s.mem[c.Key]
	r := Result{Found: ok && !v.Deleted}
	switch c.Op {
	case "SET":
		s.mem[c.Key] = item{V: c.Value}
		r.Found = true
	case "DELETE":
		s.mem[c.Key] = item{Deleted: true}
	case "GET":
		r.Value = v.V
	}
	return r, nil
}
