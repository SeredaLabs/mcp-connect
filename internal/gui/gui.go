package gui

import (
	"context"
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/SeredaLabs/mcp-connect/assets"
	"github.com/SeredaLabs/mcp-connect/internal/core"
	"image/color"
	"maps"
	"net/url"
	"strings"
	"time"
)

func Run(store *core.Store) error {
	integrator, err := core.NewIntegrator()
	if err != nil {
		return err
	}
	a := app.NewWithID("eu.onecmcp.connect")
	w := makeWindow(a, store, integrator, true)
	w.ShowAndRun()
	return nil
}

func newWindow(a fyne.App, store *core.Store, integrator *core.Integrator) fyne.Window {
	return makeWindow(a, store, integrator, false)
}
func makeWindow(a fyne.App, store *core.Store, integrator *core.Integrator, monitor bool) fyne.Window {
	brandIcon := fyne.NewStaticResource("mcp-connect.png", assets.Icon)
	a.SetIcon(brandIcon)
	a.Settings().SetTheme(&connectTheme{})
	w := a.NewWindow("MCP Connect")
	w.Resize(fyne.NewSize(1020, 740))
	w.SetMaster()
	var connections []core.Connection
	var selected string
	var busy bool
	var loading bool
	var savedProfile *core.Connection
	var credentialsChanged bool
	var overview *compactView
	var refreshOverview func()
	enabled := widget.NewCheck(tr("Enabled"), nil)
	clientResults := map[string]map[string]core.ClientResult{}
	retryButtons := map[string]*indicatorAction{}
	clientActions := map[string]*indicatorAction{}
	changes := widget.NewLabel(tr("Changes apply when you choose Save & Apply."))
	changes.Wrapping = fyne.TextWrapWord
	type checkResult struct {
		endpoint string
		at       time.Time
		ok       bool
	}
	checks := map[string]checkResult{}
	serverLamp := newIndicator(tr("Server not checked"), neutralTone)
	feedbackLamp := newIndicator(tr("Ready"), neutralTone)
	name := widget.NewEntry()
	name.SetPlaceHolder(tr("My workspace"))
	endpoint := widget.NewEntry()
	endpoint.SetPlaceHolder("https://mcp.example.com/mcp")
	login := widget.NewEntry()
	password := widget.NewPasswordEntry()
	loadedEndpoint := ""
	password.SetPlaceHolder(tr("Leave blank to use saved password"))
	authLabels := map[string]string{core.AuthBasic: "Login & password", core.AuthBearer: "Bearer token", core.AuthAPIKey: "API key"}
	authMethod := newAuthSelector([]string{"Login & password", "Bearer token", "API key"})
	authMethod.SetSelected("Login & password")
	apiHeader := widget.NewSelect([]string{"X-API-Key", "Api-Key", "X-Auth-Token"}, nil)
	apiHeader.SetSelected("X-API-Key")
	headerLabel := func(header string) string {
		if core.APIKeyHeader(header) == "X-Api-Key" {
			return "X-API-Key"
		}
		return core.APIKeyHeader(header)
	}
	currentAuth := func() string {
		switch authMethod.Selected {
		case "Bearer token":
			return core.AuthBearer
		case "API key":
			return core.AuthAPIKey
		default:
			return core.AuthBasic
		}
	}
	var refreshAuthFields func()
	var showCredentials func(bool)

	guide := systemGuidance()
	hints := map[string]string{}
	claude := newHintCheck("Claude Code CLI", func() string { return guide.client("claude") })
	codex := newHintCheck("ChatGPT & Codex", func() string { return guide.client("codex") })
	desktop := newHintCheck("Claude Desktop", func() string { return guide.client("claude-desktop") })
	chatgpt := newHintCheck("ChatGPT Plugin", func() string { return guide.client("chatgpt") })
	status := widget.NewLabel(tr("Add a connection, then test and connect."))
	status.Truncation = fyne.TextTruncateEllipsis
	feedbackHeading := widget.NewLabel("")
	feedbackHeading.TextStyle = fyne.TextStyle{Bold: true}
	feedbackHeading.Truncation = fyne.TextTruncateEllipsis
	details := ""
	detailSummary := widget.NewLabel("")
	detailSummary.Truncation = fyne.TextTruncateEllipsis
	var fullDetails string
	var verified *core.ProbeResult
	var checkedAt time.Time
	var verificationNote string
	setDetails := func(text string) {
		fullDetails = text
		verified = nil
		checkedAt = time.Time{}
		verificationNote = ""
		details = strings.Join(strings.Fields(text), " ")
		if refreshOverview != nil {
			refreshOverview()
		}
	}
	var list *widget.List
	var buttons []*widget.Button
	pageTitle := canvas.NewText(tr("New connection"), ink)
	pageTitle.TextSize = 22
	pageTitle.TextStyle.Bold = true
	clientLabels := map[string]*indicator{}
	for _, key := range core.ClientIDs {
		clientLabels[key] = newIndicator("Not configured", neutralTone)
	}
	chosenClients := func() map[string]bool {
		return map[string]bool{"claude": claude.Checked, "codex": codex.Checked, "claude-desktop": desktop.Checked, "chatgpt": chatgpt.Checked}
	}
	formDirty := func() bool {
		if savedProfile == nil {
			return name.Text != "" || endpoint.Text != "" || login.Text != "" || password.Text != "" || !enabled.Checked
		}
		if enabled.Checked != savedProfile.Enabled {
			return true
		}
		if credentialsChanged || strings.TrimSpace(name.Text) != savedProfile.Name || strings.TrimSpace(endpoint.Text) != savedProfile.URL || currentAuth() != core.AuthMode(savedProfile.AuthType) || (currentAuth() == core.AuthAPIKey && core.APIKeyHeader(apiHeader.Selected) != core.APIKeyHeader(savedProfile.AuthHeader)) {
			return true
		}
		for client, chosen := range chosenClients() {
			if chosen != savedProfile.WantsClient(client) {
				return true
			}
		}
		return false
	}
	refreshOverview = func() {
		summary := details
		if formDirty() || summary == "" {
			summary = changes.Text
		}
		heading := status.Text
		if formDirty() && !busy && feedbackLamp.label.Text == tr("Pending") {
			heading = guide.text("Review your selection", "Перевірте вибір")
		}
		if savedProfile != nil && !savedProfile.Enabled && heading == tr("Saved connection") {
			heading = tr("Profile disabled")
		}
		feedbackHeading.SetText(heading)
		detailSummary.SetText(summary)
		if overview != nil {
			overview.refresh(savedProfile, formDirty(), busy)
		}
	}
	var activity core.Activity
	var observed core.Connection
	var showDetails func(string, int)
	diagnosticRows := map[string]diagnosticRow{}
	refreshStatus := func() {
		chosen := chosenClients()
		for _, key := range core.ClientIDs {
			state := core.ClientState{}
			if selected != "" {
				state = integrator.Inspect(key, selected)
			}
			pending := savedProfile != nil && ((chosen[key] && enabled.Checked) != (savedProfile.WantsClient(key) && savedProfile.Enabled))
			result, hasResult := clientResults[selected][key]
			available := true
			if chosen[key] && enabled.Checked && (!state.Registered || state.Repair || state.Disabled) {
				available = integrator.SetupAvailable(key)
			}
			value, tone := clientStatus(state, enabled.Checked, chosen[key], pending, hasResult && result.Err != nil, available)
			hints[key] = guide.status(key, value, chosen[key] && enabled.Checked, state, result.Err)
			if savedProfile != nil && observed.ID == selected && observed.URL == endpoint.Text && !credentialsChanged && !state.Legacy {
				value, tone = liveStatus(value, tone, activity.Live[key])
			}
			if text := guide.activityHint(value); text != "" {
				hints[key] = text
			}
			if value == "Configured" && state.Legacy {
				hints[key] = guide.text("Older entry. Choose Enable live status here, then restart the app. Existing sessions appear under Manual or legacy.", "Старий запис. Натисніть «Увімкнути статуси» й перезапустіть програму. Старі сесії позначено «Вручну або старий запис».")
			}
			diagnosticRows[key] = diagnosticRow{key, value, hints[key], tone, state.Legacy}
			clientLabels[key].Set(guide.activityText(value), tone)
			if retry := retryButtons[key]; retry != nil {
				if hasResult && result.Err != nil && !formDirty() {
					label := tr("Failed · Retry")
					if value == "App not found" {
						label = tr("Missing · Retry")
					}
					retry.indicator.Set(label, tone)
					retry.Show()
					clientActions[key].hint.leave()
					clientActions[key].Hide()
				} else {
					retry.hint.leave()
					retry.Hide()
					clientActions[key].Show()
				}
			}
		}
		if !busy && !loading {
			if formDirty() && (feedbackLamp.label.Text == tr("Applied") || feedbackLamp.label.Text == tr("Saved") || feedbackLamp.label.Text == tr("Editing")) {
				feedbackLamp.Set(tr("Pending"), amberTone)
			} else if !formDirty() && feedbackLamp.label.Text == tr("Pending") {
				feedbackLamp.Set(tr("Saved"), blueTone)
			}
		}
		if formDirty() {
			changes.SetText(guide.text("Unsaved changes · choose Save & Apply.", "Натисніть «Застосувати», щоб зберегти вибір."))
			if savedProfile != nil && enabled.Checked && ((savedProfile.ChatGPT && !chatgpt.Checked && codex.Checked) || (savedProfile.Codex && !codex.Checked && chatgpt.Checked)) {
				changes.SetText(guide.text("Save & Apply will replace the other OpenAI setup.", "«Застосувати» замінить попередній спосіб підключення OpenAI."))
			}
		} else if savedProfile != nil && !savedProfile.Enabled {
			changes.SetText(guide.status("", "Disabled", false, core.ClientState{}, nil))
		} else {
			changes.SetText(guide.text("Select apps and choose Save & Apply. Click a status for help.", "Виберіть програми й натисніть «Застосувати». Натисніть статус для довідки."))
		}
		refreshOverview()
	}

	refreshServerLamp := func() {
		if savedProfile != nil && !savedProfile.Enabled {
			serverLamp.Set(tr("Profile disabled"), neutralTone)
			return
		}
		result, ok := checks[selected]
		if ok && result.endpoint == endpoint.Text {
			if result.ok {
				serverLamp.Set(tr("Verified · ")+result.at.Format("15:04"), greenTone)
			} else {
				serverLamp.Set(tr("Check failed"), redTone)
			}
		} else {
			serverLamp.Set(tr("Server not checked"), neutralTone)
		}
	}
	invalidateCheck := func() {
		if loading || busy {
			return
		}
		credentialsChanged = true
		refreshStatus()
		delete(checks, selected)
		serverLamp.Set(tr("Changes not checked"), amberTone)
		feedbackLamp.Set(tr("Test required"), amberTone)
		status.SetText(tr("Connection settings changed"))
		setDetails(tr("Test the server to verify these settings. No background checks are performed."))
		if list != nil {
			list.Refresh()
		}
	}
	name.OnChanged = func(string) {
		if !loading && !busy {
			refreshStatus()
		}
	}
	endpoint.OnChanged = func(value string) {
		if !loading && !busy && savedProfile != nil && strings.TrimSpace(value) != savedProfile.URL {
			// Never carry credentials loaded from the vault over to a new server.
			if loadedEndpoint != "" {
				loading = true
				login.SetText("")
				password.SetText("")
				loadedEndpoint = ""
				loading = false
			}
			showCredentials(true)
		} else if !loading && !busy && savedProfile != nil && authMethod.Visible() {
			showCredentials(true)
		}
		invalidateCheck()
	}
	login.OnChanged = func(string) { invalidateCheck() }
	password.OnChanged = func(string) { loadedEndpoint = ""; invalidateCheck() }
	authMethod.OnChanged = func(string) {
		if !loading {
			login.SetText("")
			password.SetText("")
			loadedEndpoint = ""
			invalidateCheck()
		}
		if refreshAuthFields != nil {
			refreshAuthFields()
		}
	}
	apiHeader.OnChanged = func(string) {
		if !loading {
			password.SetText("")
			loadedEndpoint = ""
			invalidateCheck()
		}
	}
	for _, check := range []*hintCheck{claude, codex, desktop, chatgpt} {
		check.OnChanged = func(on bool) {
			if !loading {
				// Loading a legacy profile must never silently discard a selection.
				if on && check == codex {
					chatgpt.SetChecked(false)
				}
				if on && check == chatgpt {
					codex.SetChecked(false)
				}
				refreshStatus()
			}
		}
	}

	enabled.OnChanged = func(bool) {
		if !loading {
			refreshStatus()
		}
	}
	reload := func() {
		cs, e := store.Load()
		if e != nil {
			dialog.ShowError(fmt.Errorf("%s", tr(e.Error())), w)
			return
		}
		connections = cs
		for _, c := range cs {
			if c.ID == selected {
				savedProfile = &c
				break
			}
		}
		if list != nil {
			list.Refresh()
		}
		refreshStatus()
	}
	clear := func() {
		loading = true
		defer func() { loading = false }()
		selected = ""
		savedProfile = nil
		credentialsChanged = false
		loadedEndpoint = ""
		authMethod.SetSelected("Login & password")
		apiHeader.SetSelected("X-API-Key")
		showCredentials(true)
		pageTitle.Text = tr("New connection")
		pageTitle.Refresh()
		name.SetText("")
		endpoint.SetText("")
		login.SetText("")
		password.SetText("")
		claude.SetChecked(false)
		codex.SetChecked(integrator.SetupAvailable("codex"))
		desktop.SetChecked(integrator.SetupAvailable("claude-desktop"))
		chatgpt.SetChecked(false)
		enabled.SetChecked(true)
		setDetails("")
		status.SetText(tr("New connection"))
		serverLamp.Set(tr("Server not checked"), neutralTone)
		feedbackLamp.Set(tr("Ready"), neutralTone)
		refreshStatus()
	}
	list = widget.NewList(func() int { return len(connections) }, func() fyne.CanvasObject {
		return newProfileRow()
	}, func(id widget.ListItemID, o fyne.CanvasObject) {
		row := o.(*profileRow)
		c := connections[id]
		text, tone := tr("Disabled"), neutralTone
		if c.Enabled {
			text, tone = tr("Profile enabled"), blueTone
		}
		if result, ok := checks[c.ID]; ok && c.Enabled && result.endpoint == c.URL {
			if result.ok {
				text, tone = tr("Verified · ")+result.at.Format("15:04"), greenTone
			} else {
				text, tone = tr("Check failed"), redTone
			}
		}
		row.set(c.Name, text, tone)
	})
	list.OnSelected = func(id widget.ListItemID) {
		if busy {
			if connections[id].ID != selected {
				for n, c := range connections {
					if c.ID == selected {
						list.Select(n)
						return
					}
				}
				list.UnselectAll()
			}
			return
		}
		loading = true
		defer func() { loading = false }()
		c := connections[id]
		selected = c.ID
		savedProfile = &c
		showCredentials(false)
		credentialsChanged = false
		loadedEndpoint = ""
		authMethod.SetSelected(authLabels[core.AuthMode(c.AuthType)])
		apiHeader.SetSelected(headerLabel(c.AuthHeader))
		pageTitle.Text = c.Name
		pageTitle.Refresh()
		name.SetText(c.Name)
		endpoint.SetText(c.URL)
		password.SetText("")
		login.SetText("")
		claude.SetChecked(c.Claude)
		codex.SetChecked(c.Codex)
		desktop.SetChecked(c.ClaudeDesktop)
		chatgpt.SetChecked(c.ChatGPT)
		enabled.SetChecked(c.Enabled)
		setDetails("")
		status.SetText(tr("Saved connection"))
		feedbackLamp.Set(tr("Saved"), blueTone)
		refreshServerLamp()
		if !c.Enabled {
			setDetails(guide.status("", "Disabled", false, core.ClientState{}, nil))
		} else if c.Codex && c.ChatGPT {
			setDetails(guide.text("Both OpenAI options are active. Choose one to avoid duplicate tools.", "Вибрано обидва способи OpenAI. Залиште один, щоб уникнути дублів."))
		} else {
			setDetails(guide.text("Hover over an app or click a status for help.", "Наведіть курсор на програму або натисніть статус для підказки."))
		}
		refreshStatus()
	}
	snapshot := func() (core.Connection, core.Credentials, error) {
		id := selected
		if id == "" {
			id = core.NewID()
		}
		c := core.Connection{AuthType: currentAuth(), ID: id, Name: strings.TrimSpace(name.Text), URL: strings.TrimSpace(endpoint.Text), Claude: claude.Checked, Codex: codex.Checked, ClaudeDesktop: desktop.Checked, ChatGPT: chatgpt.Checked, Enabled: enabled.Checked}
		if currentAuth() == core.AuthAPIKey {
			c.AuthHeader = apiHeader.Selected
		}
		if e := core.Validate(c); e != nil {
			return c, core.Credentials{}, e
		}
		cred := core.Credentials{AuthType: c.AuthType, AuthHeader: c.AuthHeader, Endpoint: loadedEndpoint}
		if currentAuth() == core.AuthBasic {
			cred.Login = login.Text
			cred.Password = password.Text
		} else {
			cred.Token = password.Text
		}
		return c, cred, nil
	}
	resolveCredentials := store.ResolveCredentials

	setBusy := func(on bool) {
		busy = on
		for _, b := range buttons {
			if on {
				b.Disable()
			} else {
				b.Enable()
			}
		}
		for _, retry := range retryButtons {
			if on {
				retry.Disable()
			} else {
				retry.Enable()
			}
		}
		for _, entry := range []*widget.Entry{name, endpoint, login, password} {
			if on {
				entry.Disable()
			} else {
				entry.Enable()
			}
		}
		if on {
			authMethod.Disable()
			apiHeader.Disable()
			claude.Disable()
			codex.Disable()
			desktop.Disable()
			chatgpt.Disable()
			enabled.Disable()
		} else {
			authMethod.Enable()
			apiHeader.Enable()
			claude.Enable()
			codex.Enable()
			desktop.Enable()
			chatgpt.Enable()
			enabled.Enable()
		}
	}
	work := func(kind string, job func() (string, string, error), after func()) {
		id, url := selected, endpoint.Text
		setBusy(true)
		setDetails("")
		status.SetText(tr("Working…"))
		feedbackLamp.Set(tr("In progress"), amberTone)
		if kind == "test" || kind == "connect" {
			serverLamp.Set(tr("Checking…"), amberTone)
		}
		go func() {
			s, d, e := job()
			fyne.Do(func() {
				setBusy(false)
				if kind == "test" {
					checks[id] = checkResult{endpoint: url, at: time.Now(), ok: e == nil}
				}
				if kind == "connect" && e == nil {
					checks[id] = checkResult{endpoint: url, at: time.Now(), ok: true}
				}
				if kind == "disconnect" || kind == "delete" {
					delete(checks, id)
				}
				refreshServerLamp()
				if e != nil {
					status.SetText(guide.text("Action incomplete", "Дію не завершено"))
					feedbackLamp.Set(guide.activityText(core.Attention), redTone)
					message := tr(e.Error())
					if kind == "test" || kind == "connect" {
						if localized := core.IssueMessage(core.ConnectionIssue(e), guide.uk); localized != "" {
							message = localized
							status.SetText(guide.text("Server check failed", "Помилка перевірки сервера"))
						}
					}
					setDetails(message)
					dialog.ShowError(fmt.Errorf("%s", message), w)
				} else {
					status.SetText(s)
					tone, label := blueTone, tr("Updated")
					if kind == "test" || kind == "connect" {
						tone, label = greenTone, tr("Verified")
					}
					if kind == "disconnect" || kind == "delete" {
						tone, label = neutralTone, "Disabled"
					}
					feedbackLamp.Set(tr(label), tone)
					setDetails(d)
					if after != nil {
						after()
					}
				}
				reload()
				if kind == "test" && e == nil {
					detailSummary.SetText(details)
				}
				refreshServerLamp()
			})
		}()
	}
	test := newHintButton(tr("Test Server"), testConnectionIcon, func() {
		c, cred, e := snapshot()
		if e != nil {
			feedbackLamp.Set(tr("Check settings"), redTone)
			status.SetText(tr("Connection settings need attention"))
			setDetails(tr(e.Error()))
			dialog.ShowError(fmt.Errorf("%s", tr(e.Error())), w)
			return
		}
		var result core.ProbeResult
		work("test", func() (string, string, error) {
			var err error
			cred, err = resolveCredentials(c, cred)
			if err != nil {
				return "", "", err
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			r, e := core.Probe(ctx, c.URL, cred)
			if e != nil {
				return "", "", e
			}
			result = r
			return fmt.Sprintf(tr("Authorization OK · MCP %s · %d tools"), r.Protocol, len(r.Tools)), r.Server + "\n" + strings.Join(r.Tools, " · "), nil
		}, func() {
			verified = &result
			checkedAt = time.Now()
			details = fmt.Sprintf(guide.text("Server verified · %d tools. App settings unchanged.", "Сервер перевірено · інструментів %d. Налаштування програм не змінено."), len(result.Tools))
		})
	}, guide.test)
	showReport := func(c core.Connection, report core.ApplyReport) {
		if clientResults[c.ID] == nil {
			clientResults[c.ID] = map[string]core.ClientResult{}
		}
		for _, result := range report {
			clientResults[c.ID][result.Client] = result
		}
		text, failed := integrationSummary(clientResults[c.ID])
		if !c.Enabled {
			text += "\nProfile disabled. Close existing client sessions; new adapter sessions are blocked."
		}
		setDetails(text)
		if !c.Enabled && failed > 0 {
			status.SetText(tr("Disabled · cleanup needed"))
			feedbackLamp.Set(tr("Retry cleanup"), amberTone)
			details = guide.text("Close existing sessions and retry cleanup. See Details.", "Закрийте попередні сесії та повторіть очищення. Причина в «Деталі».")
		} else if failed > 0 {
			status.SetText(tr("Saved · some clients need attention"))
			feedbackLamp.Set(tr("Retry available"), amberTone)

			for _, key := range core.ClientIDs {
				r := clientResults[c.ID][key]
				if r.Err == nil {
					continue
				}
				if first, old := c.OpenAIChoice(); first == key && integrator.Inspect(old, c.ID).Registered {
					details = guide.text("OpenAI switch failed. Previous setup kept. See Details.", "Зміну OpenAI не виконано. Попередній запис збережено. Див. «Деталі».")
				} else if r.On && !integrator.SetupAvailable(key) {
					details = guide.missing(key)
				} else {
					details = core.ClientName(key) + " · " + tr(r.Err.Error())
				}
				break
			}
		} else if !c.Enabled {
			status.SetText(tr("Profile disabled · client entries removed"))
			feedbackLamp.Set(tr("Disabled"), neutralTone)
			details = tr("New adapter sessions are blocked. Close any existing client sessions.")
		} else {
			status.SetText(guide.text("App settings saved", "Налаштування програм збережено"))
			if !c.ChatGPT && !c.Codex && !c.Claude && !c.ClaudeDesktop {
				status.SetText(tr("No apps selected"))
			}
			feedbackLamp.Set(tr("Applied"), blueTone)
			if c.Codex && c.ChatGPT {
				details = guide.text("Both OpenAI options are active. Choose one to avoid duplicate tools.", "Вибрано обидва способи OpenAI. Залиште один, щоб уникнути дублів.")
			} else if c.ChatGPT {
				details = guide.text("Restart ChatGPT and enable the plugin in a local chat.", "Перезапустіть ChatGPT та ввімкніть плагін у локальному чаті.")
			} else {
				if !c.Codex && !c.Claude && !c.ClaudeDesktop {
					details = tr("Select an app and apply changes, or use Connect… for manual setup.")
				} else {
					details = guide.text("Restart your apps and open a new chat.", "Перезапустіть програми й відкрийте новий чат.")
				}
			}
		}
	}
	save := newHintButton(tr("Save & Apply"), connectIcon, func() {
		c, cred, e := snapshot()
		if e != nil {
			dialog.ShowError(fmt.Errorf("%s", tr(e.Error())), w)
			return
		}
		existing, findErr := store.Find(c.ID)
		localOnly := findErr == nil && existing.URL == c.URL && core.AuthMode(existing.AuthType) == core.AuthMode(c.AuthType) && core.APIKeyHeader(existing.AuthHeader) == core.APIKeyHeader(c.AuthHeader) && !credentialsChanged
		selected = c.ID
		var report core.ApplyReport
		var result *core.ProbeResult
		kind := "apply"
		if !localOnly {
			kind = "connect"
		}
		work(kind, func() (string, string, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			if localOnly {
				if err := store.SaveSettings(c); err != nil {
					return "", "", err
				}
			} else {
				var err error
				cred, err = resolveCredentials(c, cred)
				if err != nil {
					return "", "", err
				}
				probeCtx, stopProbe := context.WithTimeout(ctx, 30*time.Second)
				r, err := core.Probe(probeCtx, c.URL, cred)
				stopProbe()
				if err != nil {
					return "", "", err
				}
				result = &r
				if err := store.Save(c, cred); err != nil {
					return "", "", err
				}
			}
			report = integrator.Apply(ctx, c)
			return tr("Client settings applied"), "", nil
		}, func() {
			savedProfile = &c
			credentialsChanged = false
			loading = true
			password.SetText("")
			login.SetText("")
			loadedEndpoint = ""
			loading = false
			pageTitle.Text = c.Name
			pageTitle.Refresh()
			showCredentials(false)
			clientResults[c.ID] = nil
			showReport(c, report)
			if result != nil {
				verified = result
				checkedAt = time.Now()
				verificationNote = fullDetails
			}
		})
	}, guide.apply)

	save.Importance = widget.HighImportance
	edit := widget.NewButtonWithIcon(tr("Edit credentials"), theme.DocumentCreateIcon(), func() {
		if savedProfile == nil {
			return
		}
		if authMethod.Visible() {
			loading = true
			authMethod.SetSelected(authLabels[core.AuthMode(savedProfile.AuthType)])
			apiHeader.SetSelected(headerLabel(savedProfile.AuthHeader))
			login.SetText("")
			password.SetText("")
			loadedEndpoint = ""
			credentialsChanged = false
			loading = false
			showCredentials(false)
			status.SetText(tr("Saved connection"))
			feedbackLamp.Set(tr("Saved"), blueTone)
			setDetails(guide.text("Saved credentials retained.", "Збережені облікові дані залишилися без змін."))
			refreshStatus()
			refreshServerLamp()
			return
		}
		showCredentials(true)
		if strings.TrimSpace(endpoint.Text) != savedProfile.URL {
			return
		}
		id := selected
		var cred core.Credentials
		work("credentials", func() (string, string, error) {
			var e error
			cred, e = store.Vault.Get(id)
			return tr("Editing connection"), "", e
		}, func() {
			loading = true
			defer func() { loading = false }()
			feedbackLamp.Set(tr("Editing"), blueTone)
			details = guide.text("Save & Apply to keep your changes or Cancel edit to discard them.", "Натисніть «Застосувати» або «Скасувати зміни».")
			authMethod.SetSelected(authLabels[core.AuthMode(cred.AuthType)])
			apiHeader.SetSelected(headerLabel(cred.AuthHeader))
			login.SetText(cred.Login)
			if core.AuthMode(cred.AuthType) == core.AuthBasic {
				password.SetText(cred.Password)
			} else {
				password.SetText(cred.Token)
			}
			loadedEndpoint = cred.Endpoint
			if loadedEndpoint == "" {
				if saved, err := store.Find(id); err == nil {
					loadedEndpoint = saved.URL
				}
			}
		})
	})
	disconnect := widget.NewButtonWithIcon(tr("Disconnect"), disconnectIcon, func() {
		if selected == "" {
			return
		}
		c, e := store.Find(selected)
		if e != nil {
			dialog.ShowError(fmt.Errorf("%s", tr(e.Error())), w)
			return
		}
		var report core.ApplyReport
		work("disconnect", func() (string, string, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			var err error
			report, err = store.DisableClients(ctx, integrator, c)
			return tr("Disconnected"), tr("Saved credentials retained for reconnecting."), err
		}, func() {
			c.Enabled = false
			loading = true
			enabled.SetChecked(false)
			loading = false
			savedProfile = &c
			showReport(c, report)
		})
	})
	remove := widget.NewButtonWithIcon(tr("Delete"), deleteConnectionIcon, func() {
		if selected == "" {
			return
		}
		c, e := store.Find(selected)
		if e != nil {
			dialog.ShowError(fmt.Errorf("%s", tr(e.Error())), w)
			return
		}
		dialog.ShowConfirm(tr("Delete connection?"), tr("Remove this connection, client integrations and its system credentials?"), func(ok bool) {
			if !ok {
				return
			}
			work("delete", func() (string, string, error) {
				if e := store.Disable(context.Background(), integrator, c); e != nil {
					return "", "", e
				}
				e := store.Remove(c.ID)
				return tr("Connection deleted"), "", e
			}, clear)
		}, w)
	})
	confirmDiscard := func(next func()) {
		if formDirty() {
			dialog.ShowConfirm(tr("Discard unsaved changes?"), tr("Your edits have not been applied. Discard them and continue?"), func(ok bool) {
				if ok {
					next()
				}
			}, w)
			return
		}
		next()
	}
	loadSelection := list.OnSelected
	restoringSelection := false
	selectionPending := false
	list.OnSelected = func(id widget.ListItemID) {
		if restoringSelection {
			return
		}
		if busy || !formDirty() {
			loadSelection(id)
			return
		}
		restoreSelection := func() {
			restoringSelection = true
			defer func() { restoringSelection = false }()
			list.UnselectAll()
			for n, c := range connections {
				if c.ID == selected {
					list.Select(n)
					break
				}
			}
		}
		restoreSelection()
		if selectionPending {
			return
		}
		selectionPending = true
		dialog.ShowConfirm(tr("Discard unsaved changes?"), tr("Your edits have not been applied. Discard them and open another connection?"), func(ok bool) {
			selectionPending = false
			if !ok || busy {
				return
			}
			loadSelection(id)
			restoringSelection = true
			list.Select(id)
			restoringSelection = false
		}, w)
	}
	add := widget.NewButtonWithIcon(tr("Add Connection"), theme.ContentAddIcon(), func() {
		confirmDiscard(func() { list.UnselectAll(); clear() })
	})
	buttons = []*widget.Button{&test.Button, &save.Button, edit, disconnect, remove, add}
	edit.Importance = widget.LowImportance
	disconnect.Importance = widget.LowImportance
	remove.Importance = widget.LowImportance

	openClientSettings := func(key string) {
		if busy {
			return
		}
		settings, err := integrator.Settings(key, selected)
		if err != nil {
			dialog.ShowInformation(core.ClientName(key), err.Error(), w)
			return
		}
		if guide.uk {
			settings.Title = core.ClientName(key) + " · Налаштування MCP"
			settings.ActionLabel = tr(settings.ActionLabel)
			switch key {
			case "codex":
				settings.Instructions = "У ChatGPT Desktop відкрийте Settings → MCP servers."
			case "chatgpt":
				settings.Instructions = "Відкрийте ChatGPT Desktop → Plugins → MCP Connect."
			case "claude":
				settings.Instructions = "Введіть /mcp у терміналі Claude Code, щоб перевірити сервери."
			case "claude-desktop":
				settings.Instructions = "Відкрийте Settings → Desktop app → Developer, щоб переглянути сервери й журнали."
			}
		}
		settings.Instructions = hints[key] + "\n\n" + settings.Instructions
		settings.OpenOnShow = false
		if key == "claude-desktop" && settings.URL != nil {
			settings.ActionLabel = guide.text("Open Claude", "Відкрити Claude")
		}
		if settings.Direct {
			settings.ActionLabel = guide.text("Open settings", "Налаштування")
		}
		showClientSettings(a, w, settings)
	}
	applyClient := func(key string, upgrade bool) {
		if busy || formDirty() {
			return
		}
		c, err := store.Find(selected)
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		var report core.ApplyReport
		work("apply", func() (string, string, error) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			keys := []string{key}
			if first, old := c.OpenAIChoice(); !upgrade && first == key && integrator.Inspect(old, c.ID).Registered {
				keys = append(keys, old)
			}
			report = integrator.Apply(ctx, c, keys...)
			return tr("Client settings applied"), "", nil
		}, func() { showReport(c, report) })
	}
	clientRow := func(check *hintCheck, key string) fyne.CanvasObject {
		clientLabels[key].label.Truncation = fyne.TextTruncateEllipsis
		retry := newIndicatorAction(newIndicator(tr("Retry"), redTone), func() {
			applyClient(key, false)
		})
		retry.indicator.label.Truncation = fyne.TextTruncateEllipsis
		retry.hint.text = func() string {
			return hints[key] + " " + guide.text("Click to retry.", "Натисніть, щоб повторити.")
		}
		retry.Hide()
		retryButtons[key] = retry
		badge := newIndicatorAction(clientLabels[key], func() {
			if busy {
				return
			}
			value := diagnosticRows[key].value
			if value == "Configured" || guide.activityHint(value) != "" {
				showDetails(key, 0)
				return
			}
			detailSummary.SetText(hints[key])
			if value == "Setup failed" {
				dialog.ShowInformation(core.ClientName(key), hints[key], w)
			}
		})
		badge.hint.text = func() string { return hints[key] }
		clientActions[key] = badge
		return appSetupRow(check, container.NewStack(badge, retry))
	}

	field := func(label string, entry fyne.CanvasObject) fyne.CanvasObject {
		caption := canvas.NewText(tr(label), ink)
		caption.TextSize = 12
		caption.TextStyle.Bold = true
		return container.NewVBox(caption, entry)
	}
	credentialFields := container.NewGridWithColumns(2, field(tr("Login"), login), field(tr("Password"), password))
	refreshAuthFields = func() {
		credentialFields.Layout = layout.NewGridLayoutWithColumns(2)
		switch currentAuth() {
		case core.AuthBearer:
			credentialFields.Layout = layout.NewGridLayoutWithColumns(1)
			password.SetPlaceHolder(tr("Enter token, or leave blank to keep the saved token"))
			credentialFields.Objects = []fyne.CanvasObject{field("Bearer token", password)}
		case core.AuthAPIKey:
			password.SetPlaceHolder(tr("Leave blank to keep the saved key"))
			credentialFields.Objects = []fyne.CanvasObject{field(tr("API key header"), apiHeader), field("API key", password)}
		default:
			password.SetPlaceHolder(tr("Leave blank to use saved password"))
			credentialFields.Objects = []fyne.CanvasObject{field(tr("Login"), login), field(tr("Password"), password)}
		}
		credentialFields.Refresh()
	}
	refreshAuthFields()
	showCredentials = func(show bool) {
		if show {
			authMethod.Show()
			credentialFields.Show()
			edit.SetText(tr("Cancel edit"))
		} else {
			for _, b := range authMethod.buttons {
				b.hint.leave()
			}
			authMethod.Hide()
			credentialFields.Hide()
			edit.SetText(tr("Edit credentials"))
		}
		if savedProfile == nil || (show && strings.TrimSpace(endpoint.Text) != savedProfile.URL) {
			edit.Hide()
		} else {
			edit.Show()
		}
	}
	fields := container.NewVBox(
		container.NewGridWithColumns(2, field(tr("Connection name"), name), field(tr("Server HTTPS URL"), endpoint)), authMethod, credentialFields)
	title := canvas.NewText(tr("Connection settings"), ink)
	title.TextSize = 16
	title.TextStyle.Bold = true
	headerAction := container.NewThemeOverride(edit, &headerActionTheme{Theme: a.Settings().Theme()})
	settingsCard := panel(container.NewVBox(container.NewBorder(nil, nil, title, headerAction), fields), 8)
	clientCards := []fyne.CanvasObject{appCard("OpenAI", tr("Automatic"), clientRow(codex, "codex"), clientRow(chatgpt, "chatgpt")), appCard("Anthropic", tr("Automatic"), clientRow(desktop, "claude-desktop"), clientRow(claude, "claude"))}
	clientsTitle := canvas.NewText(tr("Connect your apps"), ink)
	clientsTitle.TextSize = 16
	clientsTitle.TextStyle.Bold = true
	connectionHelp := widget.NewButtonWithIcon(tr("How to connect"), theme.HelpIcon(), func() {
		section := func(title, body string) *widget.AccordionItem {
			text := widget.NewLabel(body)
			text.Wrapping = fyne.TextWrapWord
			return widget.NewAccordionItem(title, text)
		}
		basics := widget.NewAccordion(
			section(guide.text("Connect once", "Як підключитися"), guide.text("Select the apps you use. Choose Save & Apply, then restart them. Click a status for help. Use Retry if setup fails.", "Виберіть програми, натисніть «Застосувати» та перезапустіть їх. Натисніть статус для довідки або «Повторити» після помилки.")+"\n\n"+tr("Test Server")+" — "+guide.test()+"\n\n"+tr("Save & Apply")+" — "+guide.apply()),
			section("OpenAI", guide.client("codex")+"\n\nChatGPT Plugin — "+guide.client("chatgpt")),
			section("Anthropic", "Claude Desktop — "+guide.client("claude-desktop")+"\n\nClaude Code CLI — "+guide.client("claude")),
			section(guide.text("Web & mobile", "Браузер і телефон"), guide.text("Local setup applies to this computer. Web and mobile chats need a remote integration.", "Локальні налаштування діють на цьому комп’ютері. Для браузера та телефона потрібне віддалене підключення.")))
		basics.Open(0)
		popup := newAppDialog(tr("How to connect"), container.NewVScroll(basics), w)
		popup.Resize(fyne.NewSize(620, 440))
		popup.Show()
	})
	connectionHelp.Importance = widget.LowImportance
	clientsHeader := container.NewBorder(nil, nil, clientsTitle, connectionHelp)
	showDetails = func(key string, tab int) {
		if busy {
			return
		}
		activity = core.Activity{}
		if savedProfile != nil {
			observed = *savedProfile
			activity = store.Activity(observed)
		}
		refreshStatus()
		detail := fullDetails
		if verified != nil {
			detail = verificationNote
		}
		if details != "" && !strings.Contains(strings.Join(strings.Fields(detail), " "), details) {
			detail = details + "\n\n" + detail
		}
		content := connectionDetailsContent(status.Text, detail, verified, checkedAt)
		var rows []diagnosticRow
		for _, id := range core.ClientIDs {
			if id == key || (key == "" && diagnosticRows[id].value != "Not selected") {
				rows = append(rows, diagnosticRows[id])
			}
		}
		var upgrade func(string)
		if !formDirty() && savedProfile != nil {
			upgrade = func(id string) { applyClient(id, true) }
		}
		showActivityDialog(w, guide, key, rows, serverLamp.label.Text, activity, content, tab, openClientSettings, upgrade, func(i int) { showDetails(key, i) })
	}
	viewDetails := widget.NewButton(guide.text("Details", "Деталі"), func() { showDetails("", 0) })
	history := widget.NewButton(guide.text("Activity", "Історія"), func() { showDetails("", 1) })
	history.Importance = widget.LowImportance
	viewDetails.Importance = widget.LowImportance
	footerTheme := &headerActionTheme{Theme: a.Settings().Theme()}
	copyTheme := &statusTextTheme{Theme: a.Settings().Theme()}
	overview = newCompactView(a, w, settingsCard, clientsHeader, clientCards, nil, func() (*core.Connection, bool) {
		return savedProfile, savedProfile != nil && savedProfile.Enabled && !busy && !formDirty()
	}, integrator.Executable)
	header := pad(container.NewBorder(nil, nil, nil, container.NewHBox(serverLamp, enabled), pageTitle), 8)
	feedback := newFeedbackArea(overview.content,
		container.NewThemeOverride(feedbackLamp, footerTheme),
		container.NewThemeOverride(feedbackHeading, copyTheme),
		container.NewThemeOverride(detailSummary, copyTheme),
		container.NewThemeOverride(container.NewGridWithColumns(2, history, viewDetails), footerTheme))
	footer := container.New(layout.NewCustomPaddedLayout(0, 8, 8, 8), actionBar(2, disconnect, remove, test, save))
	right := container.NewBorder(header, footer, nil, nil, feedback)

	brand := canvas.NewText("MCP Connect", ink)
	brand.TextSize = 18
	brand.TextStyle.Bold = true
	logo := canvas.NewImageFromResource(brandIcon)
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSize(24, 24))
	updates := newUpdateControls(a, w, store.Dir, func() bool { return busy }, setBusy)
	aboutButton := widget.NewButtonWithIcon("", theme.InfoIcon(), func() {
		active := 0
		for _, c := range connections {
			if c.Enabled {
				active++
			}
		}
		title := widget.NewLabelWithStyle("MCP Connect", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		aboutLogo := canvas.NewImageFromResource(brandIcon)
		aboutLogo.FillMode = canvas.ImageFillContain
		aboutLogo.SetMinSize(fyne.NewSize(48, 48))
		identity := container.NewHBox(aboutLogo, container.NewVBox(title, widget.NewLabel(tr("Version ")+core.Version)))
		credit := widget.NewHyperlink("SeredaLabs", &url.URL{Scheme: "https", Host: "github.com", Path: "/SeredaLabs"})
		credit.TextStyle.Bold = true
		docs := widget.NewHyperlink(tr("Documentation"), &url.URL{Scheme: "https", Host: "github.com", Path: "/SeredaLabs/mcp-connect"})
		if guide.uk {
			docs.URL.Path += "/blob/main/docs/INSTALL.uk.md"
		}
		maintenance := widget.NewLabel(fmt.Sprintf(tr("Saved connections with integrations enabled: %d.\n\nClose the app and existing client sessions before updating. Disconnect each connection before uninstalling. After moving the app or switching from a portable copy, use Save & Apply from its permanent location to repair adapter paths. Uninstalling preserves profiles and vault secrets; Delete in the app removes a saved connection and its secret."), active))
		maintenance.Wrapping = fyne.TextWrapWord
		content := container.NewVBox(identity, updates.aboutContent(), widget.NewSeparator(), container.NewHBox(widget.NewLabel(tr("Made & designed by")), credit), docs,
			widget.NewAccordion(widget.NewAccordionItem(tr("Moving, updating & removing"), maintenance)))
		popup := newAppDialog(tr("About MCP Connect"), container.NewVScroll(content), w)
		popup.Resize(fyne.NewSize(560, 480))
		popup.Show()
	})
	aboutButton.Importance = widget.LowImportance
	brandRow := container.NewBorder(nil, nil, container.NewHBox(logo, brand), aboutButton)
	sidebarTop := container.NewVBox(brandRow, spacer(10), widget.NewLabelWithStyle(tr("CONNECTIONS"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	versionNote := canvas.NewText("MCP Connect · v"+core.Version, neutralTone)
	versionNote.TextSize = 11
	signature := canvas.NewText(tr("Made & designed by"), neutralTone)
	signature.TextSize = 11
	author := widget.NewHyperlink("SeredaLabs", &url.URL{Scheme: "https", Host: "github.com", Path: "/SeredaLabs"})
	author.TextStyle = fyne.TextStyle{Bold: true}
	// Match the hyperlink's built-in text inset without adding vertical space.
	creditLine := func(text fyne.CanvasObject) fyne.CanvasObject {
		return container.New(layout.NewCustomPaddedLayout(0, 0, a.Settings().Theme().Size(theme.SizeNameInnerPadding), a.Settings().Theme().Size(theme.SizeNameInnerPadding)), text)
	}
	credits := container.NewVBox(creditLine(versionNote), creditLine(signature), author)
	sidebarFooter := container.NewVBox(add, updates.sidebar, spacer(4), credits)
	sidebar := pad(container.NewBorder(sidebarTop, sidebarFooter, nil, nil, list), 12)

	shell := container.New(&shellLayout{}, sidebar, right)
	hintLayer := container.New(&hintLayerLayout{})
	for _, check := range []*hintCheck{claude, codex, desktop, chatgpt} {
		check.hint.layer = hintLayer
	}
	for _, button := range append([]*hintButton{test, save}, authMethod.buttons...) {
		button.hint.layer = hintLayer
	}
	for _, key := range core.ClientIDs {
		clientActions[key].hint.layer = hintLayer
		retryButtons[key].hint.layer = hintLayer
	}
	w.SetContent(container.NewStack(shell, hintLayer))
	reload()
	clear()
	if len(connections) > 0 {
		list.Select(0)
	}

	w.SetCloseIntercept(func() {
		if busy {
			dialog.ShowInformation(tr("Action in progress"), tr("Wait for the current action to finish before closing."), w)
			return
		}
		confirmDiscard(func() {
			loading = true
			password.SetText("")
			w.SetCloseIntercept(nil)
			w.Close()
		})
	})
	stop := make(chan struct{})
	if monitor {
		go func() {
			tick := time.NewTicker(2 * time.Second)
			defer tick.Stop()
			for {
				select {
				case <-stop:
					return
				case <-tick.C:
				}
				var target core.Connection
				fyne.DoAndWait(func() {
					if !busy && savedProfile != nil {
						target = *savedProfile
					}
				})
				if target.ID == "" {
					continue
				}
				snapshot := store.Activity(target)
				fyne.DoAndWait(func() {
					select {
					case <-stop:
						return
					default:
					}
					if busy || savedProfile == nil || *savedProfile != target {
						return
					}
					changed := target != observed || !maps.Equal(activity.Live, snapshot.Live)
					observed, activity = target, snapshot
					if changed {
						refreshStatus()
					}
				})
			}
		}()
	}
	w.SetOnClosed(func() {
		close(stop)
		for _, key := range core.ClientIDs {
			clientActions[key].hint.leave()
			retryButtons[key].hint.leave()
		}
		for _, check := range []*hintCheck{claude, codex, desktop, chatgpt} {
			check.hint.leave()
		}
		for _, button := range append([]*hintButton{test, save}, authMethod.buttons...) {
			button.hint.leave()
		}
	})
	if updates.auto.Checked {
		updates.checkNow()
	}
	return w
}

var ink = color.NRGBA{R: 26, G: 39, B: 62, A: 255}

type connectTheme struct{}

func (*connectTheme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameBackground:
		return color.NRGBA{246, 248, 252, 255}
	case theme.ColorNameForeground:
		return ink
	case theme.ColorNamePrimary:
		return color.NRGBA{54, 96, 228, 255}
	case theme.ColorNameSuccess:
		return greenTone
	case theme.ColorNameWarning:
		return amberTone
	case theme.ColorNameError:
		return redTone
	case theme.ColorNameButton:
		return color.NRGBA{235, 240, 248, 255}
	case theme.ColorNameInputBackground:
		return color.NRGBA{248, 250, 253, 255}
	case theme.ColorNameInputBorder:
		return color.NRGBA{124, 139, 160, 255}
	case theme.ColorNameSeparator:
		return color.NRGBA{222, 229, 239, 255}
	case theme.ColorNameSelection:
		return color.NRGBA{220, 231, 255, 255}
	case theme.ColorNamePlaceHolder:
		return neutralTone
	}
	return theme.DefaultTheme().Color(n, theme.VariantLight)
}
func (*connectTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNameText:
		return 14
	case theme.SizeNamePadding:
		return 4
	case theme.SizeNameInputRadius:
		return 8
	case theme.SizeNameInputBorder:
		return 1
	}
	return theme.DefaultTheme().Size(n)
}
func (*connectTheme) Font(s fyne.TextStyle) fyne.Resource     { return theme.DefaultTheme().Font(s) }
func (*connectTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return theme.DefaultTheme().Icon(n) }
func pad(o fyne.CanvasObject, amount float32) *fyne.Container {
	return container.New(layout.NewCustomPaddedLayout(amount, amount, amount, amount), o)
}
func spacer(h float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(1, h))
	return r
}
func panel(o fyne.CanvasObject, padding float32) fyne.CanvasObject {
	bg := canvas.NewRectangle(color.White)
	bg.CornerRadius = 12
	bg.StrokeColor = color.NRGBA{229, 234, 243, 255}
	bg.StrokeWidth = 1
	return container.NewStack(bg, pad(o, padding))
}

type shellLayout struct{}

func (*shellLayout) MinSize(objects []fyne.CanvasObject) fyne.Size { return fyne.NewSize(960, 740) }
func (*shellLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(fyne.NewSize(220, size.Height))
	objects[1].Move(fyne.NewPos(220, 0))
	objects[1].Resize(fyne.NewSize(size.Width-220, size.Height))
}

// A compact action beside a section heading uses the same text and icon size,
// with less surrounding padding than the main footer buttons.
type headerActionTheme struct{ fyne.Theme }

func (t *headerActionTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == theme.SizeNameInnerPadding {
		return 4
	}
	return t.Theme.Size(name)
}

// The status card supplies its own insets around the explanation.
type statusTextTheme struct{ fyne.Theme }

func (t *statusTextTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == theme.SizeNameInnerPadding {
		return 0
	}
	return t.Theme.Size(name)
}
