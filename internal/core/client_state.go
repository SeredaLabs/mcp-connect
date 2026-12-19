package core

import (
	"context"
	"errors"
	"slices"
	"strings"
)

type ClientState struct {
	Compatibility ClientCompatibility
	Registered    bool
	Legacy        bool
	Shared        bool
	Disabled      bool
	Repair        bool
	Err           error
}

// Inspect reports registration, not a live connection or tool availability.
func (i *Integrator) Inspect(client, id string) ClientState {
	a, err := i.adapter(client)
	if err != nil {
		return ClientState{Err: err}
	}
	r, exists, err := a.Read(id)
	s := ClientState{Err: err, Compatibility: CompatibilityUnknown}
	if err != nil {
		return s
	}
	if shared, ok := a.(sharedRegistration); ok {
		_, present, err := shared.ReadShared(id)
		if err == nil {
			s.Shared = present
		}
	}
	if !exists {
		return s
	}
	if !ownedBy(r, id, client) {
		s.Err = errors.New("Name conflict: this entry belongs to another integration")
		return s
	}
	s.Registered = true
	s.Legacy = len(r.Args) == 2
	s.Disabled = r.Enabled != nil && !*r.Enabled
	s.Repair = !samePath(r.Command, i.Executable)
	return s
}

// Registration verification is not certification of an upstream client version.
// Unknown versions remain unknown even when a known config shape can be read.
type ClientCompatibility string

const CompatibilityUnknown ClientCompatibility = "unknown"

type ClientResult struct {
	Client string
	name   string
	On     bool
	Err    error
}

type ApplyReport []ClientResult

func (r ApplyReport) FailedClients() []string {
	var failed []string
	for _, result := range r {
		if result.Err != nil {
			failed = append(failed, result.Client)
		}
	}
	return failed
}

func (r ApplyReport) Err() error {
	var messages []string
	for _, result := range r {
		if result.Err != nil {
			name := result.name
			if name == "" {
				name = ClientName(result.Client)
			}
			messages = append(messages, name+": "+result.Err.Error())
		}
	}
	if len(messages) == 0 {
		return nil
	}
	return errors.New(strings.Join(messages, "\n"))
}

// Apply retries only the requested clients when a subset is supplied. Failures
// never remove or prevent successful independent registrations.
func (i *Integrator) Apply(ctx context.Context, c Connection, clients ...string) ApplyReport {
	if i.Clients == nil {
		return ApplyReport{{Err: errors.New("Client registry unavailable")}}
	}
	targeted := len(clients) > 0
	if len(clients) == 0 {
		clients = i.Clients.IDs()
	}
	// Install and verify a replacement before removing the working mode.
	// A targeted retry that requests only one client stays scoped to it.
	first, old := c.OpenAIChoice()
	switching := first != "" && slices.Contains(clients, first) && slices.Contains(clients, old)
	if switching {
		clients = slices.Clone(clients)
		a, b := slices.Index(clients, first), slices.Index(clients, old)
		if a > b {
			clients[a], clients[b] = clients[b], clients[a]
		}
	}
	replacementReady := false
	var report ApplyReport
	for _, client := range clients {
		if switching && client == old && !replacementReady {
			continue
		}
		binding, err := i.Clients.Lookup(client)
		if err != nil {
			report = append(report, ClientResult{Client: client, Err: err})
			continue
		}
		on := c.Enabled && binding.Selected(c)
		err = i.set(ctx, client, RegistrationRequest{UpgradeRoute: targeted, ID: c.ID, Name: c.Name, Executable: i.Executable, Enabled: on})
		if switching && client == first {
			replacementReady = err == nil
		}
		report = append(report, ClientResult{Client: client, name: binding.Name, On: on, Err: err})
	}
	return report
}
