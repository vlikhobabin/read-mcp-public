package mcpserver

import (
	"net/http"

	"read-mcp-for-1c/internal/aidata"
)

const (
	ToolValidate       = "validate_1c_query"
	ToolExecute        = "execute_1c_query"
	ToolDCSExecute     = "execute_dcs_schema"
	ToolRender         = "render_dcs_schema"
	ToolPing           = "ping_service"
	ToolInfo           = "get_service_info"
	ToolReportList     = "list_builtin_reports"
	ToolReportDescribe = "describe_builtin_report"
	ToolReportRun      = "run_builtin_report"

	ToolVersionList    = "list_object_versions"
	ToolVersionCompare = "compare_object_versions"

	MaxQueryTextChars = 65536
	MaxParameters     = 64
)

type toolSpec struct {
	name        string
	description string
	schema      map[string]any

	method           string
	path             string
	buildBody        func(map[string]any) requestBody
	persistArtifacts bool
}

var toolSpecs = []toolSpec{
	{
		name:        ToolValidate,
		method:      http.MethodPost,
		path:        aidata.QueryValidatePath,
		buildBody:   buildQueryBody,
		description: "Parse and admit a read-only 1C query without executing it.",
		schema: objectSchema(
			map[string]any{
				"query_text": queryTextProperty(
					"Read-only 1C query text to parse and admit.",
				),
				"parameters":     parametersProperty(),
				"limits":         limitsProperty(),
				"correlation_id": correlationProperty(),
				"requested_user": requestedUserProperty(),
			},
			"query_text",
		),
	},
	{
		name:        ToolExecute,
		method:      http.MethodPost,
		path:        aidata.QueryExecutePath,
		buildBody:   buildQueryBody,
		description: "Execute an admitted read-only 1C query through AIDataRead.",
		schema: objectSchema(
			map[string]any{
				"query_text": queryTextProperty(
					"Admitted read-only 1C query text to execute.",
				),
				"parameters":     parametersProperty(),
				"output_format":  outputFormatProperty(),
				"limits":         limitsProperty(),
				"correlation_id": correlationProperty(),
				"requested_user": requestedUserProperty(),
			},
			"query_text",
		),
	},
	{
		name:        ToolDCSExecute,
		method:      http.MethodPost,
		path:        aidata.DCSExecutePath,
		buildBody:   buildDCSBody,
		description: "Execute a supported Data Composition Schema into a value collection.",
		schema: objectSchema(
			map[string]any{
				"schema_xml":     schemaXMLProperty(),
				"parameters":     parametersProperty(),
				"output_format":  outputFormatProperty(),
				"limits":         limitsProperty(),
				"correlation_id": correlationProperty(),
				"requested_user": requestedUserProperty(),
			},
			"schema_xml",
		),
	},
	{
		name:             ToolRender,
		method:           http.MethodPost,
		path:             aidata.DCSRenderPath,
		buildBody:        buildDCSRenderBody,
		persistArtifacts: true,
		description:      "Render a supported Data Composition Schema and optionally persist XLSX.",
		schema: objectSchema(
			map[string]any{
				"report_id":  schemaReportIDProperty(),
				"schema_xml": schemaXMLProperty(),
				"parameters": parametersProperty(),
				"output": map[string]any{
					"type": "object",
					"default": map[string]any{
						"format":    "json",
						"artifacts": []any{},
					},
				},
				"limits":         limitsProperty(),
				"correlation_id": correlationProperty(),
				"requested_user": requestedUserProperty(),
			},
			"report_id",
			"schema_xml",
		),
	},
	{
		name:        ToolPing,
		method:      http.MethodGet,
		path:        aidata.PingPath,
		description: "Check AIDataRead service availability through GET /ping/.",
		schema:      objectSchema(map[string]any{}),
	},
	{
		name:        ToolInfo,
		method:      http.MethodGet,
		path:        aidata.InfoPath,
		description: "Read AIDataRead version, endpoints, auth, limits, and capabilities.",
		schema:      objectSchema(map[string]any{}),
	},
	{
		name:   ToolReportList,
		method: http.MethodGet,
		path:   aidata.ReportListPath,
		description: "List built-in reports admitted by the trusted AIDataRead " +
			"configuration/version policy (native DCS and accounting profiles).",
		schema: objectSchema(map[string]any{}),
	},
	{
		name:      ToolReportDescribe,
		method:    http.MethodPost,
		path:      aidata.ReportDescribePath,
		buildBody: buildReportDescribeBody,
		description: "Describe one admitted built-in report: variants, " +
			"parameters, and typed reference filters from the native DCS.",
		schema: objectSchema(
			map[string]any{
				"report":         reportNameProperty(),
				"correlation_id": correlationProperty(),
				"requested_user": requestedUserProperty(),
			},
			"report",
		),
	},
	{
		name:             ToolReportRun,
		method:           http.MethodPost,
		path:             aidata.ReportExecutePath,
		buildBody:        buildReportRunBody,
		persistArtifacts: true,
		description: "Run one admitted built-in report with a required variant, " +
			"typed parameters and typed reference filters; optionally persist XLSX.",
		schema: objectSchema(
			map[string]any{
				"report":     reportNameProperty(),
				"variant":    reportVariantProperty(),
				"parameters": reportParametersProperty(),
				"filters":    reportFiltersProperty(),
				"output": map[string]any{
					"type": "object",
					"default": map[string]any{
						"format":    "json",
						"artifacts": []any{},
					},
				},
				"limits":         limitsProperty(),
				"correlation_id": correlationProperty(),
				"requested_user": requestedUserProperty(),
			},
			"report",
			"variant",
		),
	},
	{
		name:        ToolVersionList,
		method:      http.MethodPost,
		path:        aidata.VersionListPath,
		buildBody:   buildHistoryBody,
		description: "List accessible BSP object versions, newest first. Check get_service_info capabilities.objectHistory first. Pass nextBefore as before to continue.",
		schema:      historySchema(false),
	},
	{
		name:        ToolVersionCompare,
		method:      http.MethodPost,
		path:        aidata.VersionComparePath,
		buildBody:   buildHistoryBody,
		description: "Compare selected top-level attributes of two saved BSP snapshots. Use version numbers from list_object_versions. Missing snapshots or inaccessible data fail the whole comparison.",
		schema:      historySchema(true),
	},
}

