package mcpserver

import (
	"bytes"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"read-mcp-for-1c/internal/aidata"
	"read-mcp-for-1c/internal/artifacts"
)

func responseToolResult(payload any, persistArtifacts bool, output any, cacheRoot string) *mcp.CallToolResult {
	if persistArtifacts {
		if envelope, ok := payload.(map[string]any); ok {
			payload = artifacts.PersistRenderArtifacts(envelope, output, cacheRoot)
		}
	}
	return toolResult(payload)
}

func toolResult(payload any) *mcp.CallToolResult {
	data, err := json.Marshal(payload)
	if err != nil {
		data, _ = json.Marshal(internalErrorEnvelope())
	}

	// The SDK sends this JSON twice. In the text copy only quotes and
	// backslashes still need escaping, since json.Marshal already escaped
	// HTML and control characters. Count them without building another frame.
	// Leave room for the JSON-RPC envelope, SDK metadata and request ID.
	const maxContentBytes = mcp.DefaultMaxLineLength - 1024
	if 2*len(data)+bytes.Count(data, []byte{'"'})+bytes.Count(data, []byte{'\\'}) > maxContentBytes {
		data, _ = json.Marshal((&aidata.LocalError{
			ErrorKind: "result_too_large",
			Message:   "Результат слишком велик для передачи по stdio. Уменьшите limits.maxRows, limits.maxColumns или limits.maxCells и повторите вызов.",
		}).Envelope())
	}
	return &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: string(data)}},
		StructuredContent: json.RawMessage(data),
	}
}

func internalErrorEnvelope() aidata.Envelope {
	return (&aidata.LocalError{
		ErrorKind: "internal_error",
		Message:   "Internal MCP error.",
		Details:   map[string]any{},
	}).Envelope()
}
