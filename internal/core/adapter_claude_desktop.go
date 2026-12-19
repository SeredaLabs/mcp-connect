package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func findClaudeDesktop() string {
	home, _ := os.UserHomeDir()
	var paths []string
	switch runtime.GOOS {
	case "darwin":
		paths = []string{"/Applications/Claude.app", filepath.Join(home, "Applications", "Claude.app")}
	case "windows":
		if root := os.Getenv("LOCALAPPDATA"); root != "" {
			paths = []string{filepath.Join(root, "AnthropicClaude", "Claude.exe"), filepath.Join(root, "Programs", "Claude", "Claude.exe"), filepath.Join(root, "Microsoft", "WindowsApps", "Claude.exe")}
		}
	default:
		if p, e := exec.LookPath("claude-desktop"); e == nil {
			return p
		}
	}
	for _, p := range paths {
		if _, e := os.Stat(p); e == nil {
			return p
		}
	}
	// A pre-existing desktop configuration supports nonstandard app locations.
	if dir, e := os.UserConfigDir(); e == nil {
		p := filepath.Join(dir, "Claude", "claude_desktop_config.json")
		if _, e = os.Stat(p); e == nil {
			return p
		}
	}
	return ""
}

// Claude Desktop has no registration CLI. Update only our owned mcpServers key
// while retaining all other JSON values, and reject malformed/concurrently
// modified files. There are no credentials in the entry written here.
func (i *ClaudeDesktopAdapter) setDesktop(request RegistrationRequest) error {
	id, on, executable := request.ID, request.Enabled, request.Executable
	path := i.configPath
	if path == "" {
		return errors.New("Claude Desktop configuration path is unavailable")
	}
	original, e := i.readFile(path)
	missing := os.IsNotExist(e)
	if e != nil && !missing {
		return errors.New("Cannot read Claude Desktop configuration")
	}
	doc := map[string]json.RawMessage{}
	servers := map[string]json.RawMessage{}
	if !missing {
		if json.Unmarshal(original, &doc) != nil || doc == nil {
			return errors.New("Claude Desktop configuration is not a JSON object; nothing changed")
		}
		if raw, ok := doc["mcpServers"]; ok {
			if json.Unmarshal(raw, &servers) != nil || servers == nil {
				return errors.New("Claude Desktop mcpServers must be an object; nothing changed")
			}
		}
	}
	entries := map[string]Registration{}
	for key, raw := range servers {
		var r desktopRegistration
		_ = json.Unmarshal(raw, &r)
		entries[key] = Registration(r)
	}
	oldKey, err := registrationKey(entries, id, i.ID())
	if err != nil {
		return err
	}
	key, err := newKey(entries, oldKey, request)
	if err != nil {
		return err
	}
	if raw, exists := servers[oldKey]; exists {
		var r desktopRegistration
		if json.Unmarshal(raw, &r) != nil || !ownedBy(Registration(r), id, "claude-desktop") {
			return errors.New("Refusing to modify an external Claude Desktop MCP entry")
		}
	}
	if on {
		if !filepath.IsAbs(executable) {
			return errors.New("Application path must be absolute")
		}
		b, _ := json.Marshal(desktopRegistration{Command: executable, Args: []string{"serve", id, "claude-desktop"}})
		delete(servers, oldKey)
		servers[key] = b
	} else {
		delete(servers, oldKey)
	}
	b, _ := json.Marshal(servers)
	doc["mcpServers"] = b
	updated, e := json.MarshalIndent(doc, "", "  ")
	if e != nil {
		return e
	}
	updated = append(updated, '\n')
	current, e := i.readFile(path)
	if missing {
		if e == nil || !os.IsNotExist(e) {
			return errors.New("Claude Desktop configuration changed; retry")
		}
	} else if e != nil || !bytes.Equal(current, original) {
		return errors.New("Claude Desktop configuration changed; retry")
	}
	if e = i.writeFile(path, updated); e != nil {
		return errors.New("Cannot save Claude Desktop configuration")
	}
	r, exists, e := i.Read(id)
	if e != nil {
		return e
	}
	if on && (!exists || !ownedBy(r, id, "claude-desktop") || len(r.Args) != 3 || !samePath(r.Command, executable)) {
		return errors.New("Claude Desktop registration verification failed")
	}
	if !on && exists {
		return errors.New("Claude Desktop removal verification failed")
	}
	return nil
}

