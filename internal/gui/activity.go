package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/SeredaLabs/mcp-connect/internal/core"
	"image/color"
	"strings"
)

func (g guidance) activityText(key string) string {
	if g.uk {
		if uk := map[string]string{
			core.Connected: "Підключено", core.Loaded: "Список отримано", core.Attention: "Потрібна увага",
			"Session connected": "Сесію відкрито", "Session ended": "Сесію завершено", "Session lost": "Зв’язок втрачено", "Handshake failed": "Помилка підключення",
			"Tool list failed": "Помилка отримання списку", "Tool list changed": "Список інструментів змінено", "Tool list page received": "Отримано частину списку", "Tool list received": "Список інструментів отримано", "Tool call": "Виклик інструмента",
			"Configured": "Налаштовано", "Not selected": "Не вибрано", "App not found": "Не знайдено", "Setup failed": "Помилка", "Pending": "Очікує змін", "Disabled": "Вимкнено",
			"Server not checked": "Не перевірено", "Check failed": "Помилка", "Profile disabled": "Вимкнено",
		}[key]; uk != "" {
			return uk
		}
	}
	return key
}
func liveStatus(value string, tone color.NRGBA, live string) (string, color.NRGBA) {
	if value == "Configured" {
		switch live {
		case core.Loaded, core.Connected:
			return live, greenTone
		case core.Attention:
			return live, amberTone
		}
	}
	return value, tone
}
func (g guidance) activityHint(value string) string {
	switch value {
	case core.Loaded:
		return g.text("The tool list was sent to the app in this session.", "У поточній сесії список інструментів передано програмі.")
	case core.Connected:
		return g.text("Session active. Waiting for a complete tool list.", "Сесія активна. Очікуємо повний список інструментів.")
	case core.Attention:
		return g.text("Check Activity, test the server and restart the app.", "Перевірте історію, протестуйте сервер і перезапустіть програму.")
	}
	return ""
}
func clientTitle(g guidance, id string) string {
	switch id {
	case "manual":
		return g.text("Manual or legacy", "Вручну або старий запис")
	case "vscode":
		return "VS Code"
	}
	return core.ClientName(id)
}
func activityContent(g guidance, act core.Activity, key string) fyne.CanvasObject {
	var events []core.ActivityRow
	for _, row := range act.History {
		if key == "" || row.Client == key {
			events = append(events, row)
		}
	}
	if len(events) == 0 {
		l := widget.NewLabel(g.text("No recorded sessions yet. Restart the configured app and open a new chat.", "Сесій ще немає. Перезапустіть налаштовану програму й відкрийте новий чат."))
		l.Wrapping = fyne.TextWrapWord
		return l
	}
	list := widget.NewList(func() int { return len(events) }, func() fyne.CanvasObject {
		title := widget.NewLabel("Event")
		title.Truncation = fyne.TextTruncateEllipsis
		return container.NewVBox(title, widget.NewLabel("Time"))
	}, func(id widget.ListItemID, obj fyne.CanvasObject) {
		row := events[id]
		items := obj.(*fyne.Container).Objects
		title := g.activityText(row.Action)
		if row.Tool != "" {
			title += " · " + row.Tool
		}
		l := items[0].(*widget.Label)
		l.Importance = widget.MediumImportance
		if row.Failed {
			l.Importance = widget.DangerImportance
			if row.Issue != "" {
				title = strings.SplitN(core.IssueMessage(row.Issue, g.uk), ". ", 2)[0]
			} else if row.Action == "Tool call" || row.Action == "Session ended" {
				title = g.text("Error · ", "Помилка · ") + title
			}
		}
		l.SetText(title)
		items[1].(*widget.Label).SetText(row.At.Local().Format("02.01.2006 15:04:05") + "   ·   " + clientTitle(g, row.Client))
	})
	note := widget.NewLabel(g.text("Local history · No tool arguments or results stored.", "Локальна історія · Аргументи й результати не зберігаються."))
	note.Wrapping = fyne.TextWrapWord
	list.OnSelected = func(id widget.ListItemID) {
		row := events[id]
		text := core.IssueMessage(row.Issue, g.uk)
		if text == "" {
			text = g.activityText(row.Action)
			if row.Tool != "" {
				text += " · " + row.Tool
			}
			if row.Failed {
				text = g.text("Error · ", "Помилка · ") + text
			}
		}
		note.SetText(text)
	}
	return container.NewBorder(nil, note, nil, nil, list)
}

