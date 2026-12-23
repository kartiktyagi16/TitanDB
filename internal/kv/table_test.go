package kv

import (
	"fmt"
	"strings"
	"testing"
)

func TestCompact(t *testing.T) {
	d := t.TempDir()
	s, e := Open(d)
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 6; i++ {
		for j := 0; j < 80; j++ {
			c := Command{"SET", fmt.Sprint(j), fmt.Sprint(i)}
			if j == 17 && i > 0 {
				c = Command{"DELETE", "17", ""}
			}
			if _, e = s.Do(c); e != nil {
				t.Fatal(e)
			}
		}
		if e = s.flush(); e != nil {
			t.Fatal(e)
		}
	}
	if len(s.tables) != 2 {
		t.Fatal(len(s.tables))
	}
	s.Close()
	s, e = Open(d)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for j := 0; j < 80; j++ {
		r, e := s.Do(Command{"GET", fmt.Sprint(j), ""})
		if e != nil || r.Found != (j != 17) || r.Found && r.Value != "5" {
			t.Fatal(j, r, e)
		}
	}
}
func BenchmarkDisk(b *testing.B) {
	s, e := Open(b.TempDir())
	if e != nil {
		b.Fatal(e)
	}
	defer s.Close()
	v := strings.Repeat("x", 256)
	s.Do(Command{"SET", "key", v})
	if e = s.flush(); e != nil {
		b.Fatal(e)
	}
	for _, c := range []Command{{"GET", "key", ""}, {"SET", "key", v}} {
		b.Run(c.Op, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				if _, e := s.Do(c); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
