package core

import "encoding/json"

// VSCodeManualSettings only exports guidance. It never detects or mutates a
// client and is deliberately not registered as an automatic ClientAdapter.
// Configuration formats and compatibility guidance stay in this client file.
func VSCodeManualSettings(executable, id string) []ClientSettings {
	return VSCodeProfileSettings(executable, id, "")
}
func VSCodeProfileSettings(executable, id, name string) []ClientSettings {
	type entry struct {
		Type    string   `json:"type"`
		Command string   `json:"command"`
		Args    []string `json:"args"`
		Tools   []string `json:"tools,omitempty"`
	}
	local := entry{Type: "stdio", Command: executable, Args: []string{"serve", id, "vscode"}}
	copilot := local
	copilot.Tools = []string{"*"}
	encode := func(root string, e entry) string {
		data, _ := json.MarshalIndent(map[string]map[string]entry{root: {serverKey(name, id): e}}, "", "  ")
		return string(data)
	}
	return []ClientSettings{
		{Title: "VS Code · Copilot (recommended)", Instructions: "1. Run Chat: Open Customizations → MCP Servers.\n2. Add a server to Global > Copilot Global (user mcp-config.json).\n3. Merge the entry below, then verify a tool call. Use MCP Connect on the same computer as the Copilot harness.", CopyText: encode("mcpServers", copilot)},
		{Title: "VS Code · Local compatibility", Instructions: "1. Run MCP: Open User Configuration.\n2. Merge this entry into the editor-managed mcp.json.\nFor the deprecated Local harness only (removal scheduled February 2027). Prefer Copilot for new setups.", CopyText: encode("servers", local)},
	}
}
