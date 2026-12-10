package gui

import (
	"encoding/json"
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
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
	edit           *widget.Button
	host           *widget.Label
	authentication *canvas.Text
	launch, vscode *indicatorAction
	profileID      string
	overview       *fyne.Container
	editorPane     *fyne.Container
	back           *widget.Button
	initialized    bool
}

func wrappedLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	return label
}

func newCompactView(a fyne.App, w fyne.Window, editor, clientsHeader fyne.CanvasObject, automaticCards []fyne.CanvasObject, feedback fyne.CanvasObject, profile func() (*core.Connection, bool), executable string) *compactView {
	v := &compactView{editor: editor, host: widget.NewLabelWithStyle("New connection", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), authentication: canvas.NewText("Enter the server address and credentials", neutralTone)}
	v.host.Truncation = fyne.TextTruncateEllipsis
	v.authentication.TextSize = 12
	v.editor.Hide()
	v.edit = widget.NewButtonWithIcon("Edit", theme.DocumentCreateIcon(), func() { v.setEditing(true) })
	v.edit.Importance = widget.LowImportance
	summary := panel(container.NewBorder(nil, nil, nil, v.edit, container.NewVBox(v.host, v.authentication)), 10)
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
	v.overview = container.NewVBox(summary, spacer(2), clientsHeader, apps, feedback)
	v.back = widget.NewButtonWithIcon("Back to overview", theme.NavigateBackIcon(), func() { v.setEditing(false) })
	v.back.Importance = widget.LowImportance
	v.editorPane = container.NewVBox(container.NewHBox(v.back), editor)
	v.editorPane.Hide()
	v.content = pad(container.NewStack(v.overview, v.editorPane), 10)
	return v
}
func (v *compactView) setEditing(open bool) {
	if open {
		v.overview.Hide()
		v.editor.Show()
		v.editorPane.Show()
	} else {
		v.editorPane.Hide()
		v.editor.Hide()
		v.overview.Show()
	}
	v.content.Refresh()
}
func (v *compactView) refresh(c *core.Connection, dirty, busy bool) {
	id := ""
	if c != nil {
		id = c.ID
	}
	if !v.initialized || id != v.profileID {
		v.initialized = true
		v.profileID = id
		v.setEditing(c == nil)
	}
	if c == nil {
		v.host.SetText("New connection")
		v.authentication.Text = "Enter the server address and credentials"
		v.authentication.Refresh()
	} else {
		host := c.URL
		if u, e := url.Parse(c.URL); e == nil {
			host = u.Host
		}
		v.host.SetText(host)
		mode := map[string]string{core.AuthBasic: "Login & password", core.AuthBearer: "Bearer token", core.AuthAPIKey: "API key"}[core.AuthMode(c.AuthType)]
		v.authentication.Text = "Remote MCP · " + mode + " saved"
		v.authentication.Refresh()
	}
	v.launch.Disable()
	v.vscode.Disable()
	v.launch.indicator.Set("Connect…", neutralTone)
	v.vscode.indicator.Set("Get config", neutralTone)
	v.edit.Enable()
	if busy {
		v.edit.Disable()
	}
	if busy {
		v.back.Disable()
	} else {
		v.back.Enable()
	}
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
	body := container.NewVBox(wrappedLabel("Add an MCP server using a local command (stdio). Enter the executable and arguments in separate fields."), copyValue("Path to MCP Connect", executable), copyValue("Launch arguments", "serve "+id), copyValue("JSON entry", launchEntry(executable, id)), wrappedLabel("Credentials remain in your system vault. The JSON is one server entry, not a complete client configuration. Local apps only; web and mobile chats cannot start this executable."))
	popup := dialog.NewCustom("Connect another MCP app", "Close", container.NewVScroll(body), w)
	popup.Resize(fyne.NewSize(620, 560))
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
	current := options[0]
	copy := widget.NewButtonWithIcon("Copy configuration", theme.ContentCopyIcon(), func() { a.Clipboard().SetContent(current.CopyText) })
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
	body := container.NewVBox(selector, instructions, panel(code, 10), container.NewHBox(copy), wrappedLabel("Merge the server entry with existing entries; do not overwrite unrelated servers. Configuration export does not verify that the client connected."))
	popup := dialog.NewCustom("Manual MCP setup", "Close", container.NewVScroll(body), w)
	popup.Resize(fyne.NewSize(640, 580))
	popup.Show()
}
