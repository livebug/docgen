package format

import (
	"fmt"
	"strings"
	"time"

	"docgen/internal/placeholder"
)

type Options struct {
	DateLayout string
	Separator  string
	BoolTrue   string
	BoolFalse  string
}

func Date(value, layout string) string {
	if layout == "" {
		layout = "YYYY年M月D日"
	}
	trimmed := strings.TrimSpace(value)
	if len(trimmed) < 10 {
		return value
	}
	t, err := time.Parse("2006-01-02", trimmed[:10])
	if err != nil {
		return value
	}
	replacements := strings.NewReplacer(
		"YYYY", fmt.Sprintf("%04d", t.Year()),
		"MM", fmt.Sprintf("%02d", int(t.Month())),
		"M", fmt.Sprintf("%d", int(t.Month())),
		"DD", fmt.Sprintf("%02d", t.Day()),
		"D", fmt.Sprintf("%d", t.Day()),
	)
	return replacements.Replace(layout)
}

func Value(t placeholder.Type, value any, options Options) string {
	if value == nil {
		return ""
	}
	switch t {
	case placeholder.TypeDate:
		return Date(fmt.Sprint(value), options.DateLayout)
	case placeholder.TypeBool:
		if b, ok := value.(bool); ok {
			if b {
				if options.BoolTrue != "" {
					return options.BoolTrue
				}
				return "是"
			}
			if options.BoolFalse != "" {
				return options.BoolFalse
			}
			return "否"
		}
		return fmt.Sprint(value)
	case placeholder.TypeMultiSelect, placeholder.TypeList:
		sep := options.Separator
		if sep == "" {
			sep = "、"
		}
		switch v := value.(type) {
		case []string:
			return strings.Join(v, sep)
		case []any:
			parts := make([]string, 0, len(v))
			for _, item := range v {
				parts = append(parts, fmt.Sprint(item))
			}
			return strings.Join(parts, sep)
		default:
			return fmt.Sprint(value)
		}
	default:
		return fmt.Sprint(value)
	}
}
