package api

import (
	"encoding/json"
	"net/http"
	"runtime"
	"sync"
	"time"
	"titandb/internal/kv"
)

type metrics struct {
	mu                  sync.Mutex
	Reads, Writes, Heap uint64
	TotalMS             float64
}

func (s *metrics) observe(c kv.Command, start time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.Op == "GET" || c.Op == "EXISTS" {
		s.Reads++
	} else {
		s.Writes++
	}
	s.TotalMS += float64(time.Since(start)) / float64(time.Millisecond)
}
func (s *metrics) serve(w http.ResponseWriter, r *http.Request) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	s.mu.Lock()
	s.Heap = m.HeapAlloc
	b, _ := json.Marshal(s)
	s.mu.Unlock()
	w.Write(b)
}
