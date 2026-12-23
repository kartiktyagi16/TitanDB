package raft

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"titandb/internal/record"
)

// Each durable delta replaces the suffix after Keep, including any divergent tail.
type delta struct {
	ID                       int
	Cluster                  string
	Term, Vote, Commit, Keep int
	Tail                     []Entry
}

func (n *Node) recover(dir string) error {
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := record.Lock(filepath.Join(dir, "raft.log"))
	if e != nil {
		return e
	}
	n.file = f
	if e = record.DirSync(dir); e != nil {
		return e
	}
	empty := true
	e = record.Replay(f, func(p []byte) error {
		var d delta
		if e := json.Unmarshal(p, &d); e != nil {
			return e
		}
		if d.ID != n.net.ID || d.Cluster != strings.Join(n.net.Peers, ",") {
			return fmt.Errorf("node identity or membership changed")
		}
		if d.Keep < n.commit || d.Keep > n.last() || d.Term < n.term || d.Commit < n.commit || d.Commit > d.Keep+len(d.Tail) {
			return record.Corrupt
		}
		n.term, n.vote, n.commit = d.Term, d.Vote, d.Commit
		n.log = append(n.log[:d.Keep+1], d.Tail...)
		empty = false
		return nil
	})
	if e != nil {
		return e
	}
	if empty {
		n.persist(0)
	}
	return n.failed
}

// Called under the node lock. No response may grant a vote or acknowledge
// replication after a sync error.
func (n *Node) persist(keep int) bool {
	if n.failed != nil {
		return false
	}
	p, e := json.Marshal(delta{n.net.ID, strings.Join(n.net.Peers, ","), n.term, n.vote, n.commit, keep, n.log[keep+1:]})
	if e == nil && len(p) > record.Max {
		e = fmt.Errorf("journal record too large")
	}
	if e == nil {
		_, e = n.file.Write(record.Frame(p))
	}
	if e == nil {
		e = n.file.Sync()
	}
	if e != nil {
		n.fail(e)
		return false
	}
	return true
}
