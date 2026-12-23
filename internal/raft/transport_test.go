package raft

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTransport(t *testing.T) {
	m := http.NewServeMux()
	s := httptest.NewServer(m)
	defer s.Close()
	list := "localhost:1," + strings.TrimPrefix(s.URL, "http://") + ",localhost:3"
	a, _ := NewNetwork(0, list)
	b, _ := NewNetwork(1, list)
	b.Mount(m, func(q Request) Reply { return Reply{q.Term, true} })
	a.delay.Store(int64(10 * time.Millisecond))
	start := time.Now()
	r, e := a.Send(1, Request{Term: 2})
	if e != nil || !r.OK || time.Since(start) < 10*time.Millisecond {
		t.Fatal(e)
	}
	b.isolated.Store(true)
	if _, e = a.Send(1, Request{Term: 2}); e == nil {
		t.Fatal("delivered during partition")
	}
	if _, e = NewNetwork(0, list+",localhost:4,localhost:5"); e != nil {
		t.Fatal(e)
	}
}
