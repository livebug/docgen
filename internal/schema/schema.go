package schema

import (
	"docgen/internal/docx"
	"docgen/internal/placeholder"
)

// Build 生成 values 的 JSON Schema（draft 2020-12），供 AI/脚本构造提交值。
func Build(fields []*docx.Field) map[string]any {
	properties := make(map[string]any, len(fields))
	required := make([]string, 0, len(fields))

	for _, field := range fields {
		prop := map[string]any{
			"title":            field.Label,
			"x-docgen-type":    string(field.Type),
			"x-docgen-control": field.Control,
		}
		switch field.Type {
		case placeholder.TypeNumber:
			prop["type"] = "number"
		case placeholder.TypeBool:
			prop["type"] = "boolean"
		case placeholder.TypeDate:
			prop["type"] = "string"
			prop["format"] = "date"
		case placeholder.TypeRichText:
			prop["type"] = "string"
			prop["contentMediaType"] = "text/html"
		case placeholder.TypeMultiSelect, placeholder.TypeList:
			prop["type"] = "array"
			prop["items"] = map[string]any{"type": "string"}
		case placeholder.TypeTable:
			prop["type"] = "object"
			prop["properties"] = map[string]any{
				"columns": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"rows": map[string]any{
					"type":  "array",
					"items": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				},
			}
			prop["required"] = []string{"rows"}
		case placeholder.TypeImage:
			prop["type"] = "object"
			prop["properties"] = map[string]any{
				"data":   map[string]any{"type": "string", "description": "base64 或 data URL"},
				"mime":   map[string]any{"type": "string"},
				"width":  map[string]any{"type": "integer"},
				"height": map[string]any{"type": "integer"},
			}
			prop["required"] = []string{"data"}
		default:
			prop["type"] = "string"
		}
		if info, ok := placeholder.Info(field.Type); ok {
			prop["description"] = info.Description
			prop["examples"] = []any{info.Example}
		}
		properties[field.Key] = prop
		if field.Required {
			required = append(required, field.Key)
		}
	}

	root := map[string]any{
		"$schema":    "https://json-schema.org/draft/2020-12/schema",
		"type":       "object",
		"properties": properties,
	}
	if len(required) > 0 {
		root["required"] = required
	}
	return root
}
