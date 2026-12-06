package markdown

import (
	"strings"
	"testing"
)

func TestRenderBlocksAndInline(t *testing.T) {
	md := "# 标题\n\n段落 **粗体** 与 `code`。\n\n| A | B |\n|---|---|\n| 1 | 2 |\n\n```go\nfmt.Println(\"x\")\n```\n\n[文档](docs/api.md)\n\n![图](screenshots/10-templates.png)"
	html := Render(md, Options{Image: func(url string) string {
		if url == "screenshots/10-templates.png" {
			return "data:image/png;base64,AAAA"
		}
		return ""
	}})
	for _, want := range []string{"<h1>标题</h1>", "<strong>粗体</strong>", "<code>code</code>", "<table>", "<th>A</th>", "<pre><code", "fmt.Println", `href="docs/api.md"`, `src="data:image/png;base64,AAAA"`} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %q in:\n%s", want, html)
		}
	}
}

func TestRenderMissingImage(t *testing.T) {
	html := Render("![x](nope.png)", Options{Image: func(string) string { return "" }})
	if !strings.Contains(html, "md-missing-image") {
		t.Fatalf("missing image fallback: %s", html)
	}
}
