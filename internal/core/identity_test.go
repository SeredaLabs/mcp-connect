package core

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestIdentityKeyCollision(t *testing.T) {
	id := NewID()
	name := "Склад Львів"
	r := RegistrationRequest{ID: id, Name: name, Enabled: true, Executable: filepath.Join(t.TempDir(), "app")}
	key := serverKey(name, id)
	if key != "sklad-lviv" {
		t.Fatal(key)
	}
	entries := map[string]Registration{key: {Command: "external"}}
	if _, err := planRegistration(entries, "codex", r); err == nil {
		t.Fatal("unsafe overwrite")
	}
	entries[key] = Registration{Command: r.Executable, Args: []string{"serve", id, "codex"}}
	r.Name = "Demo workspace"
	plan, err := planRegistration(entries, "codex", r)
	if err != nil || plan.done || plan.previous != key || plan.key != "demo-workspace" {
		t.Fatal(plan, err)
	}
	entries[id] = entries[key]
	if _, err := planRegistration(entries, "codex", r); err == nil {
		t.Fatal("ambiguous registration")
	}
}
func TestDesktopNameRoundtrip(t *testing.T) {
	f := desktopContractFixture(t)
	for _, name := range []string{"SmartLogistic DEV", "Склад Львів"} {
		f.request.Name = name
		if err := f.adapter.Set(context.Background(), f.request); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(f.snapshot(), serverKey(name, f.request.ID)) {
			t.Fatal("missing desktop name")
		}
	}
	f.request.Enabled = false
	if err := f.adapter.Set(context.Background(), f.request); err != nil {
		t.Fatal(err)
	}
}
func TestServerInfoPreservesCapabilities(t *testing.T) {
	var obj struct {
		ServerInfo struct {
			Title, Description string
			Icons              []struct{ Src string }
		}
		Capabilities map[string]any
		Extra        json.RawMessage
	}
	data := brandedResult([]byte(`{"serverInfo":{"name":"upstream"},"capabilities":{"tools":{}},"extra":123456789123456789}`), "Склад")
	if json.Unmarshal(data, &obj) != nil || obj.ServerInfo.Title != "Склад" || !strings.Contains(obj.ServerInfo.Description, "SeredaLabs") || len(obj.ServerInfo.Icons) != 1 || !strings.HasPrefix(obj.ServerInfo.Icons[0].Src, "data:image/png;base64,") || obj.Capabilities["tools"] == nil || string(obj.Extra) != "123456789123456789" {
		t.Fatal("handshake mismatch")
	}
}
