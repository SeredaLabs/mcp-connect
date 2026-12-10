package core

import "encoding/json"

// VSCodeManualSettings only exports guidance. It never detects or mutates a
// client and is deliberately not registered as an automatic ClientAdapter.
// Configuration formats and compatibility guidance stay in this client file.
func VSCodeManualSettings(executable, id string) []ClientSettings {
	type entry struct {
		Type    string   `json:"type"`
		Command string   `json:"command"`
		Args    []string `json:"args"`
		Tools   []string `json:"tools,omitempty"`
	}
	local := entry{Type: "stdio", Command: executable, Args: []string{"serve", id}}
	copilot := local
	copilot.Tools = []string{"*"}
	encode := func(root string, e entry) string {
		data, _ := json.MarshalIndent(map[string]map[string]entry{root: {id: e}}, "", "  ")
		return string(data)
	}
	return []ClientSettings{
		{Title: "VS Code · Copilot (recommended)", Instructions: "In VS Code, run Chat: Open Customizations, select MCP Servers, then add a server to Global > Copilot Global. Merge this entry into the Copilot user mcp-config.json (normally ~/.copilot/mcp-config.json). Run MCP Connect on the same computer as the harness. Verify a tool call in the intended session.", CopyText: encode("mcpServers", copilot)},
		{Title: "VS Code · Local compatibility", Instructions: "For the deprecated Local harness only: run MCP: Open User Configuration and merge this entry into the editor-managed mcp.json. This servers format is different from native Copilot configuration. Local is scheduled for removal in February 2027; prefer the Copilot format for new setups.", CopyText: encode("servers", local)},
	}
}
