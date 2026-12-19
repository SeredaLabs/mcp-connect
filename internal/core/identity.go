package core

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/SeredaLabs/mcp-connect/assets"
	"strings"
)

// The client key is a display handle. Only the opaque argument identifies the
// profile in the store and vault. Do not adopt arbitrary third-party aliases.
func serverKey(name, id string) string {
	if strings.TrimSpace(name) == "" {
		return id
	}
	key := chatGPTServerName(name)
	if idPattern.MatchString(key) || key == "connection" {
		key = "connect-" + key
	}
	return key
}

func registrationKey(entries map[string]Registration, id, route string) (string, error) {
	key := ""
	for name, r := range entries {
		if name != id && !(name == serverKey(name, id) && name != "" && len(r.Args) == 3 && ownedBy(r, id, route)) {
			continue
		}
		if key != "" {
			return "", errors.New("Multiple entries for this profile. Check the app configuration")
		}
		key = name
	}
	if key == "" {
		key = id
	}
	return key, nil
}
func newKey(entries map[string]Registration, old string, request RegistrationRequest) (string, error) {
	if !request.Enabled {
		return old, nil
	}
	key := serverKey(request.Name, request.ID)
	if key != old {
		if _, exists := entries[key]; exists {
			return "", errors.New("App already has a server with this name. Rename the connection and try again")
		}
	}
	return key, nil
}

var logoURL = "data:image/png;base64," + base64.StdEncoding.EncodeToString(assets.Icon)

// Customize only the local handshake. Keep the remote capability and extension
// fields intact, and never send the local display name to the remote server.
func brandedResult(data json.RawMessage, name string) json.RawMessage {
	if name == "" {
		return data
	}
	var result, info map[string]json.RawMessage
	if json.Unmarshal(data, &result) != nil || json.Unmarshal(result["serverInfo"], &info) != nil || info == nil {
		return data
	}
	set := func(k string, v any) { info[k], _ = json.Marshal(v) }
	set("name", chatGPTServerName(name))
	set("title", name)
	set("version", Version)
	set("description", "Local MCP connection via MCP Connect by SeredaLabs")
	set("websiteUrl", "https://github.com/SeredaLabs/mcp-connect")
	set("icons", []map[string]string{{"src": logoURL, "mimeType": "image/png"}})
	result["serverInfo"], _ = json.Marshal(info)
	out, err := json.Marshal(result)
	if err != nil || len(out) > MaxMessage-1024 {
		return data
	}
	return out
}
