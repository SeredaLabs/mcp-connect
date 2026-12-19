package core

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	Connected = "Connected"
	Loaded    = "Tools loaded"
	Attention = "Needs attention"
	lease     = 15 * time.Second
)

type Event struct {
	At     time.Time
	Action string
	Issue  string `json:",omitempty"`
	Tool   string
	Failed bool
}
type sessionLog struct {
	Client, Endpoint, State string
	Events                  []Event
}
type Activity struct {
	Live    map[string]string
	History []ActivityRow
}
type ActivityRow struct {
	Client string
	Event
}

func ValidRoute(route string) bool            { return slices.Contains(ClientIDs, route) || route == "vscode" }
func endpointKey(c Connection) string         { return fmt.Sprintf("%x", sha256.Sum256([]byte(c.URL))) }
func (s *Store) activityDir(id string) string { return filepath.Join(s.Dir, "activity", id) }

// Each stdio process owns one snapshot. Concurrent clients never append to a
// shared file. A short lease handles crashes and clients killing subprocesses.
type recorder struct {
	mu            sync.Mutex
	log           sessionLog
	path          string
	name          string
	dirty, closed bool
	stop          chan struct{}
	done          chan struct{}
}

func (s *Store) startActivity(c Connection, route string) *recorder {
	if !idPattern.MatchString(c.ID) || (!ValidRoute(route) && route != "manual") {
		return nil
	}
	dir := s.activityDir(c.ID)
	if os.MkdirAll(dir, 0700) != nil {
		return nil
	}
	s.readActivity(c, true)
	a := &recorder{name: c.Name, path: filepath.Join(dir, NewID()+".json"), log: sessionLog{Client: route, Endpoint: endpointKey(c)}, stop: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(a.done)
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for n := 1; ; n++ {
			select {
			case <-a.stop:
				a.flush(true)
				return
			case <-tick.C:
				a.flush(n%5 == 0)
			}
		}
	}()
	return a
}
func (a *recorder) flush(heartbeat bool) {
	a.mu.Lock()
	dirty := a.dirty
	var data []byte
	if dirty {
		data, _ = json.Marshal(a.log)
		a.dirty = false
	}
	a.mu.Unlock()
	if dirty {
		// Do not recreate a deleted profile's directory.
		if err := replaceFile(a.path, data); err != nil {
			a.mu.Lock()
			a.dirty = true
			a.mu.Unlock()
		}
	} else if heartbeat {
		now := time.Now()
		_ = os.Chtimes(a.path, now, now)
	}
}
func (a *recorder) close(err error) {
	if a == nil {
		return
	}
	a.mu.Lock()
	a.append(Event{Action: "Session ended", Failed: err != nil, Issue: ConnectionIssue(err)}, "")
	a.closed = true
	a.mu.Unlock()
	close(a.stop)
	<-a.done
}
func (a *recorder) append(e Event, state string) {
	e.At = time.Now().UTC()
	a.log.State = state
	a.log.Events = append(a.log.Events, e)
	if len(a.log.Events) > 40 {
		a.log.Events = a.log.Events[1:]
	}
	a.dirty = true
}

var safeTool = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,100}$`)

func (a *recorder) record(e Event, state string) {
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return
	}
	if state == "keep" {
		state = a.log.State
	}
	if !safeTool.MatchString(e.Tool) {
		e.Tool = ""
	}
	a.append(e, state)
}
func (s *Store) Activity(c Connection) Activity { return s.readActivity(c, false) }
func (s *Store) readActivity(c Connection, prune bool) Activity {
	out := Activity{Live: map[string]string{}}
	if !idPattern.MatchString(c.ID) {
		return out
	}
	dir := s.activityDir(c.ID)
	files, _ := os.ReadDir(dir)
	type snapshot struct {
		path string
		at   time.Time
	}
	var inactive []snapshot
	key := endpointKey(c)
	for _, file := range files {
		if !file.Type().IsRegular() || !strings.HasSuffix(file.Name(), ".json") || !idPattern.MatchString(strings.TrimSuffix(file.Name(), ".json")) {
			continue
		}
		info, err := file.Info()
		if err != nil || info.Size() > 32768 {
			continue
		}
		path := filepath.Join(dir, file.Name())
		data, err := os.ReadFile(path)
		var log sessionLog
		if err != nil || json.Unmarshal(data, &log) != nil {
			continue
		}
		age := time.Since(info.ModTime())
		live := log.State != "" && age >= -lease && age < lease
		if !live {
			inactive = append(inactive, snapshot{path, info.ModTime()})
		}
		if prune || log.Endpoint != key {
			continue
		}
		if live {
			old := out.Live[log.Client]
			if old == "" || log.State == Loaded || old == Attention {
				out.Live[log.Client] = log.State
			}
		}
		// A coarse system clock can give consecutive replies the same timestamp.
		// Feed newest first so stable sorting preserves their session order.
		for _, e := range slices.Backward(log.Events) {
			out.History = append(out.History, ActivityRow{log.Client, e})
		}
	}
	if prune && len(inactive) > 19 {
		slices.SortFunc(inactive, func(a, b snapshot) int { return b.at.Compare(a.at) })
		for _, file := range inactive[19:] {
			_ = os.Remove(file.path)
		}
	}
	slices.SortStableFunc(out.History, func(a, b ActivityRow) int { return b.At.Compare(a.At) })
	if len(out.History) > 100 {
		out.History = out.History[:100]
	}
	return out
}

// Observe only replies delivered to the client. Never persist RPC payloads,
// request identifiers, server error text or credentials.
func (a *recorder) response(p pendingCall, data []byte, failed bool) {
	if a == nil {
		return
	}
	switch p.method {
	case "initialize":
		if failed {
			a.record(Event{Action: "Handshake failed", Failed: true, Issue: p.issue}, Attention)
		}
	case "tools/list":
		var result struct {
			Tools      []struct{}
			NextCursor string
		}
		if failed || json.Unmarshal(data, &result) != nil || result.Tools == nil {
			a.record(Event{Action: "Tool list failed", Failed: true, Issue: p.issue}, Attention)
		} else if result.NextCursor != "" {
			a.record(Event{Action: "Tool list page received"}, Connected)
		} else {
			a.record(Event{Action: "Tool list received"}, Loaded)
		}
	case "tools/call":
		var result struct{ IsError bool }
		failed = failed || json.Unmarshal(data, &result) != nil || result.IsError
		state := "keep"
		if p.issue != "" {
			state = Attention
		}
		a.record(Event{Action: "Tool call", Tool: p.tool, Failed: failed, Issue: p.issue}, state)
	}
}
