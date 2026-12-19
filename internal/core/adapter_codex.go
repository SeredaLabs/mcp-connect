package core

import (
	"context"
	"errors"
	"github.com/pelletier/go-toml/v2"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

type CodexAdapter struct {
	host       *Integrator
	configPath string
	shared     func(string) (Registration, bool, error)
}

func NewCodexAdapter(host *Integrator, path string) *CodexAdapter {
	if path == "" {
		path = openAIConfigPath(host.Home)
	}
	return &CodexAdapter{host: host, configPath: path}
}
func (i *CodexAdapter) ID() string { return "codex" }
func (i *CodexAdapter) Read(id string) (Registration, bool, error) {
	entries, err := i.entries(id)
	if err != nil {
		return Registration{}, false, err
	}
	key, err := registrationKey(entries, id, i.ID())
	r, ok := entries[key]
	return r, ok, err
}
func (i *CodexAdapter) entries(id string) (map[string]Registration, error) {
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
		Servers map[string]codexRegistration `toml:"mcp_servers"`
	}
	if toml.Unmarshal(b, &doc) != nil {
		return nil, errors.New("Codex configuration is invalid; nothing changed")
	}
	entries := map[string]Registration{}
	for key, r := range doc.Servers {
		entries[key] = Registration(r)
	}
	return entries, nil
}
func (i *CodexAdapter) run(ctx context.Context, bin string, args ...string) error {
	command, argv, err := openAICommand(bin, args)
	if err != nil {
		return err
	}
	if i.host.Run == nil {
		return errors.New("Client executor unavailable")
	}
	return i.host.Run(ctx, command, argv...)
}
func (adapter *CodexAdapter) Set(ctx context.Context, request RegistrationRequest) error {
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
	remove := func() error { return run("mcp", "remove", previous) }
	add := func(alias, command string, args ...string) error {
		return run(append([]string{"mcp", "add", alias, "--", command}, args...)...)
	}
	if !on {
		if e = remove(); e != nil {
			return e
		}
	} else {
		if exists && previous != key {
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
func (i *CodexAdapter) Detect() string { return findOpenAICLI() }
func (i *CodexAdapter) ReadShared(id string) (Registration, bool, error) {
	if i.shared == nil {
		return Registration{}, false, nil
	}
	return i.shared(id)
}
func (i *CodexAdapter) Settings(id string) (ClientSettings, error) {
	return ClientSettings{Title: "ChatGPT & Codex · MCP settings", URL: &url.URL{Scheme: "codex", Host: "settings"}, Instructions: "In ChatGPT Desktop, open Settings → MCP servers. Codex uses the same local configuration at " + i.configPath, Direct: true}, nil
}

type codexRegistration struct {
	Command string   `toml:"command"`
	Args    []string `toml:"args"`
	Enabled *bool    `toml:"enabled,omitempty"`
}
