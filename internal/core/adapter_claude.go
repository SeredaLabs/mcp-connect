package core

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type ClaudeAdapter struct {
	host       *Integrator
	configPath string
}

func NewClaudeAdapter(host *Integrator, path string) *ClaudeAdapter {
	if path == "" {
		path = filepath.Join(host.Home, ".claude.json")
		if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
			path = filepath.Join(dir, ".claude.json")
		}
	}
	return &ClaudeAdapter{host: host, configPath: path}
}
func (i *ClaudeAdapter) ID() string { return "claude" }
func (i *ClaudeAdapter) Read(id string) (Registration, bool, error) {
	entries, err := i.entries(id)
	if err != nil {
		return Registration{}, false, err
	}
	key, err := registrationKey(entries, id, i.ID())
	r, ok := entries[key]
	return r, ok, err
}
func (i *ClaudeAdapter) entries(id string) (map[string]Registration, error) {
	if !idPattern.MatchString(id) {
		return nil, errors.New("Invalid integration ID")
	}
	b, err := os.ReadFile(i.configPath)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.New("Cannot read client configuration")
	}
	var doc struct {
		Servers map[string]claudeRegistration `json:"mcpServers"`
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
func (i *ClaudeAdapter) run(ctx context.Context, bin string, args ...string) error {
	command, argv, err := clientCommand(bin, args, filepath.FromSlash("@anthropic-ai/claude-code/cli.js"))
	if err != nil {
		return err
	}
	if i.host.Run == nil {
		return errors.New("Client executor unavailable")
	}
	return i.host.Run(ctx, command, argv...)
}
func (adapter *ClaudeAdapter) Set(ctx context.Context, request RegistrationRequest) error {
	i := adapter
	client, id, on := i.ID(), request.ID, request.Enabled
	entries, e := i.entries(id)
	if e != nil {
		return e
	}
	plan, e := planRegistration(entries, client, request)
	if e != nil || plan.done {
		return e
	}
	old, exists, previous, key := plan.old, plan.exists, plan.previous, plan.key
	find := i.host.Find
	if find == nil {
		find = func(string) string { return i.Detect() }
	}
	bin := find(client)
	if bin == "" {
		return errors.New("Install " + client + " CLI first; reopen this app or put the CLI in ~/.local/bin")
	}

	if !filepath.IsAbs(request.Executable) {
		return errors.New("Application path must be absolute")
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	run := func(args ...string) error {
		if e := i.run(ctx, bin, args...); e != nil {
			return clientCommandFailure(ctx, client, e)
		}
		return nil
	}
	remove := func() error { return run("mcp", "remove", "--scope", "user", previous) }
	add := func(alias, command string, args ...string) error {
		return run(append([]string{"mcp", "add", "--scope", "user", "--transport", "stdio", alias, "--", command}, args...)...)
	}
	if !on {
		if e = remove(); e != nil {
			return e
		}
	} else {
		if exists {
			if e = remove(); e != nil {
				return e
			}
		}
		if e = add(key, request.Executable, "serve", id, client); e != nil {
			if exists {
				_ = add(previous, old.Command, old.Args...)
			}
			return e
		}
	}
	return verifyRegistration(i, request)
}
func (i *ClaudeAdapter) Detect() string { return findCLI("claude", nil) }
func (i *ClaudeAdapter) Settings(id string) (ClientSettings, error) {
	return ClientSettings{Title: "Claude Code · MCP settings", ConfigPath: i.configPath, Instructions: "In your existing Claude Code terminal session, enter /mcp to open the MCP menu and check your servers.\n\nIf Claude Code is not running, start it with claude first.", CopyText: "/mcp", ActionLabel: "Copy /mcp"}, nil
}

type claudeRegistration struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Enabled *bool    `json:"enabled,omitempty"`
}
