package update

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFastestRouteCachesFirstSuccessfulDownload(t *testing.T) {
	var slowHits, fastHits int
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slowHits++
		time.Sleep(300 * time.Millisecond)
		_, _ = w.Write([]byte("slow"))
	}))
	defer slow.Close()
	fast := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fastHits++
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
	if fastHits == 0 || slowHits == 0 {
		t.Fatalf("both routes should be probed: slow=%d fast=%d", slowHits, fastHits)
	}
	if got := readState().Route; got != fast.URL+"/" {
		t.Fatalf("cached route=%q want %q", got, fast.URL)
	}
}
