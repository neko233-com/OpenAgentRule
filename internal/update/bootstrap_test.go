package update

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestFastestRouteCachesFirstSuccessfulDownload(t *testing.T) {
	var slowHits, fastHits atomic.Int32
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slowHits.Add(1)
		time.Sleep(300 * time.Millisecond)
		_, _ = w.Write([]byte("slow"))
	}))
	defer slow.Close()
	fast := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fastHits.Add(1)
		_, _ = w.Write([]byte("fast"))
	}))
	defer fast.Close()

	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LOCALAPPDATA", cache)
	t.Setenv("OAR_UPDATE_MIRRORS", slow.URL+","+fast.URL)
	route, err := SelectRoute([]string{slow.URL, fast.URL}, 500*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if route != fast.URL+"/" {
		t.Fatalf("route=%q, want fastest %q", route, fast.URL+"/")
	}
	if fastHits.Load() == 0 || slowHits.Load() == 0 {
		t.Fatalf("both routes should be probed: slow=%d fast=%d", slowHits.Load(), fastHits.Load())
	}
	if got := readState().Route; got != fast.URL+"/" {
		t.Fatalf("cached route=%q want %q", got, fast.URL)
	}
}