type diagnosticRow struct {
	key, value, hint string
	tone             color.NRGBA
	legacy           bool
}

func diagnostics(g guidance, rows []diagnosticRow, server string, act core.Activity, all bool, settings, upgrade func(string)) fyne.CanvasObject {
	box := container.NewVBox()
	add := func(title, value, hint string, tone color.NRGBA, actions ...fyne.CanvasObject) {
		l := widget.NewLabel(hint)
		l.Wrapping = fyne.TextWrapWord
		h := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		block := container.NewVBox(container.NewBorder(nil, nil, nil, newIndicator(value, tone), h), l)
		if len(actions) > 0 {
			block.Add(container.NewHBox(actions...))
		}
		box.Add(panel(block, 8))
	}
	hint := g.text("Use Test Server to check access and list tools.", "Натисніть «Перевірити сервер», щоб перевірити доступ і список інструментів.")
	tone := neutralTone
	if strings.HasPrefix(server, "Verified") || strings.HasPrefix(server, "Перевірено") {
		tone = greenTone
		hint = g.text("Server access verified separately from app sessions.", "Доступ до сервера перевірено окремо від сесій програм.")
		server = strings.Replace(server, "Verified", g.text("Verified", "Перевірено"), 1)
	} else if server == tr("Check failed") {
		tone = redTone
		hint = g.text("See the server tab for the last error. Check the address and credentials.", "Перегляньте помилку на вкладці сервера. Перевірте адресу й дані доступу.")
	}
	add(g.text("Server", "Сервер"), g.activityText(server), hint, tone)
	for _, r := range rows {
		for _, event := range act.History {
			if r.legacy || r.value == core.Loaded {
				break
			}
			if event.Client != r.key {
				continue
			}
			if msg := core.IssueMessage(event.Issue, g.uk); msg != "" {
				r.hint = g.text("Last error · ", "Остання помилка · ") + msg
				break
			}
			if event.Action != "Session ended" {
				break
			}
		}
		var buttons []fyne.CanvasObject
		if r.value == "Configured" || g.activityHint(r.value) != "" {
			buttons = append(buttons, widget.NewButton(g.text("App settings", "Налаштування програми"), func() { settings(r.key) }))
			if r.legacy && upgrade != nil {
				buttons = append(buttons, widget.NewButton(g.text("Enable live status", "Увімкнути статуси"), func() { upgrade(r.key) }))
			}
		}
		add(clientTitle(g, r.key), g.activityText(r.value), r.hint, r.tone, buttons...)
	}
	if all {
		for _, key := range []string{"manual", "vscode"} {
			if v := act.Live[key]; v != "" {
				_, tone := liveStatus("Configured", blueTone, v)
				add(clientTitle(g, key), g.activityText(v), g.activityHint(v), tone)
			}
		}
	}
	return container.NewVScroll(box)
}
func showActivityDialog(w fyne.Window, g guidance, key string, rows []diagnosticRow, server string, act core.Activity, info fyne.CanvasObject, tab int, settings, upgrade func(string), refresh func(int)) *container.AppTabs {
	title := g.text("Connection details", "Деталі підключення")
	if key != "" {
		title = clientTitle(g, key)
	}
	var closeDialog func()
	wrap := func(fn func(string)) func(string) {
		if fn == nil {
			return nil
		}
		return func(key string) { closeDialog(); fn(key) }
	}
	tabs := container.NewAppTabs(
		container.NewTabItem(g.text("Diagnostics", "Діагностика"), diagnostics(g, rows, server, act, key == "", wrap(settings), wrap(upgrade))),
		container.NewTabItem(g.text("Activity", "Історія"), activityContent(g, act, key)),
		container.NewTabItem(g.text("Server & tools", "Сервер та інструменти"), info))
	tabs.SelectIndex(tab)
	reload := widget.NewButtonWithIcon(g.text("Refresh", "Оновити"), theme.ViewRefreshIcon(), func() { idx := tabs.SelectedIndex(); closeDialog(); refresh(idx) })
	popup := newAppDialog(title, tabs, w, reload)
	closeDialog = popup.Hide
	popup.Resize(fyne.NewSize(650, 600))
	popup.Show()
	return tabs
}
