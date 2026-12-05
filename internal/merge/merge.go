package merge

import (
	"fmt"

	"docgen/internal/docx"
	"docgen/internal/placeholder"
)

type Input struct {
	ID   string
	Name string
	Scan *docx.Result
}

type Occurrence struct {
	docx.Occurrence
	TemplateID   string `json:"templateId"`
	TemplateName string `json:"templateName"`
}

type Field struct {
	Key         string           `json:"key"`
	Label       string           `json:"label"`
	Type        placeholder.Type `json:"type"`
	TypeName    string           `json:"typeName"`
	Control     string           `json:"control"`
	Required    bool             `json:"required"`
	TemplateIDs []string         `json:"templateIds"`
	Occurrences []Occurrence     `json:"occurrences"`
}

type Warning struct {
	docx.Warning
	TemplateName string `json:"templateName,omitempty"`
}

type ConflictType struct {
	TemplateID   string           `json:"templateId"`
	TemplateName string           `json:"templateName"`
	Type         placeholder.Type `json:"type"`
	TypeName     string           `json:"typeName"`
}

type Conflict struct {
	Key   string         `json:"key"`
	Label string         `json:"label"`
	Types []ConflictType `json:"types"`
}

type Result struct {
	Fields    []*Field   `json:"fields"`
	Warnings  []Warning  `json:"warnings"`
	Conflicts []Conflict `json:"conflicts"`
}

// mergeType 合并两份模板的字段类型；不兼容时 ok=false。
func mergeType(a, b placeholder.Type) (placeholder.Type, bool) {
	if a == b {
		return a, true
	}
	if a == placeholder.TypeString {
		return b, true
	}
	if b == placeholder.TypeString {
		return a, true
	}
	if a == placeholder.TypeHeading || b == placeholder.TypeHeading {
		other := a
		if a == placeholder.TypeHeading {
			other = b
		}
		if other == placeholder.TypeParagraph || other == placeholder.TypeRichText {
			return other, true
		}
		if other == placeholder.TypeHeading {
			return placeholder.TypeHeading, true
		}
		return "", false
	}
	if (a == placeholder.TypeParagraph && b == placeholder.TypeRichText) ||
		(a == placeholder.TypeRichText && b == placeholder.TypeParagraph) {
		return placeholder.TypeRichText, true
	}
	return "", false
}

func cloneOccurrences(in []docx.Occurrence, id, name string) []Occurrence {
	out := make([]Occurrence, 0, len(in))
	for _, occ := range in {
		out = append(out, Occurrence{Occurrence: occ, TemplateID: id, TemplateName: name})
	}
	return out
}

// Merge 合并多份模板的字段：同名字段去重、类型提升、冲突检测。
func Merge(inputs []Input) *Result {
	result := &Result{Fields: []*Field{}, Warnings: []Warning{}, Conflicts: []Conflict{}}
	index := make(map[string]*Field)
	conflictKeys := make(map[string]bool)

	for _, input := range inputs {
		for _, field := range input.Scan.Fields {
			occurrences := cloneOccurrences(field.Occurrences, input.ID, input.Name)
			existing := index[field.Key]
			if existing == nil {
				existing = &Field{
					Key: field.Key, Label: field.Label, Type: field.Type, TypeName: field.TypeName,
					Control: field.Control, Required: field.Required,
					TemplateIDs: []string{input.ID}, Occurrences: occurrences,
				}
				index[field.Key] = existing
				result.Fields = append(result.Fields, existing)
				continue
			}

			if !contains(existing.TemplateIDs, input.ID) {
				existing.TemplateIDs = append(existing.TemplateIDs, input.ID)
			}
			existing.Required = existing.Required || field.Required

			next, ok := mergeType(existing.Type, field.Type)
			if !ok {
				conflictKeys[field.Key] = true
			} else if next != existing.Type {
				info, _ := placeholder.Info(next)
				result.Warnings = append(result.Warnings, Warning{
					Warning: docx.Warning{
						Code: "TYPE_MERGED",
						Message: fmt.Sprintf("字段「%s」在多份模板中类型不同（%s / %s），已按 %s 处理",
							existing.Label, existing.TypeName, field.TypeName, info.Name),
						Part:      firstPart(field.Occurrences),
						Paragraph: firstParagraph(field.Occurrences),
					},
					TemplateName: input.Name,
				})
				existing.Type = next
				existing.TypeName = info.Name
				existing.Control = info.Control
			}
			existing.Occurrences = append(existing.Occurrences, occurrences...)
		}

		for _, warning := range input.Scan.Warnings {
			result.Warnings = append(result.Warnings, Warning{Warning: warning, TemplateName: input.Name})
		}
	}

	for key := range conflictKeys {
		field := index[key]
		if field == nil {
			continue
		}
		conflict := Conflict{Key: key, Label: field.Label}
		for _, input := range inputs {
			for _, candidate := range input.Scan.Fields {
				if candidate.Key != key {
					continue
				}
				conflict.Types = append(conflict.Types, ConflictType{
					TemplateID: input.ID, TemplateName: input.Name,
					Type: candidate.Type, TypeName: candidate.TypeName,
				})
			}
		}
		result.Conflicts = append(result.Conflicts, conflict)
	}
	return result
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func firstPart(occurrences []docx.Occurrence) string {
	if len(occurrences) == 0 {
		return ""
	}
	return occurrences[0].Part
}

func firstParagraph(occurrences []docx.Occurrence) int {
	if len(occurrences) == 0 {
		return 0
	}
	return occurrences[0].Paragraph
}
