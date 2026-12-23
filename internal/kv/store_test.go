package kv

import (
	"strconv"
	"sync"
	"testing"
)

func TestConcurrent(t *testing.T) {
	s := New()
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(k string) {
			defer wg.Done()
			for j, op := range []string{"SET", "GET", "EXISTS", "DELETE", "GET"} {
				c := Command{Op: op, Key: k}
				if j == 0 {
					c.Value = k
				}
				r, e := s.Do(c)
				if e != nil || r.Found != (j < 4) || j == 1 && r.Value != k {
					t.Error(r, e)
				}
			}
		}(strconv.Itoa(i))
	}
	wg.Wait()
}
func BenchmarkMemory(b *testing.B) {
	s := New()
	b.RunParallel(func(p *testing.PB) {
		for p.Next() {
			s.Do(Command{"SET", "a", "abc"})
			s.Do(Command{"GET", "a", ""})
		}
	})
}
