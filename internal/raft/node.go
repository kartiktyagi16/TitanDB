package raft

import (
	"errors"
	"log/slog"
	"math/rand/v2"
	"os"
	"sync"
	"time"
	"titandb/internal/kv"
)

type outcome struct {
	r kv.Result
	e error
}
type Node struct {
	mu                                  sync.Mutex
	net                                 *Network
	file                                *os.File
	db                                  kv.Engine
	term, vote, commit, applied, leader int
	log                                 []Entry // sentinel at index zero
	role                                string
	deadline                            time.Time
	next, matched                       []int
	wake                                []chan struct{}
	pending                             map[int]chan outcome
	failed                              error
	stop                                chan struct{}
}

var ErrLeader = errors.New("leader required or leadership changed")

func Open(net *Network, dir string, db kv.Engine) (*Node, error) {
	size := len(net.Peers)
	n := &Node{net: net, db: db, role: "follower", leader: -1, vote: -1, log: []Entry{{}}, next: make([]int, size), matched: make([]int, size), wake: make([]chan struct{}, size), pending: make(map[int]chan outcome), stop: make(chan struct{})}
	for i := range n.wake {
		n.wake[i] = make(chan struct{}, 1)
	}
	if e := n.recover(dir); e != nil {
		if n.file != nil {
			n.file.Close()
		}
		return nil, e
	}
	n.apply()
	if n.failed != nil {
		n.file.Close()
		return nil, n.failed
	}
	n.reset()
	return n, nil
}
func (n *Node) last() int { return len(n.log) - 1 }
func (n *Node) reset() {
	n.deadline = time.Now().Add(time.Duration(480+rand.IntN(420)) * time.Millisecond)
}
func (n *Node) cancel(e error) {
	for i, ch := range n.pending {
		ch <- outcome{e: e}
		delete(n.pending, i)
	}
}
func (n *Node) fail(e error) { n.failed = e; n.role = "failed"; n.cancel(e) }
func (n *Node) Close() {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.file != nil {
		close(n.stop)
		n.fail(os.ErrClosed)
		n.file.Close()
		n.file = nil
	}
}
func (n *Node) follow(term, leader int) {
	n.cancel(ErrLeader)
	n.role = "follower"
	n.leader = leader
	if term > n.term {
		n.term = term
		n.vote = -1
		n.persist(n.last())
	}
}
func (n *Node) apply() {
	for n.applied < n.commit && n.failed == nil {
		i := n.applied + 1
		c := n.log[i].Command
		var r kv.Result
		var e error
		if c.Op != "" {
			r, e = n.db.Do(c)
		}
		if e != nil {
			n.fail(e)
			return
		}
		n.applied = i
		if ch := n.pending[i]; ch != nil {
			ch <- outcome{r: r}
			delete(n.pending, i)
		}
	}
}
func (n *Node) Receive(q Request) Reply {
	n.mu.Lock()
	defer n.mu.Unlock()
	if q.Term < n.term || n.failed != nil {
		return Reply{n.term, false}
	}
	if q.Term > n.term {
		n.follow(q.Term, -1)
	}
	reject := Reply{n.term, false}
	if n.failed != nil {
		return reject
	}
	if q.Vote {
		last := n.log[n.last()].Term
		if (n.vote != -1 && n.vote != q.From) || q.PrevTerm < last || q.PrevTerm == last && q.Prev < n.last() {
			return reject
		}
		n.vote = q.From
		n.reset()
		return Reply{n.term, n.persist(n.last())}
	}
	n.follow(q.Term, q.From)
	n.reset()
	if q.Prev > n.last() || n.log[q.Prev].Term != q.PrevTerm {
		return reject
	}
	keep := n.last()
	changed := false
	for j, entry := range q.Entries {
		i := q.Prev + 1 + j
		if i <= n.last() && n.log[i].Term == entry.Term {
			continue
		}
		if i <= n.commit {
			return reject
		}
		keep = i - 1
		n.log = append(n.log[:i], q.Entries[j:]...)
		changed = true
		break
	}
	// Only the prefix proven to match this RPC may be applied.
	if c := min(q.Commit, q.Prev+len(q.Entries)); c > n.commit {
		n.commit = c
		changed = true
	}
	if changed {
		if !n.persist(keep) {
			return reject
		}
		n.apply()
	}
	return Reply{n.term, n.failed == nil}
}
func (n *Node) notify() {
	for i, ch := range n.wake {
		if i != n.net.ID {
			select {
			case ch <- struct{}{}:
			default:
			}
		}
	}
}
func (n *Node) Start() {
	for i := range n.wake {
		if i != n.net.ID {
			go n.worker(i)
		}
	}
	go func() {
		tick := time.NewTicker(80 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-n.stop:
				return
			case <-tick.C:
				n.mu.Lock()
				if n.failed == nil && !n.net.isolated.Load() {
					if n.role == "leader" {
						n.notify()
					} else if time.Now().After(n.deadline) {
						n.elect()
					}
				}
				n.mu.Unlock()
			}
		}
	}()
}
func (n *Node) elect() {
	n.term++
	n.role = "candidate"
	n.leader = -1
	n.vote = n.net.ID
	n.reset()
	if !n.persist(n.last()) {
		return
	}
	q := Request{Term: n.term, Vote: true, Prev: n.last(), PrevTerm: n.log[n.last()].Term}
	votes := 1
	for id := range n.net.Peers {
		if id == n.net.ID {
			continue
		}
		go func() {
			a, e := n.net.Send(id, q)
			if e != nil {
				return
			}
			n.mu.Lock()
			defer n.mu.Unlock()
			if n.failed != nil {
				return
			}
			if a.Term > n.term {
				n.follow(a.Term, -1)
				return
			}
			if n.role != "candidate" || n.term != q.Term || !a.OK || a.Term != q.Term {
				return
			}
			votes++
			if votes > len(n.net.Peers)/2 {
				n.role = "leader"
				slog.Info("leader elected", "id", n.net.ID, "term", n.term)
				n.leader = n.net.ID
				clear(n.matched)
				for i := range n.next {
					n.next[i] = n.last() + 1
				}
				// A current-term entry also commits inherited entries.
				n.log = append(n.log, Entry{Term: n.term})
				if n.persist(n.last() - 1) {
					n.notify()
				}
			}
		}()
	}
}
func (n *Node) worker(id int) {
	for {
		select {
		case <-n.stop:
			return
		case <-n.wake[id]:
			for n.replicate(id) {
			}
		}
	}
}

