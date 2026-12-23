package raft

import (
	"testing"
	"titandb/internal/kv"
)

func TestVoteAndConflicts(t *testing.T) {
	d := t.TempDir()
	net, _ := NewNetwork(0, "localhost:1,localhost:2,localhost:3")
	open := func() *Node {
		n, e := Open(net, d, kv.New())
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	n := open()
	if !n.Receive(Request{Term: 1, From: 1, Vote: true}).OK {
		t.Fatal("vote")
	}
	n.Close()
	n = open()
	defer n.Close()
	if n.Receive(Request{Term: 1, From: 2, Vote: true}).OK {
		t.Fatal("double vote")
	}
	if !n.Receive(Request{Term: 1, From: 1, Entries: []Entry{{Term: 1}, {Term: 1}}, Commit: 1}).OK {
		t.Fatal("append")
	}
	if n.Receive(Request{Term: 2, From: 2, Vote: true}).OK {
		t.Fatal("stale log")
	}
	if n.Receive(Request{Term: 2, From: 2, Entries: []Entry{{Term: 2}}}).OK {
		t.Fatal("overwrote commit")
	}
	if !n.Receive(Request{Term: 2, From: 2, Prev: 1, PrevTerm: 1, Entries: []Entry{{Term: 2}}, Commit: 2}).OK || n.log[2].Term != 2 || n.applied != 2 {
		t.Fatal("repair")
	}
	if n.Receive(Request{Term: 1, From: 1}).OK {
		t.Fatal("stale leader")
	}
}
