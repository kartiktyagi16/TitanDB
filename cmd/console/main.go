// Command console serves the local dashboard and proxies a fixed set of routes.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

func main() {
	peers := flag.String("peers", "127.0.0.1:7801,127.0.0.1:7802,127.0.0.1:7803", "same order as voters")
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	flag.Parse()
	list := strings.Split(*peers, ",")
	m := http.NewServeMux()
	m.HandleFunc("GET /members", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(list) })
	for i, host := range list {
		u, err := url.Parse("http://" + host)
		if err != nil {
			log.Fatal(err)
		}
		prefix := fmt.Sprintf("/node/%d", i)
		proxy := httputil.NewSingleHostReverseProxy(u)
		proxy.Transport = &http.Transport{ResponseHeaderTimeout: 4 * time.Second}
		for _, p := range []string{"/status", "/metrics", "/kv", "/isolate"} {
			m.Handle(prefix+p, http.StripPrefix(prefix, proxy))
		}
	}
	m.Handle("/", http.FileServer(http.Dir("web/dist")))
	server := http.Server{Addr: *addr, Handler: m, ReadTimeout: 5 * time.Second, WriteTimeout: 6 * time.Second, IdleTimeout: 20 * time.Second}
	log.Fatal(server.ListenAndServe())
}
