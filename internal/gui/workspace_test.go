package gui

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/SeredaLabs/mcp-connect/internal/core"
)

func TestWorkspaceSnapshotIsolation(t *testing.T) {
	a := test.NewApp()
	a.Settings().SetTheme(&connectTheme{})
	t.Cleanup(a.Quit)
	w := a.NewWindow("Workspace test")
	t.Cleanup(w.Close)
	c := &core.Connection{ID: core.NewID(), Name: "Fixture", URL: "https://example.invalid/mcp", Enabled: true, Manual: true}
	v := newWorkspaceView(a, w, widget.NewLabel("Settings"), widget.NewLabel("Clients"), widget.NewLabel("Feedback"), widget.NewCheck("Manual", nil), func() (*core.Connection, bool) { return c, true }, "/Applications/Test With Spaces.app/Contents/MacOS/mcp-connect")
	w.SetContent(v.tabs)
	w.Resize(fyne.NewSize(960, 680))
	w.Show()
	result := &core.ProbeResult{Server: "Test MCP server", Protocol: "2025-03-26", Tools: []string{"fixture_search", "fixture_read"}}
	v.refresh(c, false, false, result, time.Now(), "Checked", "Latest explicit check succeeded")
	hasTool := func() bool {
		found := false
		walkFlow(v.capabilities, func(o fyne.CanvasObject) {
			if label, ok := o.(*widget.Label); ok && label.Text == "fixture_search" {
				found = true
			}
		})
		return found
	}
	if !hasTool() || v.launch.Disabled() {
		t.Fatal("verified profile missing capabilities or export")
	}
	v.tabs.SelectIndex(1)
	captureFlow(t, w, "workspace-tools")
	v.refresh(c, true, false, nil, time.Time{}, "Changed", "Settings changed")
	if hasTool() || !v.launch.Disabled() {
		t.Fatal("stale capabilities or export survived settings change")
	}
	v.refresh(c, false, true, nil, time.Time{}, "Working", "Checking")
	if !v.launch.Disabled() {
		t.Fatal("export available during an operation")
	}
	c = &core.Connection{ID: core.NewID(), Name: "Other", URL: "https://other.invalid/mcp", Enabled: false}
	v.refresh(c, false, false, nil, time.Time{}, "Disabled", "")
	if hasTool() || !v.launch.Disabled() || v.tabs.SelectedIndex() != 0 {
		t.Fatal("profile switch leaked previous state")
	}
	v.refresh(nil, false, false, nil, time.Time{}, "New", "")
	if !v.settings.Items[0].Open || v.body.Objects[0] != v.settings {
		t.Fatal("new profile must show settings first")
	}
	// Paths containing spaces and quotes remain JSON data, not shell fragments.
	entry := launchEntry("/Applications/Test \"quoted\".app/mcp-connect", "mcp-0123456789abcdef")
	if strings.Contains(entry, "https:") || strings.Contains(entry, "token") || strings.Contains(entry, "password") {
		t.Fatal("export contains server credentials")
	}
}
