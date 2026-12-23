package kv

import "testing"

func TestBatchInvalidate(t *testing.T) {
	s, e := Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.Cache(1)
	for _, v := range []string{"a", "b", "c"} {
		if e = s.Batch([]Command{{"SET", "k", v}}); e != nil {
			t.Fatal(e)
		}
		if e = s.flush(); e != nil {
			t.Fatal(e)
		}
		r, e := s.Do(Command{"GET", "k", ""})
		if e != nil || r.Value != v {
			t.Fatal(r, e)
		}
	}
}
