package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/quhar/vanitygo"
)

var (
	confFile = flag.String("config", "/tmp/cnf.json", "path to config file, required")
	listen   = flag.String("listen", ":8090", "listen config")
)

func main() {
	flag.Parse()
	cnf, err := vanitygo.LoadConfig(*confFile)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	rd, err := vanitygo.New(cnf)
	if err != nil {
		log.Fatalf("Failed to create Redirector; %v", err)
	}
	http.HandleFunc("/", rd.Handler)
	log.Printf("Starting to listen on %q", *listen)
	log.Fatal(http.ListenAndServe(*listen, nil))
}
