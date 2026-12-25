package mcpserver

import (
	"bytes"
	"encoding/json"
)

type querySpec struct {
	Language string `json:"language"`
	Text     string `json:"text"`
}

type schemaSpec struct {
	Format string `json:"format"`
	XML    string `json:"xml"`
}

type historyRequest struct {
	Object      string      `json:"object"`
	Ref         string      `json:"ref"`
	Limit       json.Number `json:"limit,omitempty"`
	Before      json.Number `json:"before,omitempty"`
	VersionFrom json.Number `json:"versionFrom,omitempty"`
	VersionTo   json.Number `json:"versionTo,omitempty"`
	Fields      []any       `json:"fields,omitempty"`
}

type requestBody struct {
	*historyRequest
	SchemaVersion *int        `json:"schemaVersion,omitempty"`
	Query         *querySpec  `json:"query,omitempty"`
	Schema        *schemaSpec `json:"schema,omitempty"`
	Report        *string     `json:"report,omitempty"`
	Variant       *string     `json:"variant,omitempty"`
	Filters       *any        `json:"filters,omitempty"`
	ReportID      *string     `json:"reportId,omitempty"`
	Parameters    *any        `json:"parameters,omitempty"`
	Output        *any        `json:"output,omitempty"`
	Limits        *any        `json:"limits,omitempty"`
	CorrelationID *string     `json:"correlationId,omitempty"`
	RequestedUser *string     `json:"requestedUser,omitempty"`
}

// newRequestBody copies fields from arguments that have passed the tool's schema.
func newRequestBody(arguments map[string]any) requestBody {
	var body requestBody
	if value, ok := arguments["parameters"]; ok {
		body.Parameters = &value
	}
	if value, ok := arguments["limits"]; ok {
		body.Limits = &value
	}
	if value, ok := arguments["correlation_id"]; ok {
		text := value.(string)
		body.CorrelationID = &text
	}
	if value, ok := arguments["requested_user"]; ok {
		text := value.(string)
		body.RequestedUser = &text
	}
	if value, ok := arguments["output"]; ok {
		body.Output = &value
	} else if format, ok := arguments["output_format"]; ok {
		var output any = map[string]any{"format": format}
		body.Output = &output
	}
	return body
}

func buildHistoryBody(arguments map[string]any) requestBody {
	body := newRequestBody(arguments)
	h := &historyRequest{Object: arguments["object"].(string), Ref: arguments["ref"].(string)}
	h.Limit, _ = arguments["limit"].(json.Number)
	h.Before, _ = arguments["before"].(json.Number)
	h.VersionFrom, _ = arguments["version_from"].(json.Number)
	h.VersionTo, _ = arguments["version_to"].(json.Number)
	h.Fields, _ = arguments["fields"].([]any)
	body.historyRequest = h
	return body
}

func buildQueryBody(arguments map[string]any) requestBody {
	body := newRequestBody(arguments)
	body.Query = &querySpec{
		Language: "1c",
		Text:     arguments["query_text"].(string),
	}
	return body
}

func buildDCSBody(arguments map[string]any) requestBody {
	body := newRequestBody(arguments)
	schemaVersion := 1
	body.SchemaVersion = &schemaVersion
	body.Schema = &schemaSpec{
		Format: "DataCompositionSchemaXml",
		XML:    arguments["schema_xml"].(string),
	}
	return body
}

func buildDCSRenderBody(arguments map[string]any) requestBody {
	body := buildDCSBody(arguments)
	reportID := arguments["report_id"].(string)
	body.ReportID = &reportID
	return body
}

func buildReportDescribeBody(arguments map[string]any) requestBody {
	body := newRequestBody(arguments)
	schemaVersion := 1
	report := arguments["report"].(string)
	body.SchemaVersion = &schemaVersion
	body.Report = &report
	return body
}

func buildReportRunBody(arguments map[string]any) requestBody {
	body := buildReportDescribeBody(arguments)
	variant := arguments["variant"].(string)
	body.Variant = &variant
	if value, ok := arguments["filters"]; ok {
		body.Filters = &value
	}
	return body
}

// encodeJSON preserves present empty containers and exact json.Number values
// while disabling HTML escaping, so a semantically identical request cannot
// grow past the service maxRequestBytes.
func encodeJSON(value any) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buffer.Bytes(), []byte("\n")), nil
}
