package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
	"titandb/internal/api"
	"titandb/internal/kv"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:7801", "listen or target host:port")
	dir := flag.String("dir", "data", "database directory")
	flag.Parse()
	if flag.Arg(0) == "serve" {
		m := http.NewServeMux()
		store, err := kv.Open(*dir)
		if err != nil {
			log.Fatal(err)
		}
		api.Mount(m, store)
		server := http.Server{Addr: *addr, Handler: m, ReadTimeout: 5 * time.Second, WriteTimeout: 8 * time.Second, IdleTimeout: 30 * time.Second}
		log.Fatal(server.ListenAndServe())
	}
	c := kv.Command{Op: strings.ToUpper(flag.Arg(0)), Key: flag.Arg(1), Value: flag.Arg(2)}
	if c.Validate() != nil || flag.NArg() != 2+map[bool]int{true: 1}[c.Op == "SET"] {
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
