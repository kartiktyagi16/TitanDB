package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"titandb/internal/api"
	"titandb/internal/kv"
	"titandb/internal/raft"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	addr := flag.String("addr", "127.0.0.1:7801", "listen or target host:port")
	dir := flag.String("dir", "data", "database directory")
	id := flag.Int("id", 0, "zero-based member id")
	peers := flag.String("peers", "", "ordered, comma-separated addresses")
	demo := flag.Bool("demo", false, "enable local isolation endpoint")
	cache := flag.Int("cache", 256, "disk cache slots, 0 to disable")
	flag.Parse()
	if flag.Arg(0) == "serve" {
		m := http.NewServeMux()
		if *peers == "" {
			if _, e := os.Stat(filepath.Join(*dir, "raft.log")); !os.IsNotExist(e) {
				log.Fatal("use cluster flags for a cluster directory")
			}
		}
		if *peers != "" {
			*dir = filepath.Clean(*dir)
			if _, e := os.Stat(filepath.Join(*dir, "store.wal")); !os.IsNotExist(e) {
				log.Fatal("use a fresh cluster directory")
			}
		}
		path := *dir
		if *peers != "" {
			path = filepath.Join(*dir, "state")
		}
		store, err := kv.Open(path)
		if err != nil {
			log.Fatal(err)
		}
		if *cache < 0 || *cache > 4096 {
			log.Fatal("cache must be 0..4096")
		}
		store.Cache(*cache)
		var engine kv.Engine = store
		if *peers != "" {
			network, err := raft.NewNetwork(*id, *peers)
			if err != nil {
				log.Fatal(err)
			}
			node, err := raft.Open(network, *dir, store)
			if err != nil {
				log.Fatal(err)
			}
			node.Mount(m, *demo)
			node.Start()
			engine = node
		}
		api.Mount(m, engine)
		slog.Info("node listening", "address", *addr, "id", *id, "clustered", *peers != "")
		server := http.Server{Addr: *addr, Handler: m, ReadTimeout: 5 * time.Second, WriteTimeout: 8 * time.Second, IdleTimeout: 30 * time.Second}
		log.Fatal(server.ListenAndServe())
	}
	c := kv.Command{Op: strings.ToUpper(flag.Arg(0)), Key: flag.Arg(1), Value: flag.Arg(2)}
	want := 2
	if c.Op == "SET" {
		want = 3
	}
	if c.Validate() != nil || flag.NArg() != want {
		log.Fatal("usage: titan [flags] serve | GET/EXISTS/DELETE key | SET key value")
	}
	body, _ := json.Marshal(c)
	client := http.Client{Timeout: 6 * time.Second}
	resp, e := client.Post("http://"+*addr+"/kv", "application/json", bytes.NewReader(body))
	if e != nil {
		log.Fatal(e)
	}
	defer resp.Body.Close()
	p, e := io.ReadAll(resp.Body)
	if e != nil {
		log.Fatal(e)
	}
	if resp.StatusCode != 200 {
		log.Fatal(string(p))
	}
	fmt.Print(string(p))
}
