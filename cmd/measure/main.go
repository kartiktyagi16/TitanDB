// Command measure runs an identical disk workload against two revisions.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"sort"
	"strings"
	"time"
	"titandb/internal/kv"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

type result struct {
	Workload            string
	Ops, Bytes          int
	P50, P95, P99, Rate float64
	Allocated           uint64
}

func run(mode string) result {
	dir, e := os.MkdirTemp("", "measure")
	check(e)
	defer os.RemoveAll(dir)
	s, e := kv.Open(dir)
	check(e)
	defer s.Close()
	if c, ok := any(s).(interface{ Cache(int) }); ok {
		c.Cache(256)
	}
	v := strings.Repeat("x", 1024)
	for i := 0; i < 1100; i++ {
		_, e = s.Do(kv.Command{Op: "SET", Key: fmt.Sprint(i), Value: v})
		check(e)
	}
	const count = 16000
	size := 1
	if mode == "Batch 16" {
		size = 16
	}
	var times []float64
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	start := time.Now()
	for i := 0; i < count; i += size {
		cs := make([]kv.Command, size)
		for j := range cs {
			cs[j] = kv.Command{Op: "SET", Key: fmt.Sprint(2000 + (i+j)%256), Value: v}
		}
		if mode == "Hot reads" {
			cs[0] = kv.Command{Op: "GET", Key: fmt.Sprint(i % 64)}
		}
		t := time.Now()
		if batch, ok := any(s).(interface{ Batch([]kv.Command) error }); ok && size > 1 {
			check(batch.Batch(cs))
		} else {
			for _, c := range cs {
				r, e := s.Do(c)
				check(e)
				if !r.Found {
					panic("missing key")
				}
			}
		}
		times = append(times, float64(time.Since(t).Nanoseconds())/1000)
	}
	rate := count / time.Since(start).Seconds()
	runtime.ReadMemStats(&after)
	sort.Float64s(times)
	p := func(q int) float64 { return times[(len(times)*q-1)/100] }
	bytes := 0
	files, e := os.ReadDir(dir)
	check(e)
	for _, f := range files {
		st, e := os.Stat(filepath.Join(dir, f.Name()))
		check(e)
		bytes += int(st.Size())
	}
	return result{mode, count, bytes, p(50), p(95), p(99), rate, after.TotalAlloc - before.TotalAlloc}
}
func main() {
	f, e := os.Create("cpu.prof")
	check(e)
	check(pprof.StartCPUProfile(f))
	check(json.NewEncoder(os.Stdout).Encode([]result{run("Hot reads"), run("Sync writes"), run("Batch 16")}))
	pprof.StopCPUProfile()
	f.Close()
	f, e = os.Create("heap.prof")
	check(e)
	check(pprof.WriteHeapProfile(f))
	f.Close()
}
