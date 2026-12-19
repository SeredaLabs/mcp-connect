package gui

import (
	"math"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/SeredaLabs/mcp-connect/internal/core"
)

func TestManualSetupActionsStayOutsideCodeScroll(t *testing.T) {
	a := test.NewApp()
	a.Settings().SetTheme(&connectTheme{})
	t.Cleanup(a.Quit)
	w := a.NewWindow("Manual setup test")
	t.Cleanup(w.Close)
	w.SetContent(widget.NewLabel("Demo profile"))
	w.Resize(fyne.NewSize(960, 740))
	w.Show()
	options := core.VSCodeManualSettings("/Applications/"+strings.Repeat("Long folder name/", 10)+"MCP Connect.app/Contents/MacOS/mcp-connect", "mcp-0123456789abcdef")
	showManualSettings(a, w, options)
	overlays := w.Canvas().Overlays().List()
	if len(overlays) != 1 {
		t.Fatal("missing setup dialog")
	}
	var copy, close *widget.Button
	var inspect func(fyne.CanvasObject, bool)
	inspect = func(o fyne.CanvasObject, inScroll bool) {
		if button, ok := o.(*widget.Button); ok && (button.Text == tr("Copy configuration") || button.Text == tr("Copy JSON entry") || button.Text == systemGuidance().text("Close", "Закрити")) {
			if inScroll {
				t.Error("setup action hidden inside scroll content")
			}
			if button.Text == systemGuidance().text("Close", "Закрити") {
				close = button
			} else {
				copy = button
			}
		}
		switch v := o.(type) {
		case *fyne.Container:
			for _, child := range v.Objects {
				inspect(child, inScroll)
			}
		case *container.Scroll:
			inspect(v.Content, true)
		default:
			if widget, ok := o.(fyne.Widget); ok {
				for _, child := range test.WidgetRenderer(widget).Objects() {
					inspect(child, inScroll)
				}
			}
		}
	}
	inspect(overlays[0], false)
	if copy == nil || close == nil {
		t.Fatal("missing persistent copy or close action")
	}
	captureFlow(t, w, "manual-setup-fixed-actions")
	for _, button := range []*widget.Button{copy, close} {
		position := a.Driver().AbsolutePositionForObject(button)
		if position.Y < 0 || position.Y+button.Size().Height > w.Canvas().Size().Height+1 {
			t.Fatal("setup action outside window", position, button.Size())
		}
	}
	if math.Abs(float64(a.Driver().AbsolutePositionForObject(copy).Y-a.Driver().AbsolutePositionForObject(close).Y)) > 1 {
		t.Fatal("footer actions are not aligned")
	}
	test.Tap(copy)
	if a.Clipboard().Content() != options[0].CopyText {
		t.Fatal("copy did not preserve full configuration")
	}
	test.Tap(close)
	if len(w.Canvas().Overlays().List()) != 0 {
		t.Fatal("close did not dismiss setup dialog")
	}
	path := "/Applications/Long folder/MCP Connect.app/Contents/MacOS/mcp-connect"
	showLaunchParameters(a, w, path, "mcp-0123456789abcdef")
	copy, close = nil, nil
	inspect(w.Canvas().Overlays().List()[0], false)
	if copy == nil || close == nil {
		t.Fatal("generic setup actions missing")
	}
	captureFlow(t, w, "other-app-setup-aligned")
	test.Tap(copy)
	if a.Clipboard().Content() != launchEntry(path, "mcp-0123456789abcdef") {
		t.Fatal("generic JSON copy changed the entry")
	}
	test.Tap(close)
}

func TestActionBarEqualWidths(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(&connectTheme{})
	for _, lang := range []string{"uk", "en"} {
		label := func(key string) string {
			if lang == "uk" {
				return ukLabels[key]
			}
			return key
		}
		buttons := []fyne.CanvasObject{
			widget.NewButton(label("Disconnect"), nil),
			widget.NewButton(label("Delete"), nil),
			widget.NewButton(label("Test Server"), nil),
			widget.NewButton(label("Save & Apply"), nil),
		}
		bar := actionBar(2, buttons...)
		for _, width := range []float32{716, 1200} {
			bar.Resize(fyne.NewSize(width, bar.MinSize().Height))
			for _, b := range buttons {
				if b.Size() != buttons[0].Size() || b.Size().Width < b.MinSize().Width || bar.MinSize().Width > width {
					t.Fatalf("%s: uneven or truncated actions at %v: %v (min %v)", lang, width, b.Size(), b.MinSize())
				}
			}
		}
	}
}
