package docx

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"docgen/internal/ooxml"
	"docgen/internal/placeholder"
)

// Result 是一份模板的解析结果。
type Result struct {
	File         string    `json:"file"`
	Fields       []*Field  `json:"fields"`
	Warnings     []Warning `json:"warnings"`
	Parts        []string  `json:"parts"`
	Placeholders int       `json:"placeholders"`
}

// Field 是一个去重后的字段。
type Field struct {
	Key         string           `json:"key"`
	Label       string           `json:"label"`
	Type        placeholder.Type `json:"type"`
	TypeName    string           `json:"typeName"`
	Control     string           `json:"control"`
	Required    bool             `json:"required"`
	Occurrences []Occurrence     `json:"occurrences"`

	typeExplicit bool
}

// Occurrence 是字段在文档中的一处位置。
type Occurrence struct {
	Part      string `json:"part"`
	Paragraph int    `json:"paragraph"`
	TablePath []int  `json:"tablePath,omitempty"`
	Heading   string `json:"heading,omitempty"`
	Start     int    `json:"start"`
	End       int    `json:"end"`
	Raw       string `json:"raw"`
	Context   string `json:"context,omitempty"`
}

// Warning 是解析期的非致命问题。
type Warning struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Part      string `json:"part,omitempty"`
	Paragraph int    `json:"paragraph"`
	Raw       string `json:"raw,omitempty"`
}

// AnalyzeFile 解析一份 .docx 文件。
func AnalyzeFile(path string) (*Result, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	res, err := AnalyzeBytes(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	res.File = filepath.Base(path)
	return res, nil
}

// AnalyzeBytes 解析 .docx 字节。
func AnalyzeBytes(data []byte) (*Result, error) {
	pkg, err := ooxml.Open(data)
	if err != nil {
		return nil, err
	}
	return AnalyzePackage(pkg)
}

// AnalyzePackage 解析已打开的 docx 包。
func AnalyzePackage(pkg *ooxml.Package) (*Result, error) {
	res := &Result{
		Fields:   []*Field{},
		Warnings: []Warning{},
		Parts:    pkg.TextParts(),
	}
	index := make(map[string]*Field)

	for _, part := range res.Parts {
		root, err := pkg.ParsePart(part)
		if err != nil {
			res.Warnings = append(res.Warnings, Warning{
				Code: "PART_PARSE_ERROR", Message: err.Error(), Part: part, Paragraph: -1,
			})
			continue
		}

		paras := collectParagraphs(root)
		currentHeading := ""
		for _, pi := range paras {
			text, _ := paragraphText(pi.Node)
			// 标题段落自身不算自己的章节，避免“章节”字段指向自己。
			headingForAnchor := currentHeading
			if pi.Heading > 0 {
				if h := strings.TrimSpace(text); h != "" {
					currentHeading = h
				}
			}

			for _, m := range placeholder.Find(text) {
				res.Placeholders++
				for _, issue := range m.Issues {
					res.Warnings = append(res.Warnings, Warning{
						Code: issue.Code, Message: issue.Message,
						Part: part, Paragraph: pi.Index, Raw: m.Raw,
					})
				}
				if m.Spec.Name == "" {
					continue
				}

				key := placeholder.NormalizeKey(m.Spec.Name)
				f := index[key]
				if f == nil {
					ti, _ := placeholder.Info(m.Spec.Type)
					f = &Field{
						Key: key, Label: m.Spec.Name, Type: m.Spec.Type,
						TypeName: ti.Name, Control: ti.Control, Required: true,
						Occurrences:  []Occurrence{},
						typeExplicit: m.Spec.TypeExplicit,
					}
					index[key] = f
					res.Fields = append(res.Fields, f)
				} else {
					applyType(f, m.Spec, res, part, pi.Index, m.Raw)
				}

				f.Occurrences = append(f.Occurrences, Occurrence{
					Part:      part,
					Paragraph: pi.Index,
					TablePath: cloneInts(pi.TablePath),
					Heading:   headingForAnchor,
					Start:     m.Start,
					End:       m.End,
					Raw:       m.Raw,
					Context:   snippet(text, 120),
				})
			}
		}
	}

	return res, nil
}

func applyType(f *Field, spec placeholder.Spec, res *Result, part string, para int, raw string) {
	if f.Type == spec.Type {
		if spec.TypeExplicit {
			f.typeExplicit = true
		}
		return
	}

	// 原先只是默认字符串，现在出现显式类型：升级。
	if !f.typeExplicit && spec.TypeExplicit {
		f.setType(spec.Type)
		return
	}
	// 已有显式类型，新出现的是无类型默认值：保留原类型。
	if f.typeExplicit && !spec.TypeExplicit {
		return
	}

	res.Warnings = append(res.Warnings, Warning{
		Code: "TYPE_CONFLICT",
		Message: fmt.Sprintf("字段「%s」出现不同类型：%s 与 %s，已按 %s 处理",
			f.Label, placeholder.DisplayName(f.Type), placeholder.DisplayName(spec.Type), placeholder.DisplayName(f.Type)),
		Part: part, Paragraph: para, Raw: raw,
	})
}

func (f *Field) setType(t placeholder.Type) {
	ti, _ := placeholder.Info(t)
	f.Type = t
	f.TypeName = ti.Name
	f.Control = ti.Control
	f.typeExplicit = true
}

// ---- 段落扫描 ----

type paraInfo struct {
	Node        *ooxml.Node
	Parent      *ooxml.Node
	Index       int
	TablePath   []int
	Heading     int
	Table       *ooxml.Node
	TableParent *ooxml.Node
}

func collectParagraphs(root *ooxml.Node) []paraInfo {
	var out []paraInfo

	var walk func(n *ooxml.Node, tablePath []int, table, tableParent *ooxml.Node)
	walk = func(n *ooxml.Node, tablePath []int, table, tableParent *ooxml.Node) {
		tableIdx := 0
		for _, c := range n.Children {
			if c.Kind != ooxml.Element {
				continue
			}
			switch c.Local {
			case "txbxContent":
				// 文本框内容 v1 暂不扫描，避免与正文重复。
				continue
			case "p":
				out = append(out, paraInfo{
					Node: c, Parent: n, Index: len(out),
					TablePath: cloneInts(tablePath), Heading: headingLevel(c),
					Table: table, TableParent: tableParent,
				})
			case "tbl":
				idx := tableIdx
				tableIdx++
				for rowIdx, tr := range c.ChildrenNamed("tr") {
					for cellIdx, tc := range tr.ChildrenNamed("tc") {
						walk(tc, append(cloneInts(tablePath), idx, rowIdx, cellIdx), c, n)
					}
				}
			default:
				walk(c, tablePath, table, tableParent)
			}
		}
	}

	walk(root, nil, nil, nil)
	return out
}

func headingLevel(p *ooxml.Node) int {
	pPr := p.FirstChild("pPr")
	if pPr == nil {
		return 0
	}
	if ol := pPr.FirstChild("outlineLvl"); ol != nil {
		if v, ok := ol.Attr("val"); ok {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n >= 0 && n <= 8 {
				return n + 1
			}
		}
	}
	ps := pPr.FirstChild("pStyle")
	if ps == nil {
		return 0
	}
	v, ok := ps.Attr("val")
	if !ok {
		return 0
	}
	v = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(v), " ", ""))
	for _, prefix := range []string{"heading", "标题"} {
		if strings.HasPrefix(v, prefix) {
			n, err := strconv.Atoi(strings.TrimPrefix(v, prefix))
			if err == nil && n >= 1 && n <= 9 {
				return n
			}
		}
	}
	return 0
}

