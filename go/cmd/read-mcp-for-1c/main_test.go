package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"read-mcp-for-1c/internal/aidata"
	"read-mcp-for-1c/internal/config"
	mcpserver "read-mcp-for-1c/internal/mcp"
)

func TestLargeResultsOverStdio(t *testing.T) {
	// Run the real entry point in a child, keeping test output off its stdout.
	if os.Getenv("TEST_READ_MCP_STDIO") == "1" {
		main()
		os.Exit(0)
	}

	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == aidata.PingPath {
			fmt.Fprint(w, `{"success":true,"service":"ai-data-read","status":"ok"}`)
			return
		}
		var request struct {
			ReportID string `json:"reportId"`
		}
		if r.URL.Path != aidata.DCSRenderPath || json.NewDecoder(r.Body).Decode(&request) != nil {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		// Both synthetic HTTP responses fit the 6 MiB AIDataRead limit.
		columns, value := 12, "123"
		if request.ReportID == "xml" {
			columns, value = 1, strings.Repeat("<a>42</a>", 72)
		}
		fmt.Fprint(w, `{"success":true,"service":"ai-data-read","mode":"dcs-render","tableDocument":{"truncated":false,"cells":[`)
		for i := 0; i < 5000*columns; i++ {
			if i > 0 {
				fmt.Fprint(w, ",")
			}
			fmt.Fprintf(w, `{"row":%d,"column":%d,"text":"%s","type":"Undefined","value":null,"valueAvailable":false}`,
				i/columns+1, i%columns+1, value)
		}
		fmt.Fprint(w, `]}}`)
	}))
	defer service.Close()

	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestLargeResultsOverStdio$")
	cmd.Env = append(os.Environ(), "TEST_READ_MCP_STDIO=1",
		config.BaseURLEnv+"="+service.URL, config.UsernameEnv+"=test", config.PasswordEnv+"=test",
		config.CacheRootEnv+"="+t.TempDir(), config.TimeoutEnv+"=60", config.VerifyTLSEnv+"=true")
	cmd.Stderr = os.Stderr
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), &mcp.CommandTransport{Command: cmd}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	call := func(name string, args map[string]any) *mcp.CallToolResult {
		t.Helper()
		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return result
	}
	large := call(mcpserver.ToolRender, map[string]any{"report_id": "table", "schema_xml": "<schema/>"})
	table := large.StructuredContent.(map[string]any)["tableDocument"].(map[string]any)
	cells := table["cells"].([]any)
	if len(cells) != 60000 || table["truncated"] != false {
		t.Fatalf("cells = %d, truncated = %v", len(cells), table["truncated"])
	}
	last := cells[len(cells)-1].(map[string]any)
	if last["row"] != float64(5000) || last["column"] != float64(12) || last["text"] != "123" {
		t.Fatalf("last cell = %v", last)
	}

	xml := call(mcpserver.ToolRender, map[string]any{"report_id": "xml", "schema_xml": "<schema/>"})
	diagnostic := xml.StructuredContent.(map[string]any)
	if diagnostic["ok"] != false || diagnostic["error_kind"] != "result_too_large" ||
		!strings.Contains(diagnostic["message"].(string), "maxRows") {
		t.Fatalf("unexpected size diagnostic: %v", diagnostic["error_kind"])
	}

	ping := call(mcpserver.ToolPing, nil)
	var text map[string]any
	if err := json.Unmarshal([]byte(ping.Content[0].(*mcp.TextContent).Text), &text); err != nil {
		t.Fatal(err)
	}
	if text["status"] != "ok" || ping.StructuredContent.(map[string]any)["status"] != "ok" {
		t.Fatal("expected a successful ping in both representations after a large response")
	}
}
