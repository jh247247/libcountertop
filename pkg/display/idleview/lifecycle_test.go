package idleview

import (
	"testing"
	"time"

	"github.com/ygelfand/libcountertop/pkg/display/shell"
	"github.com/ygelfand/libcountertop/pkg/media/photos"
	"github.com/ygelfand/libcountertop/pkg/settings/schema"
)

type countingSource int

func (s *countingSource) Next() (photos.Picture, bool) {
	*s++
	return photos.Picture{}, false
}

func TestWallpaperHandoffDoesNotConsumeAnotherPair(t *testing.T) {
	slot := schema.IdleVisual{Kind: schema.IdlePhotos}
	cfg := Settings{Idle: schema.Idle{First: slot, Second: slot}}
	var source countingSource
	v := New(Dependencies{
		Read:   func() Settings { return cfg },
		Shell:  shell.New(),
		Photos: &source,
	})
	v.Keep(1280, 800, true)
	v.turnPhotos(cfg, time.Now())
	v.Close()
	if source != 0 {
		t.Fatalf("consumed %d extra photos on handoff", source)
	}
	v.Keep(1280, 800, false)
	v.turnPhotos(cfg, time.Now())
	v.Close()
	if source != 2 {
		t.Fatalf("standalone saver requested %d photos, want 2", source)
	}
}

func TestCloseJoinsAndAllowsReopen(t *testing.T) {
	v := New(Dependencies{Read: func() Settings { return Settings{} }, Shell: shell.New()})
	for range 2 {
		v.Keep(100, 100, false)
		v.Close()
		v.mu.Lock()
		running := v.running
		v.mu.Unlock()
		if running {
			t.Fatal("worker still running after Close")
		}
	}
}
