package placeholder

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Spec 是一个占位符解析出的字段描述。
type Spec struct {
	Name         string
	Type         Type
	TypeExplicit bool // 是否在文档里显式写了类型
}

// Issue 是解析占位符时发现的非致命问题。
type Issue struct {
	Code    string
	Message string
	Suggest Type
}

// Match 是文本中的一处占位符。
type Match struct {
	Start  int // 字节偏移（含）
	End    int // 字节偏移（不含）
	Raw    string
	Spec   Spec
	Issues []Issue
}

var (
	rePlaceholder = regexp.MustCompile(`\{\{([^{}\n]+?)\}\}`)
	reEmpty       = regexp.MustCompile(`\{\{\s*\}\}`)
)

// Find 在纯文本中查找全部占位符，按出现顺序返回。
// 空占位符（{{}}、{{ }}）也会返回，但 Spec.Name 为空，并带 EMPTY_PLACEHOLDER 问题。
func Find(text string) []Match {
	matches := make([]Match, 0, 8)
	occupied := make([]bool, len(text))

	for _, loc := range rePlaceholder.FindAllStringSubmatchIndex(text, -1) {
		start, end := loc[0], loc[1]
		spec, issues := ParseContent(text[loc[2]:loc[3]])
		matches = append(matches, Match{
			Start: start, End: end,
			Raw:  text[start:end],
			Spec: spec, Issues: issues,
		})
		for i := start; i < end; i++ {
			occupied[i] = true
		}
	}

	// {{}} 不会被上面的正则匹配，单独兜底。
	for _, loc := range reEmpty.FindAllStringIndex(text, -1) {
		if occupied[loc[0]] {
			continue
		}
		matches = append(matches, Match{
			Start: loc[0], End: loc[1],
			Raw: text[loc[0]:loc[1]],
			Issues: []Issue{{
				Code:    "EMPTY_PLACEHOLDER",
				Message: "占位符内容为空，已忽略",
			}},
		})
	}

	sort.Slice(matches, func(i, j int) bool { return matches[i].Start < matches[j].Start })
	return matches
}

// ParseContent 解析 {{ }} 内部的文本。
//
// 规则：
//  1. 取最后一个冒号切分；
//  2. 右侧命中类型词表 -> 类型；右侧为空 -> 忽略冒号；
//  3. 右侧与已知类型编辑距离为 1 -> 按该类型处理并告警（拼写纠正）；
//  4. 其余情况整段都是字段名（允许字段名里带冒号）。
func ParseContent(content string) (Spec, []Issue) {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return Spec{}, []Issue{{Code: "EMPTY_PLACEHOLDER", Message: "占位符内容为空，已忽略"}}
	}

	i := strings.LastIndexAny(trimmed, ":：")
	if i < 0 {
		return Spec{Name: trimmed, Type: TypeString}, nil
	}

	_, size := utf8.DecodeRuneInString(trimmed[i:])
	name := strings.TrimSpace(trimmed[:i])
	suffix := strings.TrimSpace(trimmed[i+size:])

	// {{字段：}} —— 冒号后为空，视为未写类型。
	if suffix == "" {
		if name == "" {
			return Spec{}, []Issue{{Code: "EMPTY_NAME", Message: "字段名为空，已忽略"}}
		}
		return Spec{Name: name, Type: TypeString}, nil
	}

	if t, ok := LookupType(suffix); ok {
		if name == "" {
			return Spec{}, []Issue{{Code: "EMPTY_NAME", Message: "字段名为空，已忽略"}}
		}
		return Spec{Name: name, Type: t, TypeExplicit: true}, nil
	}

	if t, dist, ok := SuggestType(suffix); ok {
		if dist == 1 && name != "" {
			return Spec{Name: name, Type: t, TypeExplicit: true}, []Issue{{
				Code:    "TYPE_TYPO",
				Message: fmt.Sprintf("类型「%s」疑似拼写错误，已按「%s」处理", suffix, DisplayName(t)),
				Suggest: t,
			}}
		}
		return Spec{Name: trimmed, Type: TypeString}, []Issue{{
			Code:    "TYPE_UNKNOWN",
			Message: fmt.Sprintf("类型「%s」未识别，已把整段作为字段名；是否想用「%s」？", suffix, DisplayName(t)),
			Suggest: t,
		}}
	}

	// 不认识的“类型”，说明这个冒号属于字段名。
	return Spec{Name: trimmed, Type: TypeString}, nil
}
