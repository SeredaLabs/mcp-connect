package core

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestVSCodeManualFormats(t *testing.T) {
	options := VSCodeManualSettings("/Apps/MCP Connect/mcp-connect", "mcp-0123456789abcdef")
	if len(options) != 2 {
		t.Fatal("missing compatibility format")
	}
	for n, file := range []string{"copilot.json", "local.json"} {
		fixture, err := os.ReadFile("testdata/vscode/" + file)
		if err != nil {
			t.Fatal(err)
		}
		var want, got any
		if err = json.Unmarshal(fixture, &want); err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal([]byte(options[n].CopyText), &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(want, got) {
			t.Fatalf("%s export differs from fixture: %s", file, options[n].CopyText)
		}
		if options[n].ConfigPath != "" || options[n].URL != nil {
			t.Fatal("manual export must not imply automatic installation")
		}
	}
	if !strings.Contains(options[0].Instructions, "Copilot Global") || !strings.Contains(options[1].Instructions, "deprecated") {
		t.Fatal("missing destination or compatibility guidance")
	}
}
