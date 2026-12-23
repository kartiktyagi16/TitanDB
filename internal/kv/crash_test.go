package kv

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestKill(t *testing.T) {
	if d := os.Getenv("TITAN_TEST_CHILD"); d != "" {
		s, e := Open(d)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.Do(Command{"SET", "k", "durable"}); e != nil {
			t.Fatal(e)
		}
		fmt.Println("ack")
		time.Sleep(time.Minute)
		return
	}
	d := t.TempDir()
	p := exec.Command(os.Args[0], "-test.run=^TestKill$")
	p.Env = append(os.Environ(), "TITAN_TEST_CHILD="+d)
	out, _ := p.StdoutPipe()
	if e := p.Start(); e != nil {
		t.Fatal(e)
	}
	line, _ := bufio.NewReader(out).ReadString('\n')
	e := p.Process.Kill()
	p.Wait()
	if line != "ack\n" || e != nil {
		t.Fatal(line, e)
	}
	f, _ := os.OpenFile(filepath.Join(d, "store.wal"), os.O_APPEND|os.O_WRONLY, 0)
	f.Write([]byte("TDB"))
	f.Close()
	s, e := Open(d)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	r, e := s.Do(Command{"GET", "k", ""})
	if e != nil || r.Value != "durable" {
		t.Fatal(r, e)
	}
}
func TestCorrupt(t *testing.T) {
	d := t.TempDir()
	b := encode("k", item{"v", false})
	b[len(b)-1] ^= 1
	if e := os.WriteFile(filepath.Join(d, "store.wal"), b, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := Open(d); e == nil {
		t.Fatal("accepted corruption")
	}
}
