package gui

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/SeredaLabs/mcp-connect/internal/core"
)

func clientStatus(s core.ClientState, enabled, chosen, pending, failed, available bool) (string, color.NRGBA) {
	if chosen && enabled && !available && s.Err == nil && (!s.Registered || s.Repair || s.Disabled) {
		return "App not found", amberTone
	}
	if pending {
		return "Pending", amberTone
	}
	if failed || s.Err != nil {
		return "Setup failed", redTone
	}
	if !enabled && !s.Registered {
		return "Disabled", neutralTone
	}
	if s.Registered != (chosen && enabled) || s.Disabled || s.Repair {
		return "Pending", amberTone
	}
	if !chosen {
		return "Not selected", neutralTone
	}
	return "Configured", blueTone
}

func integrationSummary(results map[string]core.ClientResult) (string, int) {
	var lines []string
	failed := 0
	for _, client := range core.ClientIDs {
		r, ok := results[client]
		if !ok {
			continue
		}
		message := tr("No active entry")
		if r.On {
			message = tr("Configured · restart the client")
			if client == "chatgpt" {
				message = tr("Plugin installed · enable in a local-execution chat")
			}
		}
		if r.Err != nil {
			failed++
			message = tr(r.Err.Error()) + tr(" · use Retry")
		}
		lines = append(lines, core.ClientName(client)+": "+message)
	}
	lines = append(lines, tr("Registration does not confirm that the client has loaded its tools."))
	if codex, ok := results["codex"]; ok && codex.On {
		if plugin, ok := results["chatgpt"]; ok && plugin.On {
			lines = append(lines, tr("OpenAI: the plugin may also appear in Codex. If both entries appear, enable only one in that Codex session."))
		}
	}
	if failed > 0 {
		lines = append([]string{fmt.Sprintf(tr("%d client action(s) need attention. Successful actions are retained."), failed)}, lines...)
	}
	return strings.Join(lines, "\n"), failed
}
