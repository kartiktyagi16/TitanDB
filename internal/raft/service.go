package raft

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"
	"titandb/internal/kv"
)

var ErrTimeout = errors.New("no quorum before deadline, outcome unknown")

func (n *Node) Do(c kv.Command) (kv.Result, error) {
	if e := c.Validate(); e != nil {
		return kv.Result{}, e
	}
	n.mu.Lock()
	if n.failed != nil || n.role != "leader" || n.net.isolated.Load() {
		n.mu.Unlock()
		return kv.Result{}, ErrLeader
	}
	i := len(n.log)
	n.log = append(n.log, Entry{n.term, c})
	if !n.persist(i - 1) {
		e := n.failed
		n.mu.Unlock()
		return kv.Result{}, e
	}
	ch := make(chan outcome, 1)
	n.pending[i] = ch
	n.notify()
	n.mu.Unlock()
	select {
	case out := <-ch:
		return out.r, out.e
	case <-time.After(2200 * time.Millisecond):
		n.mu.Lock()
		if n.pending[i] == ch {
			delete(n.pending, i)
		}
		n.mu.Unlock()
		return kv.Result{}, ErrTimeout
	}
}

type Status struct {
	ID, Term, Leader, Last, Commit, Applied int
	Role                                    string
	Isolated                                bool
}

func (n *Node) Status() Status {
	n.mu.Lock()
	defer n.mu.Unlock()
	return Status{n.net.ID, n.term, n.leader, n.last(), n.commit, n.applied, n.role, n.net.isolated.Load()}
}
func (n *Node) Mount(m *http.ServeMux, demo bool) {
	n.net.Mount(m, n.Receive)
	m.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(n.Status()) })
	if demo {
		m.HandleFunc("POST /isolate", func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Titan-Demo") != "1" {
				http.Error(w, "demo header needed", 403)
				return
			}
			n.net.isolated.Store(r.URL.Query().Get("on") == "1")
			json.NewEncoder(w).Encode(n.Status())
		})
	}
}
