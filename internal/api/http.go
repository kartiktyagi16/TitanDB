package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
	"titandb/internal/kv"
)

func Mount(m *http.ServeMux, s kv.Engine) {
	stats := new(metrics)
	m.HandleFunc("GET /metrics", stats.serve)
	m.HandleFunc("POST /kv", func(w http.ResponseWriter, r *http.Request) {
		var c kv.Command
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 450000))
		d.DisallowUnknownFields()
		if d.Decode(&c) != nil || d.Decode(new(any)) != io.EOF || c.Validate() != nil {
			http.Error(w, "invalid command", 400)
			return
		}
		start := time.Now()
		out, err := s.Do(c)
		if err != nil {
			if errors.Is(err, kv.Invalid) {
				http.Error(w, "invalid command", 400)
			} else {
				http.Error(w, err.Error(), 503)
			}
			return
		}
		stats.observe(c, start)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})
}
