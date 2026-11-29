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
	statePath := flag.String("state", "shutter-league.json", "path of the durable league results file")
	flag.Parse()
	store, err := league.NewFileStore(*statePath)
	if err != nil {
		log.Fatal(err)
	}
	game, err := league.NewGame(store)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: *addr, Handler: site.Handler(game), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Shutter League at http://%s (results in %s)", *addr, *statePath)
	log.Fatal(server.ListenAndServe())
}
