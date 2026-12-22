package main

import (
	"flag"
	"log"
	"net/http"
	"time"
	_ "time/tzdata"

	"github.com/aceberg/WatchYourLAN/internal/conf"
	"github.com/aceberg/WatchYourLAN/internal/gdb"
	"github.com/aceberg/WatchYourLAN/internal/routines"
	"github.com/aceberg/WatchYourLAN/internal/web"
)

func main() {
	dir := flag.String("d", "/data/WatchYourLAN", "SQLite directory")
	flag.Parse()
	c, err := conf.Read()
	if err != nil {
		log.Fatal(err)
	}
	db, err := gdb.Open(*dir)
	if err != nil {
		log.Fatal(err)
	}
	server := http.Server{Addr: c.Address, Handler: web.Handler(db, c.Password), ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	go routines.Run(db, c)
	log.Fatal(server.ListenAndServe())
}
