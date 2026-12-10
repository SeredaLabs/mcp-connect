package gui

import (
	"encoding/json"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/SeredaLabs/mcp-connect/internal/core"
)

func TestCompactSetupState(t *testing.T) {
	a := test.NewApp()
	a.Settings().SetTheme(&connectTheme{})
	t.Cleanup(a.Quit)
	w := a.NewWindow("Compact test")
	t.Cleanup(w.Close)
	c := &core.Connection{ID: core.NewID(), Name: "Fixture", URL: "https://example.invalid/mcp", Enabled: true}
	v := newCompactView(a, w, widget.NewLabel("Settings"), widget.NewLabel("Clients"), nil, widget.NewLabel("Last server check"), func() (*core.Connection, bool) { return c, true }, "/Applications/Test With Spaces.app/Contents/MacOS/mcp-connect", nil)
	w.SetContent(v.content)
	w.Resize(fyne.NewSize(960, 680))
	w.Show()
	v.refresh(c, false, false)
	if v.launch.Disabled() || v.vscode.Disabled() || v.editor.Visible() {
		t.Fatal("saved enabled profile should expose setup and collapse editor")
	}
	v.refresh(c, true, false)
	if !v.launch.Disabled() || !v.vscode.Disabled() {
		t.Fatal("export available with unsaved edits")
	}
	v.refresh(c, false, true)
	if !v.launch.Disabled() || !v.edit.Disabled() {
		t.Fatal("setup available during operation")
	}
	c = &core.Connection{ID: core.NewID(), Name: "Other", URL: "https://other.invalid/mcp", Enabled: false}
	v.refresh(c, false, false)
	v.launch.Tapped(nil)
	v.vscode.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if len(w.Canvas().Overlays().List()) != 0 {
		t.Fatal("disabled setup action opened a dialog")
	}
	if !v.launch.Disabled() || v.host.Text != "other.invalid" {
		t.Fatal("profile switch leaked previous setup state")
	}
	v.refresh(nil, false, false)
	if !v.editor.Visible() || !v.launch.Disabled() {
		t.Fatal("new profile must show settings and block export")
	}
	var entry struct {
		Command string
		Args    []string
	}
	path := "/Applications/Test \"quoted\".app/mcp-connect"
	if err := json.Unmarshal([]byte(launchEntry(path, "mcp-0123456789abcdef")), &entry); err != nil || entry.Command != path || len(entry.Args) != 2 || entry.Args[0] != "serve" {
		t.Fatal("invalid stdio export", err)
	}
}
