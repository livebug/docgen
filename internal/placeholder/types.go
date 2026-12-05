package placeholder

import (
	"strings"
	"unicode/utf8"
)

// Type 是字段类型的规范标识（稳定，供 API/JSON 使用）。
type Type string

const (
	TypeString      Type = "string"
	TypeParagraph   Type = "paragraph"
	TypeRichText    Type = "richtext"
	TypeNumber      Type = "number"
	TypeDate        Type = "date"
	TypeSelect      Type = "select"
	TypeMultiSelect Type = "multiselect"
	TypeBool        Type = "bool"
	TypeList        Type = "list"
	TypeTable       Type = "table"
	TypeImage       Type = "image"
	TypeHeading     Type = "heading"
)

// TypeInfo 描述一种字段类型及其在表单中的表现。
type TypeInfo struct {
	ID          Type     `json:"id"`
	Name        string   `json:"name"`
	Aliases     []string `json:"aliases"`
	Control     string   `json:"control"`
	Large       bool     `json:"large"` // true = Tab 表单中独占一页
	Description string   `json:"description"`
	Example     any      `json:"example"`
}

var typeInfos = []TypeInfo{
	{
		ID: TypeString, Name: "字符串", Aliases: []string{"文本", "单行文本", "string", "text", "str"},
		Control: "input", Description: "单行文本，原位替换。", Example: "示例文本",
	},
	{
		ID: TypeParagraph, Name: "段落", Aliases: []string{"多行文本", "长文本", "textarea", "paragraph"},
		Control: "textarea", Large: true, Description: "多行纯文本，按换行拆分为段落。", Example: "第一段\n第二段",
	},
	{
		ID: TypeRichText, Name: "富文本", Aliases: []string{"复杂段落", "richtext", "rich", "html"},
		Control: "richtext", Large: true, Description: "带格式段落，支持加粗/斜体/下划线/颜色/超链接/列表。", Example: "<p>带 <b>格式</b> 的段落</p>",
	},
	{
		ID: TypeNumber, Name: "数字", Aliases: []string{"number", "num"},
		Control: "number", Description: "数值，可按千分位/小数位格式化。", Example: 123,
	},
	{
		ID: TypeDate, Name: "日期", Aliases: []string{"date", "年月日"},
		Control: "date", Description: "日期，默认输出 YYYY年M月D日，可按字段配置格式。", Example: "2026-12-04",
	},
	{
		ID: TypeSelect, Name: "单选", Aliases: []string{"select", "枚举", "enum", "choice"},
		Control: "select", Description: "从预设选项中选择一个。", Example: "选项A",
	},
	{
		ID: TypeMultiSelect, Name: "多选", Aliases: []string{"multiselect", "multi"},
		Control: "multiselect", Description: "从预设选项中选择多个，按分隔符写入。", Example: []string{"选项A", "选项B"},
	},
	{
		ID: TypeBool, Name: "布尔", Aliases: []string{"checkbox", "bool", "是否"},
		Control: "checkbox", Description: "是/否，默认写入“是/否”。", Example: true,
	},
	{
		ID: TypeList, Name: "列表", Aliases: []string{"list", "条目"},
		Control: "list", Large: true, Description: "多条条目，继承模板列表样式逐条生成。", Example: []string{"条目一", "条目二"},
	},
	{
		ID: TypeTable, Name: "表格", Aliases: []string{"table"},
		Control: "table", Large: true, Description: "表格数据，填充模板表格或按配置生成。", Example: map[string]any{"columns": []string{"名称", "数量"}, "rows": [][]string{{"示例", "1"}}},
	},
	{
		ID: TypeImage, Name: "图片", Aliases: []string{"image", "img", "照片"},
		Control: "image", Large: true, Description: "图片附件，内联插入并等比缩放。", Example: map[string]string{"fileId": "img_xxx"},
	},
	{
		ID: TypeHeading, Name: "标题", Aliases: []string{"heading", "title"},
		Control: "heading", Description: "写入标题段落，保留原有标题样式。", Example: "一级标题",
	},
}

var aliasIndex map[string]Type
var infoByType map[Type]TypeInfo

func init() {
	aliasIndex = make(map[string]Type, len(typeInfos)*4)
	infoByType = make(map[Type]TypeInfo, len(typeInfos))
	for _, ti := range typeInfos {
		infoByType[ti.ID] = ti
		aliasIndex[normalizeTypeToken(ti.Name)] = ti.ID
		aliasIndex[normalizeTypeToken(string(ti.ID))] = ti.ID
		for _, a := range ti.Aliases {
			aliasIndex[normalizeTypeToken(a)] = ti.ID
		}
	}
}

// normalizeTypeToken 用于类型词表的宽松匹配：去空白、忽略大小写。
func normalizeTypeToken(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	return strings.Join(strings.Fields(s), "")
}

// LookupType 精确匹配类型名或别名（忽略大小写与空白）。
func LookupType(token string) (Type, bool) {
	t, ok := aliasIndex[normalizeTypeToken(token)]
	return t, ok
}

// SuggestType 返回与 token 最接近的已知类型及编辑距离（仅当距离 <= 2）。
func SuggestType(token string) (Type, int, bool) {
	token = normalizeTypeToken(token)
	if utf8.RuneCountInString(token) < 2 {
		return "", 0, false
	}
	bestDist := 3
	var bestType Type
	found := false
	for alias, t := range aliasIndex {
		d := levenshtein(token, alias)
		if d < bestDist {
			bestDist = d
			bestType = t
			found = true
		}
	}
	if !found || bestDist > 2 {
		return "", 0, false
	}
	return bestType, bestDist, true
}

// DisplayName 返回类型的中文名。
func DisplayName(t Type) string {
	if ti, ok := infoByType[t]; ok {
		return ti.Name
	}
	return string(t)
}

// Info 返回类型详情。
func Info(t Type) (TypeInfo, bool) {
	ti, ok := infoByType[t]
	return ti, ok
}

// All 返回全部类型（按固定顺序）。
func All() []TypeInfo {
	out := make([]TypeInfo, len(typeInfos))
	copy(out, typeInfos)
	return out
}

// NormalizeKey 生成字段去重键：折叠空白、忽略大小写。
func NormalizeKey(name string) string {
	name = strings.TrimSpace(name)
	name = strings.Join(strings.Fields(name), " ")
	return strings.ToLower(name)
}

func levenshtein(a, b string) int {
	ar := []rune(a)
	br := []rune(b)
	if len(ar) == 0 {
		return len(br)
	}
	if len(br) == 0 {
		return len(ar)
	}
	prev := make([]int, len(br)+1)
	cur := make([]int, len(br)+1)
	for j := 0; j <= len(br); j++ {
		prev[j] = j
	}
	for i := 1; i <= len(ar); i++ {
		cur[0] = i
		for j := 1; j <= len(br); j++ {
			cost := 1
			if ar[i-1] == br[j-1] {
				cost = 0
			}
			m := prev[j] + 1
			if cur[j-1]+1 < m {
				m = cur[j-1] + 1
			}
			if prev[j-1]+cost < m {
				m = prev[j-1] + cost
			}
			cur[j] = m
		}
		prev, cur = cur, prev
	}
	return prev[len(br)]
}
