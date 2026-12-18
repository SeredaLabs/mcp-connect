package gui

import (
	"fyne.io/fyne/v2/lang"
	"github.com/SeredaLabs/mcp-connect/internal/core"
)

type guidance struct{ uk bool }

func systemGuidance() guidance {
	return guidance{uk: lang.SystemLocale().LanguageString() == "uk"}
}

func (g guidance) text(en, uk string) string {
	if g.uk {
		return uk
	}
	return en
}

func (g guidance) client(client string) string {
	switch client {
	case "codex":
		return g.text("Recommended. ChatGPT Desktop and Codex share one local MCP entry on this computer. Restart the app and check /mcp. Selecting this replaces the optional plugin when you apply.",
			"Рекомендовано. ChatGPT Desktop та Codex використовують спільний локальний запис MCP. Після збереження перезапустіть програму й перевірте /mcp. Цей спосіб замінить плагін.")
	case "chatgpt":
		return g.text("Optional. Choose this instead of direct setup to use the Plugins menu. Restart ChatGPT Desktop and enable the plugin in a local chat. It can also appear in Codex.",
			"Додатковий спосіб через меню Plugins замість прямого підключення. Перезапустіть ChatGPT Desktop і ввімкніть плагін у локальному чаті. Плагін може відображатися і в Codex.")
	case "claude":
		return g.text("For Claude Code in a terminal, across your projects. Skip this if you only use Claude Desktop. Start a new terminal session and enter /mcp.",
			"Для Claude Code у терміналі в усіх ваших проєктах. Якщо користуєтесь лише Claude Desktop, залиште вимкненим. У новій сесії Claude Code введіть /mcp.")
	case "claude-desktop":
		return g.text("For Claude Desktop chat and local Code tabs. Quit Claude completely and reopen it. Web and mobile chats use separate settings.",
			"Для чату Claude Desktop та локальної вкладки Code. Повністю закрийте Claude й відкрийте знову. Вебверсія та мобільні чати налаштовуються окремо.")
	}
	return ""
}

func (g guidance) test() string {
	return g.text("Check server access and list tools. App settings stay unchanged.", "Перевірити доступ до сервера й отримати інструменти. Налаштування програм не зміняться.")
}
func (g guidance) apply() string {
	return g.text("Save the profile and configure selected apps. Unchecking an app removes its entry. If you moved MCP Connect, this updates its paths.",
		"Зберегти профіль та налаштувати вибрані програми. Зняття галочки видаляє запис. Якщо ви перемістили MCP Connect, шляхи оновляться.")
}

func (g guidance) missing(key string) string {
	switch key {
	case "claude":
		return g.text("Install Claude Code or uncheck it if you only use Desktop.", "Установіть Claude Code або зніміть галочку, якщо потрібен лише Desktop.")
	case "claude-desktop":
		return g.text("Open Claude Desktop once, then try Save & Apply again.", "Запустіть Claude Desktop і повторіть Save & Apply.")
	case "chatgpt":
		return g.text("Check ChatGPT Desktop and its Codex CLI. Try updating ChatGPT.", "Перевірте ChatGPT Desktop і Codex CLI. Спробуйте оновити ChatGPT.")
	default:
		return g.text("Update ChatGPT Desktop or install the Codex CLI, then retry.", "Оновіть ChatGPT Desktop або встановіть Codex CLI та повторіть спробу.")
	}
}

func (g guidance) status(key, value string, chosen bool, state core.ClientState, failure error) string {
	switch value {
	case "App not found":
		return g.missing(key)
	case "Pending":
		if !chosen {
			return g.text("Save & Apply will remove this profile’s entry.", "Save & Apply видалить запис цього профілю.")
		}
		if state.Repair {
			return g.text("MCP Connect moved. Save & Apply will update the path.", "MCP Connect переміщено. Save & Apply оновить шлях.")
		}
		if state.Disabled {
			return g.text("Disabled in the client. Use Save & Apply to enable it.", "Вимкнено в клієнті. Натисніть Save & Apply, щоб увімкнути.")
		}
		return g.text("Choose Save & Apply to finish setup.", "Натисніть Save & Apply для завершення налаштування.")
	case "Setup failed":
		if failure == nil {
			failure = state.Err
		}
		if failure != nil {
			return g.text("Check the app settings and retry. ", "Перевірте налаштування програми й повторіть спробу. ") + failure.Error()
		}
	case "Disabled":
		return g.text("Enable the profile and choose Save & Apply.", "Увімкніть профіль і натисніть Save & Apply.")
	case "Not selected":
		return g.text("Select this option and choose Save & Apply.", "Поставте галочку й натисніть Save & Apply.")
	}
	return g.client(key)
}

func authenticationHint(mode string) string {
	switch mode {
	case core.AuthBearer:
		return "Use a token issued by this MCP server. Paste the token only, without the Bearer prefix."
	case core.AuthAPIKey:
		return "Use the API key and header name required by this MCP server."
	default:
		return "Use the MCP server's username and password, not your ChatGPT or Claude account login."
	}
}
