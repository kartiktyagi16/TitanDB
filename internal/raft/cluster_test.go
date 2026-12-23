package raft

import (
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
	"titandb/internal/kv"
)

type group []*Node

func startGroup(t *testing.T, size int) group {
	var ls []net.Listener
	var addrs []string
	for range size {
		l, e := net.Listen("tcp", "127.0.0.1:0")
		if e != nil {
			t.Fatal(e)
		}
		ls = append(ls, l)
		addrs = append(addrs, l.Addr().String())
	}
	var nodes group
	for i, l := range ls {
		network, e := NewNetwork(i, strings.Join(addrs, ","))
		if e != nil {
			t.Fatal(e)
		}
		n, e := Open(network, t.TempDir(), kv.New())
		if e != nil {
			t.Fatal(e)
		}
		m := http.NewServeMux()
		network.Mount(m, n.Receive)
		s := &http.Server{Handler: m}
		go s.Serve(l)
		t.Cleanup(func() { s.Close(); n.Close() })
		nodes = append(nodes, n)
	}
	// Force a first-round split vote before timers are started.
	for _, n := range nodes {
		n.net.isolated.Store(true)
		n.mu.Lock()
		n.elect()
		n.mu.Unlock()
	}
	for _, n := range nodes {
		n.net.isolated.Store(false)
		n.Start()
	}
	return nodes
}
func (g group) leader(t *testing.T) *Node {
	t.Helper()
	for deadline := time.Now().Add(6 * time.Second); time.Now().Before(deadline); {
		for _, n := range g {
			n.mu.Lock()
			ok := n.role == "leader" && n.commit > 0 && n.log[n.commit].Term == n.term && !n.net.isolated.Load()
			n.mu.Unlock()
			if ok {
				return n
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("no leader with committed entry")
	return nil
}
func TestMajority(t *testing.T) {
	g := startGroup(t, 5)
	a := g.leader(t)
	a.net.isolated.Store(true)
	for _, n := range g {
		if n != a {
			n.net.delay.Store(int64(15 * time.Millisecond))
			break
		}
	}
	b := g.leader(t)
	if a == b {
		t.Fatal("no failover")
	}
	a.net.isolated.Store(false)
	for range 150 {
		a.mu.Lock()
		ok := a.role == "follower" && a.commit >= 2
		a.mu.Unlock()
		if ok {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("old leader did not catch up")
}
func TestQuorumReads(t *testing.T) {
	g := startGroup(t, 3)
	a := g.leader(t)
	if _, e := a.Do(kv.Command{Op: "SET", Key: "x", Value: "before"}); e != nil {
		t.Fatal(e)
	}
	for _, n := range g {
		if n != a {
			n.net.isolated.Store(true)
		}
	}
	if _, e := a.Do(kv.Command{Op: "SET", Key: "x", Value: "lost"}); e != ErrTimeout {
		t.Fatal(e)
	}
	if _, e := a.Do(kv.Command{Op: "GET", Key: "x"}); e != ErrTimeout {
		t.Fatal(e)
	}
	a.net.isolated.Store(true)
	for _, n := range g {
		if n != a {
			n.net.isolated.Store(false)
		}
	}
	b := g.leader(t)
	r, e := b.Do(kv.Command{Op: "GET", Key: "x"})
	if e != nil || r.Value != "before" {
		t.Fatal(r, e)
	}
	a.net.isolated.Store(false)
	for range 100 {
		if a.Status().Applied == b.Status().Applied && a.Status().Role == "follower" {
			r, _ = a.db.Do(kv.Command{Op: "GET", Key: "x"})
			if r.Value == "before" {
				return
			}
		}
		time.Sleep(35 * time.Millisecond)
	}
	t.Fatal("divergent suffix")
}
