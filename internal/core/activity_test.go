package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestConcurrentActivityPrivacyAndLifecycle(t *testing.T) {
	s := &Store{Dir: t.TempDir(), Vault: &memoryVault{}}
	c := Connection{ID: NewID(), URL: "https://private.example.invalid/mcp", Name: "Hidden", Enabled: true}
	if err := s.Write([]Connection{c}); err != nil {
		t.Fatal(err)
	}
	a := s.startActivity(c, "codex")
	b := s.startActivity(c, "claude-desktop")
	a.record(Event{Action: "Session connected"}, Connected)
	b.response(pendingCall{method: "tools/list"}, []byte(`{"tools":[{"name":"private"}],"nextCursor":"secret"}`), false)
	b.flush(false)
	a.flush(false)
	if x := s.Activity(c); x.Live["claude-desktop"] != Connected || x.Live["codex"] != Connected {
		t.Fatal(x)
	}
	b.response(pendingCall{method: "tools/list"}, []byte(`{"tools":[]}`), false)
	b.response(pendingCall{method: "tools/call", tool: "echo"}, []byte(`{"isError":true,"content":[{"text":"secret"}]}`), false)
	b.flush(false)
	if x := s.Activity(c); x.Live["claude-desktop"] != Loaded || !x.History[0].Failed || x.History[0].Tool != "echo" {
		t.Fatal(x)
	}
	raw, err := os.ReadFile(b.path)
	if err != nil || strings.Contains(string(raw), "private") || strings.Contains(string(raw), "secret") {
		t.Fatal(err, string(raw))
	}
	timestamp := time.Now().Add(-2 * lease)
	if err = os.Chtimes(a.path, timestamp, timestamp); err != nil {
		t.Fatal(err)
	}
	if s.Activity(c).Live["codex"] != "" {
		t.Fatal("stale session")
	}
	other := c
	other.URL += "/other"
	if len(s.Activity(other).History) > 0 {
		t.Fatal("cross endpoint")
	}
	a.close(nil)
	b.close(nil)
	if len(s.Activity(c).Live) > 0 {
		t.Fatal("live after close")
	}
	if err = s.Remove(c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(s.activityDir(c.ID)); !os.IsNotExist(err) {
		t.Fatal("logs retained")
	}
}
func TestActivityEqualTimestampsNewestFirst(t *testing.T) {
	s := &Store{Dir: t.TempDir()}
	c := Connection{ID: NewID()}
	a := s.startActivity(c, "manual")
	defer a.close(nil)
	at := time.Now().UTC()
	a.mu.Lock()
	a.log.Events = []Event{{At: at, Action: "Tool list received"}, {At: at, Action: "Tool call", Tool: "echo"}}
	a.dirty = true
	a.mu.Unlock()
	a.flush(false)
	if h := s.Activity(c).History; len(h) != 2 || h[0].Tool != "echo" || h[1].Action != "Tool list received" {
		t.Fatal(h)
	}
}

func TestActivityHistoryBound(t *testing.T) {
	s := &Store{Dir: t.TempDir()}
	c := Connection{ID: NewID()}
	for range 23 {
		a := s.startActivity(c, "manual")
		for range 45 {
			a.record(Event{Action: "Tool call"}, "keep")
		}
		a.close(nil)
	}
	files, _ := filepath.Glob(filepath.Join(s.activityDir(c.ID), "*.json"))
	if len(files) != 20 || len(s.Activity(c).History) != 100 {
		t.Fatal(len(files))
	}
}
func TestTaggedRegistrationUpgrade(t *testing.T) {
	for _, fixture := range []*adapterContractFixture{codexContractFixture(t), claudeContractFixture(t)} {
		r := fixture.request
		fixture.seed(Registration{Command: r.Executable, Args: []string{"serve", r.ID}})
		r.UpgradeRoute = true
		if err := fixture.adapter.Set(context.Background(), r); err != nil {
			t.Fatal(err)
		}
		v, _, err := fixture.adapter.Read(r.ID)
		if err != nil || len(v.Args) != 3 || v.Args[2] != fixture.adapter.ID() {
			t.Fatal(v, err)
		}
	}
}
