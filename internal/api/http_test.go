package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"titandb/internal/kv"
)

func TestAPI(t *testing.T) {
	m := http.NewServeMux()
	Mount(m, kv.New())
	for _, x := range []struct {
		body string
		want int
	}{{"{}", 400}, {`{"Op":"SET","Key":"foo","Value":"v"}`, 200}, {`{"Op":"GET","Key":"foo"}`, 200}} {
		w := httptest.NewRecorder()
		m.ServeHTTP(w, httptest.NewRequest("POST", "/kv", strings.NewReader(x.body)))
		if w.Code != x.want {
			t.Fatal(w.Code)
		}
	}
}
