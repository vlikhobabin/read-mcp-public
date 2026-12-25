package mcpserver

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"read-mcp-for-1c/internal/aidata"
)

const MaxSchemaXMLBytes = 1048576

// validateArguments mirrors the Python local validation: unknown and missing
// fields are rejected first, then each explicitly provided field is checked
// against its published schema in the order the caller sent it.
func validateArguments(
	schema map[string]any,
	raw json.RawMessage,
) (map[string]any, *aidata.LocalError) {
	fields, localError := decodeArguments(raw)
	if localError != nil {
		return nil, localError
	}
	properties := schema["properties"].(map[string]any)

	arguments := make(map[string]any, len(fields))
	order := make([]string, 0, len(fields))
	for _, field := range fields {
		if _, seen := arguments[field.name]; !seen {
			order = append(order, field.name)
		}
		arguments[field.name] = field.value
	}

	unknown := make([]string, 0)
	for name := range arguments {
		if _, ok := properties[name]; !ok {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return nil, invalidArgument(
			"Unknown tool argument(s).",
			map[string]any{"unknown_fields": unknown},
		)
	}

	if required, ok := schema["required"].([]any); ok {
		for _, name := range required {
			requiredName := name.(string)
			if _, present := arguments[requiredName]; !present {
				return nil, invalidArgument(
					fmt.Sprintf("Missing required argument: %s.", requiredName),
					map[string]any{"field": requiredName},
				)
			}
		}
	}

	for _, name := range order {
		property := properties[name].(map[string]any)
		if localError := validateArgument(name, property, arguments[name]); localError != nil {
			return nil, localError
		}
	}
	return arguments, nil
}

type argumentField struct {
	name  string
	value any
}

func decodeArguments(raw json.RawMessage) ([]argumentField, *aidata.LocalError) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		// JSON null is treated as an empty argument object, matching the
		// Python handler's `arguments or {}`.
		return nil, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.UseNumber()
	token, err := decoder.Token()
	if err != nil {
		return nil, malformedArguments()
	}
	delim, ok := token.(json.Delim)
	if !ok || delim != '{' {
		return nil, malformedArguments()
	}
	fields := make([]argumentField, 0)
	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return nil, malformedArguments()
		}
		key, ok := keyToken.(string)
		if !ok {
			return nil, malformedArguments()
		}
		var value any
		if err := decoder.Decode(&value); err != nil {
			return nil, malformedArguments()
		}
		fields = append(fields, argumentField{name: key, value: value})
	}
	if _, err := decoder.Token(); err != nil {
		return nil, malformedArguments()
	}
	return fields, nil
}

func malformedArguments() *aidata.LocalError {
	return invalidArgument("Tool arguments must be a JSON object.", nil)
}

var uuidPattern = regexp.MustCompile(`^[a-fA-F0-9]{8}-([a-fA-F0-9]{4}-){3}[a-fA-F0-9]{12}$`)

func validateArgument(
	name string,
	property map[string]any,
	value any,
) *aidata.LocalError {
	switch property["type"] {
	case "integer":
		n, ok := value.(json.Number)
		v, err := n.Int64()
		if !ok || err != nil || v < int64(property["minimum"].(int)) || v > property["maximum"].(int64) {
			return invalidArgument("Expected an integer within the allowed range.", map[string]any{
				"field": name, "minimum": property["minimum"], "maximum": property["maximum"],
			})
		}
	case "string":
		text, ok := value.(string)
		if !ok {
			return invalidArgument(
				fmt.Sprintf("Argument %s must be a string.", name),
				map[string]any{"field": name, "expected": "string"},
			)
		}
		if property["format"] == "uuid" && !uuidPattern.MatchString(text) {
			return invalidArgument("Expected a UUID.", map[string]any{"field": name})
		}
		if min, ok := property["minLength"].(int); ok && utf8.RuneCountInString(text) < min {
			return invalidArgument("Invalid or incomplete string.", map[string]any{"field": name})
		}
		if allowed, ok := property["enum"].([]any); ok {
			if !containsString(allowed, text) {
				return invalidArgument(
					fmt.Sprintf("Argument %s has an unsupported value.", name),
					map[string]any{"field": name, "allowed": allowed},
				)
			}
		}
		// Only query_text/schema_xml/report/variant must be non-empty.
		// report_id is required by the render route but an empty string is
		// valid.
		if (name == "query_text" || name == "schema_xml" ||
			name == "report" || name == "variant") && text == "" {
			return invalidArgument(
				fmt.Sprintf("Argument %s must not be empty.", name),
				map[string]any{"field": name},
			)
		}
		if maxLength, ok := property["maxLength"].(int); ok &&
			utf8.RuneCountInString(text) > maxLength {
			return invalidArgument(
				fmt.Sprintf("Argument %s exceeds the maximum length.", name),
				map[string]any{"field": name, "maxLength": maxLength},
			)
		}
		if name == "schema_xml" {
			if !utf8.ValidString(text) {
				return invalidArgument(
					fmt.Sprintf("Argument %s is not valid UTF-8 text.", name),
					map[string]any{"field": name},
				)
			}
			if len(text) > MaxSchemaXMLBytes {
				return invalidArgument(
					fmt.Sprintf("Argument %s exceeds the maximum UTF-8 size.", name),
					map[string]any{
						"field":    name,
						"maxBytes": MaxSchemaXMLBytes,
					},
				)
			}
		}
	case "array":
		items, ok := value.([]any)
		if !ok {
			return invalidArgument(
				fmt.Sprintf("Argument %s must be an array.", name),
				map[string]any{"field": name, "expected": "array"},
			)
		}
		if maxItems, ok := property["maxItems"].(int); ok && len(items) > maxItems {
			return invalidArgument(
				fmt.Sprintf("Argument %s exceeds the maximum item count.", name),
				map[string]any{"field": name, "maxItems": maxItems},
			)
		}
		if itemSchema, ok := property["items"].(map[string]any); ok && itemSchema["type"] == "string" {
			if len(items) < property["minItems"].(int) {
				return invalidArgument("Select at least one field.", map[string]any{"field": name})
			}
			seen := map[string]bool{}
			for _, item := range items {
				if err := validateArgument(name, itemSchema, item); err != nil {
					return err
				}
				key := strings.ToUpper(item.(string))
				if property["uniqueItems"] == true && seen[key] {
					return invalidArgument("Select each field only once.", map[string]any{"field": name})
				}
				seen[key] = true
			}
		}
		if itemsSchema, ok := property["items"].(map[string]any); ok &&
			itemsSchema["type"] == "object" {
			for _, item := range items {
				if _, ok := item.(map[string]any); !ok {
					return invalidArgument(
						fmt.Sprintf("Argument %s must contain objects only.", name),
						map[string]any{
							"field":    name,
							"expected": "array of objects",
						},
					)
				}
			}
		}
	case "object":
		if _, ok := value.(map[string]any); !ok {
			return invalidArgument(
				fmt.Sprintf("Argument %s must be an object.", name),
				map[string]any{"field": name, "expected": "object"},
			)
		}
	}
	return nil
}

func containsString(allowed []any, value string) bool {
	for _, item := range allowed {
		if candidate, ok := item.(string); ok && candidate == value {
			return true
		}
	}
	return false
}

func invalidArgument(message string, details map[string]any) *aidata.LocalError {
	if details == nil {
		details = map[string]any{}
	}
	return &aidata.LocalError{
		ErrorKind: "invalid_argument",
		Message:   message,
		Details:   details,
	}
}
