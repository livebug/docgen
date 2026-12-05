package docx

// 一个极简 HTML 解析器，只服务富文本回填：
// 支持 p/div/h1-h6/ul/ol/li/br/b/strong/i/em/u/s/a/span/font，忽略 script/style 等。
// 不追求 HTML5 完整语义，只要求对 contenteditable 产物稳定。

import (
	"html"
	"strings"
	"unicode"
)

type htmlNode struct {
	tag      string
	attrs    map[string]string
	children []*htmlNode
	text     string
	isText   bool
}

var voidTags = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true,
	"hr": true, "img": true, "input": true, "link": true, "meta": true,
	"param": true, "source": true, "track": true, "wbr": true,
}

func parseHTMLFragment(src string) *htmlNode {
	root := &htmlNode{tag: "#root"}
	stack := []*htmlNode{root}
	i := 0
	for i < len(src) {
		if src[i] != '<' {
			next := strings.IndexByte(src[i:], '<')
			if next < 0 {
				next = len(src) - i
			}
			appendHTMLText(stack[len(stack)-1], src[i:i+next])
			i += next
			continue
		}

		if strings.HasPrefix(src[i:], "<!--") {
			end := strings.Index(src[i+4:], "-->")
			if end < 0 {
				break
			}
			i += 4 + end + 3
			continue
		}
		if strings.HasPrefix(src[i:], "<!") || strings.HasPrefix(src[i:], "<?") {
			end := strings.IndexByte(src[i:], '>')
			if end < 0 {
				break
			}
			i += end + 1
			continue
		}

		end := findTagEnd(src, i)
		if end < 0 {
			appendHTMLText(stack[len(stack)-1], src[i:])
			break
		}
		raw := src[i+1 : end]
		i = end + 1

		if strings.HasPrefix(raw, "/") {
			name := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(raw, "/")))
			if name == "" {
				continue
			}
			for j := len(stack) - 1; j > 0; j-- {
				if stack[j].tag == name {
					stack = stack[:j]
					break
				}
			}
			continue
		}

		name, attrs, selfClosing := parseHTMLTag(raw)
		if name == "" {
			continue
		}
		if name == "li" {
			closeOpenTag(&stack, "li")
		}
		if name == "p" {
			closeOpenTag(&stack, "p")
		}
		parent := stack[len(stack)-1]
		node := &htmlNode{tag: name, attrs: attrs}
		parent.children = append(parent.children, node)

		if selfClosing || voidTags[name] {
			continue
		}
		if len(stack) < 200 {
			stack = append(stack, node)
		}
	}
	return root
}

func closeOpenTag(stack *[]*htmlNode, tag string) {
	s := *stack
	for i := len(s) - 1; i > 0; i-- {
		if s[i].tag == tag {
			*stack = s[:i]
			return
		}
	}
}

func findTagEnd(src string, start int) int {
	quote := byte(0)
	for i := start + 1; i < len(src); i++ {
		c := src[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			continue
		}
		if c == '>' {
			return i
		}
	}
	return -1
}

func parseHTMLTag(raw string) (string, map[string]string, bool) {
	raw = strings.TrimSpace(raw)
	selfClosing := strings.HasSuffix(raw, "/")
	raw = strings.TrimSpace(strings.TrimSuffix(raw, "/"))

	nameEnd := 0
	for nameEnd < len(raw) && !unicode.IsSpace(rune(raw[nameEnd])) {
		nameEnd++
	}
	name := strings.ToLower(raw[:nameEnd])
	attrs := map[string]string{}
	rest := raw[nameEnd:]
	for len(rest) > 0 {
		rest = strings.TrimLeftFunc(rest, unicode.IsSpace)
		if rest == "" {
			break
		}
		eq := strings.IndexByte(rest, '=')
		space := strings.IndexFunc(rest, unicode.IsSpace)
		if eq < 0 || (space >= 0 && space < eq) {
			key := rest
			if space >= 0 {
				key = rest[:space]
			}
			attrs[strings.ToLower(key)] = ""
			if space < 0 {
				break
			}
			rest = rest[space:]
			continue
		}
		key := strings.ToLower(strings.TrimSpace(rest[:eq]))
		rest = strings.TrimLeftFunc(rest[eq+1:], unicode.IsSpace)
		var value string
		if len(rest) > 0 && (rest[0] == '"' || rest[0] == '\'') {
			quote := rest[0]
			end := strings.IndexByte(rest[1:], quote)
			if end < 0 {
				value = rest[1:]
				rest = ""
			} else {
				value = rest[1 : 1+end]
				rest = rest[1+end+1:]
			}
		} else {
			end := strings.IndexFunc(rest, unicode.IsSpace)
			if end < 0 {
				value = rest
				rest = ""
			} else {
				value = rest[:end]
				rest = rest[end:]
			}
		}
		attrs[key] = html.UnescapeString(value)
	}
	return name, attrs, selfClosing
}

