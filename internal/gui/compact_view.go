package gui

import (
	"encoding/json"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/SeredaLabs/mcp-connect/internal/core"
)

// compactView owns layout and manual setup presentation, never registration.
type compactView struct {
	content        *fyne.Container
	editor         fyne.CanvasObject
	launch, vscode *indicatorAction
}

func wrappedLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	return label
}

func newCompactView(a fyne.App, w fyne.Window, editor, clientsHeader fyne.CanvasObject, automaticCards []fyne.CanvasObject, feedback fyne.CanvasObject, profile func() (*core.Connection, bool), executable string) *compactView {
	v := &compactView{editor: editor}
	v.launch = manualSetupAction("Connect…", theme.ContentCopyIcon(), func() {
		c, ready := profile()
		if c != nil && ready {
			showLaunchParameters(a, w, executable, c.ID)
		}
	})
	v.vscode = manualSetupAction("Get config", theme.DocumentIcon(), func() {
		c, ready := profile()
		if c != nil && ready {
			showManualSettings(a, w, core.VSCodeManualSettings(executable, c.ID))
		}
	})
	cards := append([]fyne.CanvasObject{}, automaticCards...)
	cards = append(cards,
		appCard("VS Code", "Manual", appSetupRow(widget.NewLabel("Configuration"), v.vscode), wrappedLabel("Copilot and Local formats")),
		appCard("Other MCP apps", "Manual", appSetupRow(widget.NewLabel("Local stdio"), v.launch), wrappedLabel("For any app that accepts a command")),
	)
	apps := container.NewGridWithColumns(2, cards...)
	v.content = pad(container.NewVBox(editor, spacer(2), clientsHeader, apps, feedback), 8)
	return v
}
func (v *compactView) refresh(c *core.Connection, dirty, busy bool) {
	v.launch.Disable()
	v.vscode.Disable()
	v.launch.indicator.Set("Connect…", neutralTone)
	v.vscode.indicator.Set("Get config", neutralTone)

	if c != nil && c.Enabled && !dirty && !busy {
		v.launch.Enable()
		v.vscode.Enable()
		v.launch.indicator.Set("Connect…", blueTone)
		v.vscode.indicator.Set("Get config", blueTone)
	}
}

// An individual vendor-neutral stdio entry; surrounding formats belong to clients.
func launchEntry(executable, id string) string {
	entry := struct {
		Command string   `json:"command"`
		Args    []string `json:"args"`
	}{executable, []string{"serve", id}}
	data, _ := json.MarshalIndent(entry, "", "  ")
	return string(data)
}
func showLaunchParameters(a fyne.App, w fyne.Window, executable, id string) {
	copyValue := func(label, value string) fyne.CanvasObject {
		content := wrappedLabel(value)
		content.TextStyle.Monospace = true
		copy := widget.NewButtonWithIcon("Copy", theme.ContentCopyIcon(), func() { a.Clipboard().SetContent(value) })
		return panel(container.NewVBox(widget.NewLabelWithStyle(label, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), content, container.NewHBox(copy)), 10)
	}
	body := container.NewVBox(wrappedLabel("Add an MCP server using a local command (stdio). Enter the executable and arguments in separate fields."), copyValue("Path to MCP Connect", executable), copyValue("Launch arguments", "serve "+id), container.NewHBox(widget.NewButtonWithIcon("Copy JSON entry", theme.ContentCopyIcon(), func() { a.Clipboard().SetContent(launchEntry(executable, id)) })), wrappedLabel("Credentials remain in your system vault. The JSON is one server entry, not a complete client configuration. Local apps only; web and mobile chats cannot start this executable."))
	popup := dialog.NewCustom("Connect another MCP app", "Close", body, w)
	popup.Resize(fyne.NewSize(660, 580))
	popup.Show()
}

// Format labels, instructions and JSON all come from the client's setup adapter.
func showManualSettings(a fyne.App, w fyne.Window, options []core.ClientSettings) {
	if len(options) == 0 {
		return
	}
	instructions := wrappedLabel("")
	code := wrappedLabel("")
	code.TextStyle.Monospace = true
	code.Wrapping = fyne.TextWrapBreak
	current := options[0]
	copy := widget.NewButtonWithIcon("Copy configuration", theme.ContentCopyIcon(), func() { a.Clipboard().SetContent(current.CopyText) })
	copy.Importance = widget.HighImportance
	labels := make([]string, len(options))
	for n, o := range options {
		labels[n] = o.Title
	}
	selector := widget.NewSelect(labels, func(title string) {
		for _, o := range options {
			if o.Title == title {
				current = o
				instructions.SetText(o.Instructions)
				code.SetText(o.CopyText)
				break
			}
		}
	})
	selector.SetSelectedIndex(0)
	top := container.NewVBox(selector, instructions)
	var popup *dialog.CustomDialog
	close := widget.NewButton("Close", func() { popup.Hide() })
	actions := container.NewBorder(nil, nil, copy, close)
	footer := container.NewVBox(wrappedLabel("Merge this entry with existing servers. Export does not confirm a working connection."), actions)
	body := container.NewBorder(top, footer, nil, nil, panel(container.NewVScroll(code), 0))
	popup = dialog.NewCustomWithoutButtons("Manual MCP setup", body, w)
	popup.Resize(fyne.NewSize(660, 560))
	popup.Show()
}
