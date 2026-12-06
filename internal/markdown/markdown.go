package markdown

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

// Options 控制图片等资源解析。
type Options struct {
	// Image 把 Markdown 图片地址解析成可直接放进 src 的值（通常是 data URI）。
	// 返回空字符串表示无法解析。
	Image func(url string) string
}

var (
	reHeading = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	reFence   = regexp.MustCompile("^```(.*)$")
	reUL      = regexp.MustCompile(`^\s*[-*]\s+(.*)$`)
	reOL      = regexp.MustCompile(`^\s*\d+\.\s+(.*)$`)
	reHR      = regexp.MustCompile(`^\s*(---+|\*\*\*+|___+)\s*$`)
	reCode    = regexp.MustCompile("`([^`]+)`")
	reImage   = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	reLink    = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	reBold    = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	reItalic  = regexp.MustCompile(`\*([^*\n]+)\*`)
)

// Render 把受控 Markdown 子集渲染为 HTML。
func Render(src string, opt Options) string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	lines := strings.Split(src, "\n")
	var out strings.Builder
	for i := 0; i < len(lines); {
		line := lines[i]
		if strings.TrimSpace(line) == "" {
			i++
			continue
		}

		if m := reFence.FindStringSubmatch(line); m != nil {
			lang := strings.TrimSpace(m[1])
			i++
			var code []string
			for i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
				code = append(code, lines[i])
				i++
			}
			if i < len(lines) {
				i++
			}
			out.WriteString("<pre><code")
			if lang != "" {
				out.WriteString(` class="language-` + html.EscapeString(lang) + `"`)
			}
			out.WriteString(">")
			out.WriteString(html.EscapeString(strings.Join(code, "\n")))
			out.WriteString("</code></pre>\n")
			continue
		}

		if m := reHeading.FindStringSubmatch(line); m != nil {
			level := len(m[1])
			out.WriteString(fmt.Sprintf("<h%d>%s</h%d>\n", level, inline(m[2], opt), level))
			i++
			continue
		}

		if reHR.MatchString(line) {
			out.WriteString("<hr />\n")
			i++
			continue
		}

		if isTableStart(lines, i) {
			rows, next := collectTable(lines, i)
			out.WriteString(renderTable(rows, opt))
			i = next
			continue
		}

		if reUL.MatchString(line) || reOL.MatchString(line) {
			ordered := reOL.MatchString(line)
			var items []string
			for i < len(lines) {
				if ordered {
					m := reOL.FindStringSubmatch(lines[i])
					if m == nil {
						break
					}
					items = append(items, inline(m[1], opt))
				} else {
					m := reUL.FindStringSubmatch(lines[i])
					if m == nil {
						break
					}
					items = append(items, inline(m[1], opt))
				}
				i++
			}
			if ordered {
				out.WriteString("<ol>\n")
			} else {
				out.WriteString("<ul>\n")
			}
			for _, item := range items {
				out.WriteString("<li>" + item + "</li>\n")
			}
			if ordered {
				out.WriteString("</ol>\n")
			} else {
				out.WriteString("</ul>\n")
			}
			continue
		}

		if strings.HasPrefix(strings.TrimSpace(line), ">") {
			var buf []string
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">") {
				buf = append(buf, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[i]), ">")))
				i++
			}
			out.WriteString("<blockquote>")
			out.WriteString(inline(strings.Join(buf, " "), opt))
			out.WriteString("</blockquote>\n")
			continue
		}

		var para []string
		for i < len(lines) && strings.TrimSpace(lines[i]) != "" {
			if len(para) > 0 && isBlockStart(lines, i) {
				break
			}
			para = append(para, strings.TrimSpace(lines[i]))
			i++
		}
		out.WriteString("<p>")
		for j, p := range para {
			if j > 0 {
				out.WriteString("<br/>")
			}
			out.WriteString(inline(p, opt))
		}
		out.WriteString("</p>\n")
	}
	return out.String()
}

func isBlockStart(lines []string, i int) bool {
	line := lines[i]
	if reFence.MatchString(line) || reHeading.MatchString(line) || reHR.MatchString(line) {
		return true
	}
	if reUL.MatchString(line) || reOL.MatchString(line) || strings.HasPrefix(strings.TrimSpace(line), ">") {
		return true
	}
	return isTableStart(lines, i)
}

func isTableStart(lines []string, i int) bool {
	if i+1 >= len(lines) || !strings.Contains(lines[i], "|") {
		return false
	}
	sep := strings.TrimSpace(lines[i+1])
	return strings.Contains(sep, "-") && strings.Contains(sep, "|") || (strings.HasPrefix(sep, "|") && strings.Contains(sep, "-"))
}

func splitCells(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	parts := strings.Split(line, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func collectTable(lines []string, i int) ([][]string, int) {
	var rows [][]string
	for i < len(lines) && strings.Contains(lines[i], "|") && strings.TrimSpace(lines[i]) != "" {
		rows = append(rows, splitCells(lines[i]))
		i++
	}
	return rows, i
}

func renderTable(rows [][]string, opt Options) string {
	if len(rows) < 2 {
		return ""
	}
	head := rows[0]
	body := rows[2:]
	if len(body) < 0 {
		body = nil
	}
	var out strings.Builder
	out.WriteString("<table><thead><tr>")
	for _, cell := range head {
		out.WriteString("<th>" + inline(cell, opt) + "</th>")
	}
	out.WriteString("</tr></thead><tbody>")
	for _, row := range body {
		out.WriteString("<tr>")
		for _, cell := range row {
			out.WriteString("<td>" + inline(cell, opt) + "</td>")
		}
		out.WriteString("</tr>")
	}
	out.WriteString("</tbody></table>\n")
	return out.String()
}

func inline(text string, opt Options) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	escaped := html.EscapeString(text)

	// 保护行内 code，避免被后续粗体/斜体规则改写。
	codes := make([]string, 0, 4)
	escaped = reCode.ReplaceAllStringFunc(escaped, func(m string) string {
		sub := reCode.FindStringSubmatch(m)
		idx := len(codes)
		codes = append(codes, "<code>"+sub[1]+"</code>")
		return fmt.Sprintf("\x00CODE%d\x00", idx)
	})

	escaped = reImage.ReplaceAllStringFunc(escaped, func(m string) string {
		sub := reImage.FindStringSubmatch(m)
		alt := sub[1]
		url := html.UnescapeString(sub[2])
		if opt.Image != nil {
			if src := opt.Image(url); src != "" {
				return `<img alt="` + alt + `" src="` + html.EscapeString(src) + `" loading="lazy" />`
			}
		}
		return `<span class="md-missing-image">[图片：` + alt + `]</span>`
	})

	escaped = reLink.ReplaceAllStringFunc(escaped, func(m string) string {
		sub := reLink.FindStringSubmatch(m)
		text := sub[1]
		url := sub[2]
		return `<a class="md-link" href="` + html.EscapeString(url) + `">` + text + `</a>`
	})

	escaped = reBold.ReplaceAllString(escaped, `<strong>$1</strong>`)
	escaped = reItalic.ReplaceAllString(escaped, `<em>$1</em>`)

	for i, code := range codes {
		escaped = strings.ReplaceAll(escaped, fmt.Sprintf("\x00CODE%d\x00", i), code)
	}
	return escaped
}
