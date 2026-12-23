package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"titandb/internal/kv"
)

func Mount(m *http.ServeMux, s kv.Engine) {
	m.HandleFunc("POST /kv", func(w http.ResponseWriter, r *http.Request) {
		var c kv.Command
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 450000))
		d.DisallowUnknownFields()
		if d.Decode(&c) != nil || d.Decode(new(any)) != io.EOF || c.Validate() != nil {
			http.Error(w, "invalid command", 400)
			return
		}
		out, err := s.Do(c)
		if err != nil {
			if errors.Is(err, kv.Invalid) {
				http.Error(w, "invalid command", 400)
			} else {
				http.Error(w, err.Error(), 503)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})
}
