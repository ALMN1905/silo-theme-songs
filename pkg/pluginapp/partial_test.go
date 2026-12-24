package pluginapp

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// failItem makes every catalog detail read of one item answer HTTP 500.
func failItem(silo *fakeSilo, id string) {
	silo.mu.Lock()
	defer silo.mu.Unlock()
	silo.failed = "/catalog/items/" + id
}

func TestUnreadItemMakesPartialRunAndIsRetried(t *testing.T) {
	ctx := context.Background()
	silo := newFakeSilo(t, "movies")
	silo.addMovie("movie:1", "First")
	silo.addMovie("movie:2", "Second")
	silo.addMovie("movie:3", "Third")
	p := &fakeProvider{staged: stagedAudio(t)}
	s, cfg := newTestServer(t, silo, p, nil)
	if e := s.ConfigureLocal(ctx, cfg); e != nil {
		t.Fatal(e)
	}
	failItem(silo, "movie:2")
	r := s.Execute(ctx, "sync", nil)
	if r.Downloaded != 2 || !r.Partial || r.State != "needs_attention" || len(r.Errors) != 1 || !strings.Contains(r.Errors[0], "1 of 3 items in library Library") {
		t.Fatalf("partial run: %+v", r)
	}
	i := slices.IndexFunc(r.Rows, func(row Row) bool { return row.Action == "read_failed" })
	if i < 0 || r.Rows[i].ItemID != "movie:2" || r.Rows[i].Item != "Second" || r.Rows[i].Reason != "GET /catalog/items/{id}: Silo read returned HTTP 500" {
		t.Fatalf("rows %+v", r.Rows)
	}
	saved, _ := readSchedule(cfg.StateDir)
	if !slices.Equal(saved.Known["lib"], []string{"movie:1", "movie:3"}) {
		t.Fatalf("known items %v", saved.Known["lib"])
	}
	silo.mu.Lock()
	silo.failed = ""
	silo.mu.Unlock()
	r = s.Execute(ctx, "sync", map[string][]string{"lib": {"movie:2"}})
	if r.Downloaded != 1 || r.Partial || r.State != "complete" {
		t.Fatalf("retry: %+v", r)
	}
}

// An unread item's video is unknown to the resolver, so an item that shares
// its folder must not get a theme there.
func TestFolderSharedWithUnreadItemIsRefused(t *testing.T) {
	ctx := context.Background()
	silo := newFakeSilo(t, "movies")
	first := silo.addMovie("movie:1", "First")
	second := silo.addMovie("movie:2", "Second")
	shared := filepath.Join(first.dir, "other.mkv")
	if e := os.Rename(second.videos[0].path, shared); e != nil {
		t.Fatal(e)
	}
	second.videos[0].path, second.dir = shared, first.dir
	p := &fakeProvider{staged: stagedAudio(t)}
	s, cfg := newTestServer(t, silo, p, nil)
	if e := s.ConfigureLocal(ctx, cfg); e != nil {
		t.Fatal(e)
	}
	failItem(silo, "movie:2")
	r := s.Execute(ctx, "sync", nil)
	if r.Downloaded != 0 || p.calls.Load() != 0 || !slices.ContainsFunc(r.Rows, func(row Row) bool {
		return row.ItemID == "movie:1" && row.Action == "refused" && strings.Contains(row.Reason, "unknown video")
	}) {
		t.Fatalf("shared folder: %+v", r)
	}
}

func TestRequestTimeoutSetting(t *testing.T) {
	cfg, e := parseSettings(map[string]any{"api_key": "key", "request_timeout_seconds": float64(45)})
	if e != nil || cfg.requestTimeout() != 45*time.Second {
		t.Fatalf("%v %v", cfg.requestTimeout(), e)
	}
	cfg.StateDir = t.TempDir()
	for seconds, ok := range map[int]bool{0: true, 10: true, 300: true, 9: false, -1: false, 301: false} {
		cfg.RequestTimeout = seconds
		if e := cfg.Validate(); (e == nil) != ok {
			t.Errorf("%d seconds: %v", seconds, e)
		}
	}
	if cfg = Defaults(); cfg.requestTimeout() != 30*time.Second {
		t.Fatalf("default %v", cfg.requestTimeout())
	}
}
