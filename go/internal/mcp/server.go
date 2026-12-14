// Package mcpserver exposes the AIDataRead MCP tools over stdio.
//
// Every tool uses the official Go MCP SDK low-level ToolHandler, which performs
// no input validation and returns the CallToolResult as-is. That mirrors the
// Python implementation's validate_input=False: locally invalid arguments
// become a normal ToolResult with the contract invalid_argument object instead
// of a protocol validation error, and no HTTP request is made. A narrow
// receiving middleware additionally turns an unknown tool name into the same
// contract-shaped ToolResult the Python server returns.
package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"read-mcp-for-1c/internal/aidata"
	"read-mcp-for-1c/internal/config"
)

// ServerName is the MCP serverInfo name.
const ServerName = "read-mcp"

const callToolMethodName = "tools/call"

// New builds the stdio MCP server for one explicit AIDataRead connection.
func New(settings config.Settings, version string) *mcp.Server {
	client := aidata.New(settings)
	server := mcp.NewServer(
		&mcp.Implementation{Name: ServerName, Version: version},
		nil,
	)
	for _, spec := range toolSpecs {
		spec := spec
		server.AddTool(
			&mcp.Tool{
				Name:        spec.name,
				Description: spec.description,
				InputSchema: spec.schema,
			},
			func(
				ctx context.Context,
				request *mcp.CallToolRequest,
			) (*mcp.CallToolResult, error) {
				return callTool(
					ctx,
					client,
					settings.CacheRoot,
					spec,
					request.Params.Arguments,
				), nil
			},
		)
	}
	server.AddReceivingMiddleware(
		orderToolsMiddleware(),
		unknownToolMiddleware(),
	)
	return server
}

// orderToolsMiddleware keeps the protocol-visible tool order identical to the
// Python server. The SDK stores tools in a map and lists them alphabetically;
// the published contract identifies tools by name and schema, but preserving
// the documented order avoids a gratuitous behavioral difference.
func orderToolsMiddleware() mcp.Middleware {
	order := make(map[string]int, len(toolSpecs))
	for index, spec := range toolSpecs {
		order[spec.name] = index
	}
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(
			ctx context.Context,
			method string,
			request mcp.Request,
		) (mcp.Result, error) {
			result, err := next(ctx, method, request)
			if err != nil || method != "tools/list" {
				return result, err
			}
			list, ok := result.(*mcp.ListToolsResult)
			if !ok {
				return result, err
			}
			sort.SliceStable(list.Tools, func(first, second int) bool {
				return order[list.Tools[first].Name] < order[list.Tools[second].Name]
			})
			return list, nil
		}
	}
}

// unknownToolMiddleware is deliberately narrow: it only replaces the SDK's
// JSON-RPC "unknown tool" error for tools/call with the contract-shaped
// ToolResult the Python server returns. Every known tool and every other MCP
// method continues to the SDK handler unchanged.
func unknownToolMiddleware() mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(
			ctx context.Context,
			method string,
			request mcp.Request,
		) (mcp.Result, error) {
			if method == callToolMethodName {
				if call, ok := request.(*mcp.CallToolRequest); ok &&
					call.Params != nil {
					if _, known := toolsByName[call.Params.Name]; !known {
						return toolResult(invalidArgument(
							"Unknown tool.",
							map[string]any{"tool": call.Params.Name},
						).Envelope()), nil
					}
				}
			}
			return next(ctx, method, request)
		}
	}
}

func callTool(
	ctx context.Context,
	client *aidata.Client,
	cacheRoot string,
	spec toolSpec,
	raw json.RawMessage,
) *mcp.CallToolResult {
	arguments, localError := validateArguments(spec.schema, raw)
	if localError != nil {
		return toolResult(localError.Envelope())
	}

	var payload any
	switch spec.method {
	case http.MethodGet:
		payload, localError = client.Get(ctx, spec.path)
	case http.MethodPost:
		body, err := encodeJSON(spec.buildBody(arguments))
		if err != nil {
			return toolResult(internalErrorEnvelope())
		}
		payload, localError = client.Post(ctx, spec.path, body)
	default:
		return toolResult(internalErrorEnvelope())
	}
	if localError != nil {
		return toolResult(localError.Envelope())
	}

	return responseToolResult(payload, spec.persistArtifacts, arguments["output"], cacheRoot)
}