func appendHTMLText(parent *htmlNode, raw string) {
	text := strings.ReplaceAll(html.UnescapeString(raw), "\u00a0", " ")
	if text == "" {
		return
	}
	if n := len(parent.children); n > 0 && parent.children[n-1].isText {
		parent.children[n-1].text += text
		return
	}
	parent.children = append(parent.children, &htmlNode{text: text, isText: true})
}

// ---- 转换 ----

type runStyle struct {
	bold      bool
	italic    bool
	underline bool
	strike    bool
	color     string
	size      int // half-points
	link      string
}

type runSpec struct {
	text  string
	style runStyle
}

type blockSpec struct {
	kind    string // p / li
	runs    []runSpec
	ordered bool
	index   int
	numID   int // >0 时使用 Word 原生编号
}

func styleEqual(a, b runStyle) bool {
	return a.bold == b.bold && a.italic == b.italic && a.underline == b.underline &&
		a.strike == b.strike && a.color == b.color && a.size == b.size && a.link == b.link
}

func pushRun(out *[]runSpec, text string, style runStyle) {
	if text == "" {
		return
	}
	if n := len(*out); n > 0 && styleEqual((*out)[n-1].style, style) {
		(*out)[n-1].text += text
		return
	}
	*out = append(*out, runSpec{text: text, style: style})
}

func inlineRuns(nodes []*htmlNode, style runStyle) []runSpec {
	out := make([]runSpec, 0, 8)
	for _, node := range nodes {
		if node.isText {
			pushRun(&out, node.text, style)
			continue
		}
		if node.tag == "" || node.tag == "script" || node.tag == "style" || node.tag == "head" {
			continue
		}
		switch node.tag {
		case "br":
			pushRun(&out, "\n", style)
		case "img":
			pushRun(&out, node.attrs["alt"], style)
		case "b", "strong":
			next := style
			next.bold = true
			out = append(out, inlineRuns(node.children, next)...)
		case "i", "em":
			next := style
			next.italic = true
			out = append(out, inlineRuns(node.children, next)...)
		case "u":
			next := style
			next.underline = true
			out = append(out, inlineRuns(node.children, next)...)
		case "s", "strike", "del":
			next := style
			next.strike = true
			out = append(out, inlineRuns(node.children, next)...)
		case "a":
			next := style
			next.color = "0563C1"
			next.underline = true
			next.link = node.attrs["href"]
			out = append(out, inlineRuns(node.children, next)...)
		case "span", "font":
			next := style
			if c := styleColor(node.attrs["style"]); c != "" {
				next.color = c
			}
			out = append(out, inlineRuns(node.children, next)...)
		default:
			out = append(out, inlineRuns(node.children, style)...)
		}
	}
	return out
}

func hasText(runs []runSpec) bool {
	for _, r := range runs {
		if strings.TrimSpace(r.text) != "" {
			return true
		}
	}
	return false
}

func headingStyle(level int) runStyle {
	sizes := []int{32, 28, 26, 24, 22, 21}
	if level < 1 {
		level = 1
	}
	if level > 6 {
		level = 6
	}
	return runStyle{bold: true, size: sizes[level-1]}
}

