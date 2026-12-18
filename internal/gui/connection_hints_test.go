package gui

import (
	"errors"
	"github.com/SeredaLabs/mcp-connect/internal/core"
	"strings"
	"testing"
)

func TestClientGuidance(t *testing.T) {
	for key, phrases := range map[string][2]string{
		"codex":          {"share one local", "спільний локальний"},
		"chatgpt":        {"Optional", "Додатковий"},
		"claude":         {"terminal", "терміналі"},
		"claude-desktop": {"local Code", "локальної вкладки"},
	} {
		for n, phrase := range phrases {
			g := guidance{uk: n == 1}
			if !strings.Contains(g.client(key), phrase) || g.missing(key) == "" || g.apply() == "" || g.test() == "" {
				t.Error(key, n)
			}
		}
	}
}

func TestClientStatusAndHint(t *testing.T) {
	for _, tc := range []struct {
		state                                       core.ClientState
		enabled, chosen, pending, failed, available bool
		want                                        string
	}{
		{core.ClientState{}, true, false, false, false, false, "Not selected"},
		{core.ClientState{}, true, true, false, false, true, "Pending"},
		{core.ClientState{}, true, true, true, false, false, "App not found"},
		{core.ClientState{Registered: true}, true, true, false, false, true, "Configured"},
		{core.ClientState{Registered: true, Repair: true}, true, true, false, false, true, "Pending"},
		{core.ClientState{Registered: true, Disabled: true}, true, true, false, false, true, "Pending"},
		{core.ClientState{Err: errors.New("conflict")}, true, true, false, false, false, "Setup failed"},
		{core.ClientState{}, true, true, false, true, true, "Setup failed"},
		{core.ClientState{}, false, true, false, false, true, "Disabled"},
		{core.ClientState{Registered: true}, false, true, false, false, true, "Pending"},
	} {
		got, _ := clientStatus(tc.state, tc.enabled, tc.chosen, tc.pending, tc.failed, tc.available)
		if got != tc.want {
			t.Errorf("%+v got %s", tc, got)
		}
		if (guidance{}).status("claude", got, tc.chosen, tc.state, errors.New("failed")) == "" {
			t.Error("empty tip", tc)
		}
	}
}