// Exactly one in-flight append per follower. Never hold the lock during HTTP.
func (n *Node) replicate(id int) bool {
	n.mu.Lock()
	if n.role != "leader" || n.failed != nil {
		n.mu.Unlock()
		return false
	}
	first := n.next[id]
	end := min(first+8, len(n.log))
	q := Request{Term: n.term, Prev: first - 1, PrevTerm: n.log[first-1].Term, Commit: n.commit, Entries: append([]Entry(nil), n.log[first:end]...)}
	n.mu.Unlock()
	a, e := n.net.Send(id, q)
	if e != nil {
		return false
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.failed != nil {
		return false
	}
	if a.Term > n.term {
		n.follow(a.Term, -1)
		return false
	}
	if n.role != "leader" || q.Term != n.term || a.Term != n.term {
		return false
	}
	if !a.OK {
		if first <= 1 {
			return false
		}
		n.next[id]--
		return true
	}
	n.next[id] = end
	n.matched[id] = end - 1
	for i := n.last(); i > n.commit && n.log[i].Term == n.term; i-- {
		count := 1
		for peer, m := range n.matched {
			if peer != n.net.ID && m >= i {
				count++
			}
		}
		if count > len(n.net.Peers)/2 {
			n.commit = i
			if n.persist(n.last()) {
				n.apply()
				n.notify()
			}
			break
		}
	}
	return end < len(n.log)
}
