// Package raft implements a fixed-membership replicated log.
package raft

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
	"titandb/internal/kv"
)

type Entry struct {
	Term    int
	Command kv.Command
}
type Request struct {
	Cluster                string
	From, Term             int
	Vote                   bool
	Prev, PrevTerm, Commit int
	Entries                []Entry
}
type Reply struct {
	Term int
	OK   bool
}
type Network struct {
	ID       int
	Peers    []string
	client   http.Client
	isolated atomic.Bool
	delay    atomic.Int64
}

func NewNetwork(id int, list string) (*Network, error) {
	peers := strings.Split(list, ",")
	seen := map[string]bool{}
	if id < 0 || id >= len(peers) || (len(peers) != 3 && len(peers) != 5) {
		return nil, fmt.Errorf("use 3 or 5 members and a zero-based id")
	}
	for _, addr := range peers {
		host, port, e := net.SplitHostPort(addr)
		if e != nil || host == "" || port == "" || seen[addr] {
			return nil, fmt.Errorf("invalid peer %q", addr)
		}
		seen[addr] = true
	}
	return &Network{ID: id, Peers: peers, client: http.Client{Timeout: 350 * time.Millisecond}}, nil
}
func (n *Network) Send(to int, q Request) (Reply, error) {
	if n.isolated.Load() {
		return Reply{}, fmt.Errorf("isolated")
	}
	time.Sleep(time.Duration(n.delay.Load()))
	q.From = n.ID
	q.Cluster = strings.Join(n.Peers, ",")
	b, e := json.Marshal(q)
	if e != nil {
		return Reply{}, e
	}
	r, e := n.client.Post("http://"+n.Peers[to]+"/raft", "application/json", bytes.NewReader(b))
	if e != nil {
		return Reply{}, e
	}
	defer r.Body.Close()
	var a Reply
	if r.StatusCode != 200 {
		return a, fmt.Errorf("peer status %d", r.StatusCode)
	}
	e = json.NewDecoder(r.Body).Decode(&a)
	return a, e
}
func (n *Network) Mount(m *http.ServeMux, receive func(Request) Reply) {
	m.HandleFunc("POST /raft", func(w http.ResponseWriter, r *http.Request) {
		var q Request
		if n.isolated.Load() || json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(&q) != nil || q.From < 0 || q.From >= len(n.Peers) || q.From == n.ID || q.Cluster != strings.Join(n.Peers, ",") || q.Prev < 0 || q.Term < 1 || q.Commit < 0 {
			http.Error(w, "unavailable", 503)
			return
		}
		json.NewEncoder(w).Encode(receive(q))
	})
}
