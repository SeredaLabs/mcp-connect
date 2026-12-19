package core

import (
	"context"
	"errors"
	"fmt"
	"net/url"
)

// ClientAdapter reports registrations, never a live MCP connection. Implementations
// own detection, formats, compatibility checks, mutation and verification.
// A successful Set must verify the requested state; it must not mutate other clients.
type ClientAdapter interface {
	ID() string
	Read(id string) (Registration, bool, error)
	Set(context.Context, RegistrationRequest) error
	Detect() string
	Settings(id string) (ClientSettings, error)
}

// RegistrationRequest carries application intent, independent of vendor formats.
type RegistrationRequest struct {
	UpgradeRoute         bool
	ID, Name, Executable string
	Enabled              bool
}

// ClientSettings contains presentation data, not a registration mechanism.
type ClientSettings struct {
	Title, Instructions, ConfigPath, CopyText, ActionLabel, Unavailable string
	URL                                                                 *url.URL
	Direct, OpenOnShow                                                  bool
}

// Some clients can also see registrations shared by another integration.
// Errors here do not invalidate the client's own independent registration.
type sharedRegistration interface {
	ReadShared(id string) (Registration, bool, error)
}

type ClientBinding struct {
	Adapter  ClientAdapter
	Name     string
	Selected func(Connection) bool
}

type ClientRegistry struct {
	ordered  []string
	bindings map[string]ClientBinding
}

func NewClientRegistry(bindings ...ClientBinding) (*ClientRegistry, error) {
	r := &ClientRegistry{bindings: make(map[string]ClientBinding)}
	for _, binding := range bindings {
		if binding.Adapter == nil || binding.Adapter.ID() == "" || binding.Selected == nil {
			return nil, errors.New("Invalid client adapter binding")
		}
		id := binding.Adapter.ID()
		if _, exists := r.bindings[id]; exists {
			return nil, fmt.Errorf("Duplicate client adapter: %s", id)
		}
		r.ordered = append(r.ordered, id)
		r.bindings[id] = binding
	}
	return r, nil
}

func (r *ClientRegistry) IDs() []string { return append([]string(nil), r.ordered...) }
func (r *ClientRegistry) Lookup(id string) (ClientBinding, error) {
	if r != nil {
		if b, ok := r.bindings[id]; ok {
			return b, nil
		}
	}
	return ClientBinding{}, fmt.Errorf("Unknown client: %s", id)
}

// Plan against one snapshot. A legacy registration remains untouched until
// the user requests an upgrade or repairs a broken entry.
type registrationPlan struct {
	previous, key string
	old           Registration
	exists, done  bool
}

func planRegistration(entries map[string]Registration, route string, request RegistrationRequest) (registrationPlan, error) {
	var p registrationPlan
	previous, err := registrationKey(entries, request.ID, route)
	if err != nil {
		return p, err
	}
	p.previous = previous
	p.old, p.exists = entries[previous]
	if p.exists && !ownedBy(p.old, request.ID, route) {
		return p, errors.New("Refusing to modify an external MCP entry")
	}
	if !request.Enabled {
		p.key = previous
		p.done = !p.exists
		return p, nil
	}
	unchanged := p.exists && samePath(p.old.Command, request.Executable) && (p.old.Enabled == nil || *p.old.Enabled)
	if unchanged && !request.UpgradeRoute && len(p.old.Args) == 2 {
		p.done = true
		return p, nil
	}
	p.key, err = newKey(entries, previous, request)
	p.done = unchanged && len(p.old.Args) == 3 && p.key == previous
	return p, err
}
func verifyRegistration(a ClientAdapter, request RegistrationRequest) error {
	r, exists, err := a.Read(request.ID)
	if err != nil {
		return err
	}
	if request.Enabled && (!exists || !ownedBy(r, request.ID, a.ID()) || (request.UpgradeRoute && len(r.Args) != 3) || !samePath(r.Command, request.Executable) || (r.Enabled != nil && !*r.Enabled)) {
		return errors.New(a.ID() + " registration verification failed")
	}
	if !request.Enabled && exists {
		return errors.New(a.ID() + " removal verification failed")
	}
	return nil
}
