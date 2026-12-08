package gui

import (
	"encoding/json"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/SeredaLabs/mcp-connect/internal/core"
)

// workspaceView owns presentation only; registration stays in client adapters.
type workspaceView struct {
	tabs         *container.AppTabs
	settings     *widget.Accordion
	capabilities *fyne.Container
	diagnostic   *widget.Label
	launch       *widget.Button
	launchNote   *widget.Label
	body         *fyne.Container
	universal    fyne.CanvasObject
	clients      fyne.CanvasObject
	profileID    string
}

func wrappedLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	return label
}

func newWorkspaceView(a fyne.App, w fyne.Window, settings, clients, feedback fyne.CanvasObject, manual *widget.Check, profile func() (*core.Connection, bool), executable string) *workspaceView {
	v := &workspaceView{capabilities: container.NewVBox(), diagnostic: wrappedLabel(""), launchNote: wrappedLabel("")}
	v.settings = widget.NewAccordion(widget.NewAccordionItem("Connection settings", settings))
	v.settings.Open(0)
	v.launch = widget.NewButtonWithIcon("Connection parameters", theme.ContentCopyIcon(), func() {
		c, ready := profile()
		if c == nil || !ready {
			return
		}
		showLaunchParameters(a, w, executable, c.ID)
	})
	heading := widget.NewLabelWithStyle("Universal connection", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	universal := panel(container.NewVBox(heading,
		wrappedLabel("Connect another MCP app using a local command (stdio). Credentials stay in your system vault."),
		manual, v.launchNote, container.NewHBox(v.launch)), 12)
	v.universal, v.clients = universal, clients
	v.body = container.NewVBox(v.settings, spacer(4), universal, clients)
	connections := container.NewVScroll(pad(v.body, 12))
	capabilities := container.NewVScroll(pad(v.capabilities, 12))
	diagnosticTitle := widget.NewLabelWithStyle("Connection diagnostics", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	diagnostics := container.NewVScroll(pad(container.NewVBox(diagnosticTitle, wrappedLabel("Results are snapshots of explicit checks, not live monitoring."), feedback, panel(v.diagnostic, 12)), 12))
	v.tabs = container.NewAppTabs(
		container.NewTabItemWithIcon("Connections", theme.ComputerIcon(), connections),
		container.NewTabItemWithIcon("Capabilities", theme.ListIcon(), capabilities),
		container.NewTabItemWithIcon("Diagnostics", theme.InfoIcon(), diagnostics),
	)
	return v
}

func (v *workspaceView) refresh(c *core.Connection, dirty, busy bool, result *core.ProbeResult, checkedAt time.Time, status, detail string) {
	id := ""
	if c != nil {
		id = c.ID
	}
	if id != v.profileID {
		v.profileID = id
		v.tabs.SelectIndex(0)
		if c == nil {
			v.body.Objects = []fyne.CanvasObject{v.settings, spacer(4), v.universal, v.clients}
			v.settings.Open(0)
		} else {
			v.body.Objects = []fyne.CanvasObject{v.universal, spacer(4), v.clients, v.settings}
			v.settings.Close(0)
		}
		v.body.Refresh()
	}
	v.launch.Disable()
	switch {
	case c == nil:
		v.launchNote.SetText("Save a connection to generate its launch parameters.")
	case !c.Enabled:
		v.launchNote.SetText("Profile disabled. Save & Apply to reconnect before using another app.")
	case dirty:
		v.launchNote.SetText("Save your changes before copying connection parameters.")
	case busy:
		v.launchNote.SetText("Wait for the current action to finish.")
	default:
		v.launchNote.SetText("Use these parameters in an app that supports MCP over stdio.")
		v.launch.Enable()
	}
	v.diagnostic.SetText(detail)
	if detail == "" {
		v.diagnostic.SetText(status)
	}
	v.capabilities.Objects = nil
	if result == nil {
		v.capabilities.Add(widget.NewLabelWithStyle("Server capabilities", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
		v.capabilities.Add(wrappedLabel("Choose Test Server to load the available tools for these settings. No cached or demonstration results are shown."))
		return
	}
	v.capabilities.Add(widget.NewLabelWithStyle(result.Server, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	v.capabilities.Add(wrappedLabel(fmt.Sprintf("MCP %s · Checked %s", result.Protocol, checkedAt.Format("02 Jan 2006, 15:04"))))
	v.capabilities.Add(widget.NewLabelWithStyle(fmt.Sprintf("Available tools · %d", len(result.Tools)), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	for _, name := range result.Tools {
		label := wrappedLabel(name)
		label.TextStyle.Monospace = true
		v.capabilities.Add(panel(container.NewBorder(nil, nil, widget.NewIcon(theme.DocumentIcon()), nil, label), 8))
	}
	if len(result.Tools) == 0 {
		v.capabilities.Add(wrappedLabel("No tools advertised by this server."))
	}
	v.capabilities.Add(wrappedLabel("Resources and prompts are not inspected by this check. Tool calls continue to be handled by your MCP client."))
}

// This is a vendor-neutral stdio entry, not a complete client-specific config.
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
	body := container.NewVBox(
		wrappedLabel("In the other app, add an MCP server using a local command (stdio). Enter the executable and arguments in separate fields."),
		copyValue("Path to MCP Connect", executable),
		copyValue("Launch arguments", "serve "+id),
		copyValue("JSON entry", launchEntry(executable, id)),
		wrappedLabel("The JSON is an individual server entry. Its surrounding configuration depends on the client. Local apps only; web and mobile clients cannot start this executable. Restart the client after configuration."),
	)
	popup := dialog.NewCustom("Connect another MCP app", "Close", container.NewVScroll(body), w)
	popup.Resize(fyne.NewSize(620, 560))
	popup.Show()
}
