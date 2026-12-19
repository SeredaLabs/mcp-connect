package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/SeredaLabs/mcp-connect/internal/core"
	"strings"
	"testing"
	"time"
)

func TestActivityDetails(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(&connectTheme{})
	w := a.NewWindow("MCP Connect")
	w.Resize(fyne.NewSize(960, 740))
	w.SetContent(widget.NewLabel(""))
	w.Show()
	g := guidance{uk: true}
	rows := []diagnosticRow{{"claude-desktop", core.Loaded, g.activityHint(core.Loaded), greenTone, false}, {"codex", core.Attention, g.activityHint(core.Attention), amberTone, false}}
	act := core.Activity{}
	for n, action := range []string{"Tool call", "Tool list received", "Session connected", "Handshake failed"} {
		key, issue := "claude-desktop", ""
		if n == 3 {
			key = "codex"
			issue = "dns"
		}
		e := core.Event{Action: action, At: time.Now().Add(-time.Duration(n) * time.Minute), Failed: n == 3, Issue: issue}
		if n == 0 {
			e.Tool = "get_orders"
		}
		act.History = append(act.History, core.ActivityRow{Client: key, Event: e})
	}
	for i, name := range []string{"diagnostics", "history"} {
		tabs := showActivityDialog(w, g, "", rows, "Verified · 12:45", act, widget.NewLabel("Server"), i, nil, nil, nil)
		if tabs == nil || tabs.SelectedIndex() != i {
			t.Fatal("wrong details tab")
		}
		captureFlow(t, w, name)
		if i == 1 {
			body := tabs.Selected().Content.(*fyne.Container)
			var list *widget.List
			var note *widget.Label
			walkFlow(body, func(o fyne.CanvasObject) {
				switch v := o.(type) {
				case *widget.List:
					list = v
				case *widget.Label:
					note = v
				}
			})
			if list == nil || list.Length() != 4 || note == nil {
				t.Fatal("missing events")
			}
			list.Select(3)
			if !strings.Contains(note.Text, "VPN") {
				t.Fatal(note.Text)
			}
		}
	}
}
func TestLiveStatePriority(t *testing.T) {
	for _, v := range []string{"Pending", "Disabled", "Not selected", "Setup failed", "App not found"} {
		if got, _ := liveStatus(v, neutralTone, core.Loaded); got != v {
			t.Fatal(got)
		}
	}
	for _, v := range []string{core.Loaded, core.Connected, core.Attention} {
		if got, _ := liveStatus("Configured", blueTone, v); got != v {
			t.Fatal(got)
		}
		if (guidance{uk: true}).activityText(v) == v {
			t.Fatal("translation missing")
		}
	}
}