func htmlToBlocks(src string) []blockSpec {
	if strings.TrimSpace(src) == "" {
		return nil
	}
	root := parseHTMLFragment(src)
	blocks := make([]blockSpec, 0, 8)
	pending := make([]runSpec, 0, 8)

	flush := func() {
		if hasText(pending) {
			blocks = append(blocks, blockSpec{kind: "p", runs: pending})
		}
		pending = pending[:0]
	}

	for _, node := range root.children {
		if node.isText {
			pushRun(&pending, node.text, runStyle{})
			continue
		}
		switch node.tag {
		case "p", "div", "blockquote", "pre":
			flush()
			runs := inlineRuns(node.children, runStyle{})
			if hasText(runs) {
				blocks = append(blocks, blockSpec{kind: "p", runs: runs})
			}
		case "h1", "h2", "h3", "h4", "h5", "h6":
			flush()
			level := int(node.tag[1] - '0')
			runs := inlineRuns(node.children, headingStyle(level))
			if hasText(runs) {
				blocks = append(blocks, blockSpec{kind: "p", runs: runs})
			}
		case "ul", "ol":
			flush()
			index := 0
			for _, li := range node.children {
				if li.isText || li.tag != "li" {
					continue
				}
				runs := inlineRuns(li.children, runStyle{})
				if hasText(runs) {
					blocks = append(blocks, blockSpec{kind: "li", runs: runs, ordered: node.tag == "ol", index: index})
					index++
				}
			}
		case "li":
			flush()
			runs := inlineRuns(node.children, runStyle{})
			if hasText(runs) {
				blocks = append(blocks, blockSpec{kind: "li", runs: runs})
			}
		case "br":
			pushRun(&pending, "\n", runStyle{})
		default:
			pending = append(pending, inlineRuns([]*htmlNode{node}, runStyle{})...)
		}
	}
	flush()
	return blocks
}

func htmlToInlineRuns(src string) []runSpec {
	blocks := htmlToBlocks(src)
	out := make([]runSpec, 0, 8)
	for i, block := range blocks {
		if i > 0 {
			if n := len(out); n > 0 {
				out[n-1].text += "\n"
			} else {
				out = append(out, runSpec{text: "\n"})
			}
		}
		for _, run := range block.runs {
			pushRun(&out, run.text, run.style)
		}
	}
	return out
}

func htmlToText(src string) string {
	blocks := htmlToBlocks(src)
	var b strings.Builder
	for i, block := range blocks {
		if i > 0 {
			b.WriteByte('\n')
		}
		for _, run := range block.runs {
			b.WriteString(run.text)
		}
	}
	return b.String()
}

// ---- 颜色 ----

var colorNames = map[string]string{
	"black": "000000", "red": "C00000", "blue": "0563C1", "green": "008000",
	"gray": "808080", "grey": "808080", "orange": "FF8C00", "purple": "800080",
	"white": "FFFFFF",
}

func styleColor(style string) string {
	for _, decl := range strings.Split(style, ";") {
		parts := strings.SplitN(decl, ":", 2)
		if len(parts) != 2 {
			continue
		}
		if strings.TrimSpace(strings.ToLower(parts[0])) == "color" {
			return normalizeColor(strings.TrimSpace(parts[1]))
		}
	}
	return ""
}

func normalizeColor(value string) string {
	v := strings.ToLower(strings.TrimSpace(value))
	if v == "" {
		return ""
	}
	if c, ok := colorNames[v]; ok {
		return c
	}
	if strings.HasPrefix(v, "#") {
		h := v[1:]
		if len(h) == 3 {
			h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
		}
		if len(h) == 6 && isHex(h) {
			return strings.ToUpper(h)
		}
		return ""
	}
	if strings.HasPrefix(v, "rgb") {
		open := strings.IndexByte(v, '(')
		close := strings.IndexByte(v, ')')
		if open < 0 || close < open {
			return ""
		}
		parts := strings.Split(v[open+1:close], ",")
		if len(parts) < 3 {
			return ""
		}
		out := make([]byte, 0, 6)
		for i := 0; i < 3; i++ {
			n := 0
			for _, r := range strings.TrimSpace(parts[i]) {
				if r < '0' || r > '9' {
					break
				}
				n = n*10 + int(r-'0')
			}
			if n > 255 {
				n = 255
			}
			const hexDigits = "0123456789ABCDEF"
			out = append(out, hexDigits[n/16], hexDigits[n%16])
		}
		return string(out)
	}
	return ""
}

func isHex(s string) bool {
	for _, r := range s {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) {
			return false
		}
	}
	return true
}