type ClaudeDesktopAdapter struct {
	host       *Integrator
	configPath string
	readFile   func(string) ([]byte, error)
	writeFile  func(string, []byte) error
}

func NewClaudeDesktopAdapter(host *Integrator, path string) *ClaudeDesktopAdapter {
	if path == "" {
		if dir, err := os.UserConfigDir(); err == nil {
			path = filepath.Join(dir, "Claude", "claude_desktop_config.json")
		}
	}
	return &ClaudeDesktopAdapter{host: host, configPath: path, readFile: os.ReadFile, writeFile: AtomicWrite}
}
func (i *ClaudeDesktopAdapter) ID() string     { return "claude-desktop" }
func (i *ClaudeDesktopAdapter) Detect() string { return findClaudeDesktop() }
func (i *ClaudeDesktopAdapter) Read(id string) (Registration, bool, error) {
	entries, err := i.entries(id)
	if err != nil {
		return Registration{}, false, err
	}
	key, err := registrationKey(entries, id, i.ID())
	r, ok := entries[key]
	return r, ok, err
}
func (i *ClaudeDesktopAdapter) entries(id string) (map[string]Registration, error) {
	if !idPattern.MatchString(id) {
		return nil, errors.New("Invalid integration ID")
	}
	if i.configPath == "" {
		return nil, errors.New("Claude Desktop configuration path is unavailable")
	}
	b, err := i.readFile(i.configPath)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.New("Cannot read client configuration")
	}
	var doc struct {
		Servers map[string]desktopRegistration `json:"mcpServers"`
	}
	var object map[string]json.RawMessage
	if json.Unmarshal(b, &object) != nil || object == nil || json.Unmarshal(b, &doc) != nil {
		return nil, errors.New("Claude configuration is invalid; nothing changed")
	}
	if raw, ok := object["mcpServers"]; ok && string(raw) == "null" {
		return nil, errors.New("Claude mcpServers must be an object; nothing changed")
	}
	entries := map[string]Registration{}
	for key, r := range doc.Servers {
		entries[key] = Registration(r)
	}
	return entries, nil
}
func (adapter *ClaudeDesktopAdapter) Set(ctx context.Context, r RegistrationRequest) error {
	if !idPattern.MatchString(r.ID) {
		return errors.New("Invalid integration ID")
	}
	entries, err := adapter.entries(r.ID)
	if err != nil {
		return err
	}
	plan, err := planRegistration(entries, adapter.ID(), r)
	if err != nil || plan.done {
		return err
	}
	if r.Enabled && adapter.host.find(adapter) == "" {
		return errors.New("Install Claude Desktop first or use its standard user configuration location")
	}
	return adapter.setDesktop(r)
}
func (i *ClaudeDesktopAdapter) Settings(id string) (ClientSettings, error) {
	return ClientSettings{Title: "Claude Desktop · MCP settings", ConfigPath: i.configPath, Instructions: "In Claude, open:\nSettings → Desktop app → Developer\n\nThis is where you can check local MCP servers and their logs. Restart Claude after Save & Apply to load updated settings.", URL: &url.URL{Scheme: "claude", Host: "claude.ai", Path: "/new"}, ActionLabel: "Open Claude Desktop", OpenOnShow: true, Unavailable: "Configured · desktop app unavailable"}, nil
}

type desktopRegistration struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Enabled *bool    `json:"enabled,omitempty"`
}
