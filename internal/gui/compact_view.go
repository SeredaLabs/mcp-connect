package gui

import (
	"encoding/json"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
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
	v.launch = manualSetupAction(tr("Connect…"), theme.ContentCopyIcon(), func() {
		c, ready := profile()
		if c != nil && ready {
			showLaunchParameters(a, w, executable, c.ID)
		}
	})
	v.vscode = manualSetupAction(tr("Get config"), theme.DocumentIcon(), func() {
		c, ready := profile()
		if c != nil && ready {
			showManualSettings(a, w, core.VSCodeProfileSettings(executable, c.ID, c.Name))
		}
	})
	cards := append([]fyne.CanvasObject{}, automaticCards...)
	cards = append(cards,
		appCard("VS Code", tr("Manual"), appSetupRow(widget.NewLabel(tr("Configuration")), v.vscode), wrappedLabel(tr("Copilot and Local formats"))),
		appCard(tr("Other MCP apps"), tr("Manual"), appSetupRow(widget.NewLabel(tr("Local stdio")), v.launch), wrappedLabel(tr("For any app that accepts a command"))),
	)
	apps := container.NewGridWithColumns(2, cards...)
	sections := []fyne.CanvasObject{editor, spacer(2), clientsHeader, apps}
	if feedback != nil {
		sections = append(sections, feedback)
	}
	v.content = pad(container.NewVBox(sections...), 8)
	return v
}
func (v *compactView) refresh(c *core.Connection, dirty, busy bool) {
	v.launch.Disable()
	v.vscode.Disable()
	v.launch.indicator.Set(tr("Connect…"), neutralTone)
	v.vscode.indicator.Set(tr("Get config"), neutralTone)

	if c != nil && c.Enabled && !dirty && !busy {
		v.launch.Enable()
		v.vscode.Enable()
		v.launch.indicator.Set(tr("Connect…"), blueTone)
		v.vscode.indicator.Set(tr("Get config"), blueTone)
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
		content.Wrapping = fyne.TextWrapBreak
		caption := canvas.NewText(label, neutralTone)
		caption.TextSize = 12
		copy := widget.NewButtonWithIcon(tr("Copy"), theme.ContentCopyIcon(), func() { a.Clipboard().SetContent(value) })
		return panel(container.NewVBox(container.NewBorder(nil, nil, caption, container.NewThemeOverride(copy, &headerActionTheme{Theme: a.Settings().Theme()})), content), 8)
	}
	copyJSON := widget.NewButtonWithIcon(tr("Copy JSON entry"), theme.ContentCopyIcon(), func() { a.Clipboard().SetContent(launchEntry(executable, id)) })
	copyJSON.Importance = widget.HighImportance
	footer := container.NewVBox(wrappedLabel(tr("Credentials stay in your system vault. These parameters are for local MCP apps; JSON is one server entry.")))
	body := container.NewBorder(nil, footer, nil, nil, container.NewVBox(wrappedLabel(tr("Add a local MCP server (stdio). Copy the path and arguments into separate fields.")), copyValue(tr("Path to MCP Connect"), executable), copyValue(tr("Launch arguments"), "serve "+id)))
	popup := newAppDialog(tr("Connect another MCP app"), body, w, copyJSON)
	popup.Resize(fyne.NewSize(660, 460))
	popup.Show()
}

// Format labels, instructions and JSON all come from the client's setup adapter.
func showManualSettings(a fyne.App, w fyne.Window, options []core.ClientSettings) {
	if len(options) == 0 {
		return
	}
	instructions := wrappedLabel("")
	code := newJSONCodeView(a.Settings().Theme())
	current := options[0]
	copy := widget.NewButtonWithIcon(tr("Copy configuration"), theme.ContentCopyIcon(), func() { a.Clipboard().SetContent(current.CopyText) })
	copy.Importance = widget.HighImportance
	labels := make([]string, len(options))
	for n, o := range options {
		labels[n] = tr(o.Title)
	}
	selector := widget.NewSelect(labels, func(title string) {
		for _, o := range options {
			if tr(o.Title) == title {
				current = o
				text := o.Instructions
				if ukrainian {
					text = "Виконайте Chat: Open Customizations → MCP Servers. Додайте запис у Global → Copilot Global (mcp-config.json) і перевірте виклик інструмента."
					if o.Title == "VS Code · Local compatibility" {
						text = "Виконайте MCP: Open User Configuration і додайте запис у mcp.json. Для нових підключень вибирайте Copilot."
					}
				}
				instructions.SetText(text)
				code.setText(o.CopyText)
				break
			}
		}
	})
	selector.SetSelectedIndex(0)
	top := container.NewVBox(selector, instructions)
	footer := wrappedLabel(tr("Merge this entry with existing servers. Export does not confirm a working connection."))
	body := container.NewBorder(top, footer, nil, nil, panel(code.content, 0))
	popup := newAppDialog(tr("Manual MCP setup"), body, w, copy)
	popup.Resize(fyne.NewSize(660, 560))
	popup.Show()
}
