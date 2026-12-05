package docx

import (
	"os"
	"strings"
	"testing"

	"docgen/internal/ooxml"
	"docgen/internal/placeholder"
)

func documentText(t *testing.T, data []byte) string {
	t.Helper()
	pkg, err := ooxml.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	root, err := pkg.ParsePart("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, para := range collectParagraphs(root) {
		text, _ := paragraphText(para.Node)
		b.WriteString(text)
		b.WriteByte('\n')
	}
	return b.String()
}

func TestRenderBasic(t *testing.T) {
	data, err := os.ReadFile("../../testdata/fixtures/basic.docx")
	if err != nil {
		t.Fatal(err)
	}
	out, err := RenderBytes(data, map[string]any{
		"任务单号": "TASK-2026-001",
		"日期":   "2026-12-05",
		"创建人":  "张三",
		"背景":   `<p>为提升交付效率，<b>启动</b>本工具建设。</p><ul><li>模板自动解析</li><li>同名字段复用</li></ul>`,
		"摘要":   "第一段\n第二段",
	}, RenderOptions{})
	if err != nil {
		t.Fatal(err)
	}

	text := documentText(t, out)
	for _, want := range []string{"TASK-2026-001", "2026年12月5日", "张三", "启动", "• 模板自动解析", "第一段\n第二段"} {
		if !strings.Contains(text, want) {
			t.Fatalf("rendered text missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "{{") {
		t.Fatalf("placeholders left:\n%s", text)
	}

	pkg, err := ooxml.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	xml, err := pkg.Part("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(xml), "<w:b") {
		t.Fatalf("rich text bold run missing")
	}

	res, err := AnalyzeBytes(out)
	if err != nil {
		t.Fatal(err)
	}
	if res.Placeholders != 0 {
		t.Fatalf("placeholders = %d, want 0", res.Placeholders)
	}
}

func TestRenderDateAndInline(t *testing.T) {
	data, err := os.ReadFile("../../testdata/fixtures/basic.docx")
	if err != nil {
		t.Fatal(err)
	}
	out, err := RenderBytes(data, map[string]any{
		"任务单号": "T1",
		"日期":   "2026-12-05",
		"创建人":  "李四",
		"背景":   `<p><span style="color: rgb(192, 0, 0)">红色</span>与<i>斜体</i></p>`,
		"摘要":   "摘要",
	}, RenderOptions{Types: map[string]placeholder.Type{"背景": placeholder.TypeRichText}})
	if err != nil {
		t.Fatal(err)
	}
	pkg, _ := ooxml.Open(out)
	xml, _ := pkg.Part("word/document.xml")
	s := string(xml)
	if !strings.Contains(s, "C00000") || !strings.Contains(s, "<w:i") {
		t.Fatalf("rich formatting missing")
	}
	if !strings.Contains(documentText(t, out), "2026年12月5日") {
		t.Fatal("date not formatted")
	}
}

func TestRenderHeaderFooter(t *testing.T) {
	data, err := os.ReadFile("../../testdata/fixtures/advanced.docx")
	if err != nil {
		t.Fatal(err)
	}
	out, err := RenderBytes(data, map[string]any{
		"文档编号": "DOC-2026-001",
		"页码":   "1",
	}, RenderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := ooxml.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		root, err := pkg.ParsePart(name)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		for _, para := range collectParagraphs(root) {
			text, _ := paragraphText(para.Node)
			b.WriteString(text)
		}
		return b.String()
	}
	if got := read("word/header1.xml"); !strings.Contains(got, "DOC-2026-001") {
		t.Fatalf("header = %q", got)
	}
	if got := read("word/footer1.xml"); !strings.Contains(got, "第 1 页") {
		t.Fatalf("footer = %q", got)
	}
}
