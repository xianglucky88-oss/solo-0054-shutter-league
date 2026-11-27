package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"shutterleague/internal/league"
	"shutterleague/internal/site"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8054", "local listen address")
	flag.Parse()
	server := &http.Server{Addr: *addr, Handler: site.Handler(league.NewGame()), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Shutter League at http://%s", *addr)
	log.Fatal(server.ListenAndServe())
}
