//go:build nativeview

// Package main launches the Bento Vue frontend in a NativeView desktop window.
// The Go application core remains host-independent; NativeView is only a
// presentation host over the existing loopback HTTP/RPC transport.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	nativeview "github.com/GroupMerhab/nativeView/bindings/go"

	"bento/internal/app"
	"bento/internal/desktop"
	"bento/internal/logx"
	"bento/internal/transport"
)

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

func main() {
	runtime.LockOSThread()

	addr := flag.String("addr", "127.0.0.1:8787", "loopback HTTP listen address")
	frontend := flag.String("frontend", "web/dist", "built Vue frontend directory")
	flag.Parse()

	directory, err := filepath.Abs(*frontend)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(directory, "index.html")); err != nil {
		log.Fatalf("built frontend not found at %s: %v", directory, err)
	}

	application := app.New(systemClock{}, logx.Nop{})
	rpcHandler := transport.NewHTTPHandler(application.Dispatcher())
	mux := http.NewServeMux()
	mux.Handle("/rpc", rpcHandler)
	mux.Handle("/healthz", rpcHandler)
	fileServer := http.FileServer(http.Dir(directory))
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		fileServer.ServeHTTP(w, r)
	}))

	// Bind synchronously so the frontend URL is reachable the moment the window
	// navigates; a background ListenAndServe could still be starting up.
	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	go func() {
		if err := http.Serve(listener, mux); err != nil {
			log.Fatal(err)
		}
	}()

	nativeApp, err := nativeview.NewApp()
	if err != nil {
		log.Fatal(err)
	}
	window, err := nativeApp.CreateWindow(nativeview.WindowConfig{
		Title: "Bento", Width: 1280, Height: 820, MinWidth: 720, MinHeight: 480,
		Resizable: true, DevTools: true,
	})
	if err != nil {
		nativeApp.Destroy()
		log.Fatal(err)
	}

	// NativeView fires OnReady after every finished navigation, so navigating from
	// it reloads the UI in an endless loop (visible as blinking). It also may not
	// fire for about:blank on some WebKit builds, which left the window blank when
	// loading relied on it alone. Load the frontend explicitly and exactly once;
	// OnReady stays as a fallback and later ready callbacks are ignored.
	loadFrontend := desktop.LoadOnce(window, fmt.Sprintf("http://%s/", *addr))
	window.OnReady(func(_ *nativeview.Window) {
		loadFrontend()
	})
	window.OnClose(func(_ *nativeview.Window) {
		nativeApp.Quit()
	})
	loadFrontend()
	window.Show()
	nativeApp.Run()
	nativeApp.Destroy()
}