func historySchema(compare bool) map[string]any {
	props := map[string]any{
		"object":         map[string]any{"type": "string", "minLength": 1, "maxLength": 160, "description": "Full metadata name such as Документ.Заказ or Справочник.Товары."},
		"ref":            map[string]any{"type": "string", "minLength": 36, "maxLength": 36, "format": "uuid", "description": "Object UUID."},
		"correlation_id": correlationProperty(),
		"requested_user": requestedUserProperty(),
	}
	number := map[string]any{"type": "integer", "minimum": 1, "maximum": int64(9999999999)}
	if !compare {
		props["limit"] = map[string]any{"type": "integer", "minimum": 1, "maximum": int64(100), "default": 20}
		props["before"] = number
		return objectSchema(props, "object", "ref")
	}
	props["version_from"] = number
	props["version_to"] = number
	props["fields"] = map[string]any{"type": "array", "minItems": 1, "maxItems": 16, "uniqueItems": true,
		"items": map[string]any{"type": "string", "minLength": 1, "maxLength": 128}}
	return objectSchema(props, "object", "ref", "version_from", "version_to", "fields")
}

var toolsByName = func() map[string]toolSpec {
	byName := make(map[string]toolSpec, len(toolSpecs))
	for _, spec := range toolSpecs {
		byName[spec.name] = spec
	}
	return byName
}()

func objectSchema(properties map[string]any, required ...string) map[string]any {
	schema := map[string]any{
		"type":                 "object",
		"properties":           properties,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		requiredNames := make([]any, 0, len(required))
		for _, name := range required {
			requiredNames = append(requiredNames, name)
		}
		schema["required"] = requiredNames
	}
	return schema
}

func queryTextProperty(description string) map[string]any {
	return map[string]any{
		"type":        "string",
		"maxLength":   MaxQueryTextChars,
		"description": description,
	}
}

func schemaXMLProperty() map[string]any {
	return stringProperty(
		"Data Composition Schema XML with schemaVersion 1; at most 1048576 UTF-8 bytes.",
	)
}

func schemaReportIDProperty() map[string]any {
	return stringProperty(
		"Report identifier used by the service for the artifact name.",
	)
}

func stringProperty(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func parametersProperty() map[string]any {
	return map[string]any{
		"type":     "array",
		"items":    map[string]any{"type": "object"},
		"default":  []any{},
		"maxItems": MaxParameters,
	}
}

func reportNameProperty() map[string]any {
	return map[string]any{
		"type":      "string",
		"maxLength": 128,
		"description": "Report name exactly as returned by list_builtin_reports; " +
			"the trusted service policy decides admission.",
	}
}

func reportVariantProperty() map[string]any {
	return map[string]any{
		"type":      "string",
		"maxLength": 128,
		"description": "Settings variant exactly as returned by " +
			"describe_builtin_report.",
	}
}

func reportParametersProperty() map[string]any {
	return map[string]any{
		"type":     "array",
		"items":    map[string]any{"type": "object"},
		"default":  []any{},
		"maxItems": 4,
	}
}

func reportFiltersProperty() map[string]any {
	return map[string]any{
		"type":     "array",
		"items":    map[string]any{"type": "object"},
		"default":  []any{},
		"maxItems": 8,
	}
}

func limitsProperty() map[string]any {
	return map[string]any{"type": "object", "default": map[string]any{}}
}

func outputFormatProperty() map[string]any {
	return map[string]any{
		"type":    "string",
		"enum":    []any{"json", "csv"},
		"default": "json",
	}
}

func correlationProperty() map[string]any {
	return stringProperty("Optional correlation id echoed by the service.")
}

func requestedUserProperty() map[string]any {
	return stringProperty("Optional diagnostic user hint; never impersonation.")
}
