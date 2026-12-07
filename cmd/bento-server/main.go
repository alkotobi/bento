// Package main starts the local HTTP development transport for the Vue project
// shell. The server binds loopback only and delegates all application work to
// the shared app and protocol dispatcher.
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"bento/internal/app"
	"bento/internal/logx"
	"bento/internal/transport"
)

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

func main() {
	addr := flag.String("addr", "127.0.0.1:8787", "loopback HTTP listen address")
	flag.Parse()

	a := app.New(systemClock{}, logx.Nop{})
	mux := http.NewServeMux()
	mux.Handle("/assets/", transport.NewAssetHandler(a.AssetBytes))
	mux.Handle("/", transport.NewHTTPHandler(a.Dispatcher()))
	log.Printf("Bento development server listening on http://%s", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}