type textSeg struct {
	node   *ooxml.Node
	run    *ooxml.Node
	parent *ooxml.Node
	start  int
	end    int
}

// paragraphText 提取段落纯文本，并记录每个 w:t 对应的字符区间。
func paragraphText(p *ooxml.Node) (string, []textSeg) {
	var b strings.Builder
	var segs []textSeg

	var walk func(n *ooxml.Node, run *ooxml.Node, runParent *ooxml.Node)
	walk = func(n *ooxml.Node, run *ooxml.Node, runParent *ooxml.Node) {
		for _, c := range n.Children {
			if c.Kind != ooxml.Element {
				continue
			}
			switch c.Local {
			case "txbxContent":
				continue
			case "p":
				// 嵌套段落（文本框等）不属于本段。
				continue
			case "r":
				walk(c, c, n)
			case "t":
				s := c.TextContent()
				start := b.Len()
				b.WriteString(s)
				segs = append(segs, textSeg{node: c, run: run, parent: runParent, start: start, end: b.Len()})
			case "tab":
				b.WriteString("\t")
			case "br", "cr":
				b.WriteString("\n")
			case "noBreakHyphen":
				b.WriteString("-")
			default:
				walk(c, run, runParent)
			}
		}
	}

	walk(p, nil, nil)
	return b.String(), segs
}

func snippet(s string, maxRunes int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes]) + "…"
}

func cloneInts(in []int) []int {
	if len(in) == 0 {
		return nil
	}
	out := make([]int, len(in))
	copy(out, in)
	return out
}
