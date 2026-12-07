// Package desktop holds host-side wiring helpers for the NativeView desktop entry
// point. It depends on no NativeView bindings so the logic can be unit tested
// without the native shared library.
package desktop

import "sync"

// Navigator loads a URL into a host window. It is satisfied by the NativeView
// window type but declared as a minimal interface so navigation logic is testable
// without the native dependency.
type Navigator interface {
	// LoadURL navigates the host window to url.
	LoadURL(url string)
}

// LoadOnce returns a function that navigates nav to url on its first invocation
// and is a no-op on every later invocation. NativeView fires its ready callback
// after every finished navigation, so navigating unconditionally from that
// callback reloads the frontend in an endless loop (visible as constant
// blinking); the returned guard ensures the entry URL is loaded exactly once.
func LoadOnce(nav Navigator, url string) func() {
	var once sync.Once
	return func() {
		once.Do(func() { nav.LoadURL(url) })
	}
}
