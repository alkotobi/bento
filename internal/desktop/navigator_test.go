package desktop

import (
	"sync"
	"testing"
)

// fakeNavigator records the URLs passed to LoadURL.
type fakeNavigator struct {
	mu   sync.Mutex
	urls []string
}

func (f *fakeNavigator) LoadURL(url string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.urls = append(f.urls, url)
}

// TestLoadOnceLoadsExactlyOnce guards against the NativeView ready-callback
// reload loop: repeated invocations must not navigate a second time.
func TestLoadOnceLoadsExactlyOnce(t *testing.T) {
	nav := &fakeNavigator{}
	load := LoadOnce(nav, "http://127.0.0.1:8787/")

	for i := 0; i < 5; i++ {
		load()
	}

	if len(nav.urls) != 1 {
		t.Fatalf("LoadURL called %d times, want 1: %v", len(nav.urls), nav.urls)
	}
	if nav.urls[0] != "http://127.0.0.1:8787/" {
		t.Fatalf("LoadURL got %q", nav.urls[0])
	}
}
