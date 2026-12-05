package docx

import (
	"os"
	"strings"
	"testing"

	"docgen/internal/ooxml"
)

func TestRenderTable(t *testing.T) {
	data, err := os.ReadFile("../../testdata/fixtures/table.docx")
	if err != nil {
		t.Fatal(err)
	}
	out, err := RenderBytes(data, map[string]any{
		"任务单号": "T-1",
		"日期":   "2026-12-05",
		"创建人":  "张三",
		"背景":   "<p>背景</p>",
		"摘要":   "摘要",
		"明细": map[string]any{
			"columns": []any{"项目", "金额"},
			"rows": []any{
				[]any{"A", "100"},
				[]any{"B", "200"},
			},
		},
	}, RenderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := ooxml.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	xml, err := pkg.Part("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	text := string(xml)
	for _, want := range []string{"<w:tbl>", "项目", "金额", "A", "100", "B", "200"} {
		if !strings.Contains(text, want) {
			t.Fatalf("table XML missing %q", want)
		}
	}
	if strings.Contains(text, "{{明细") {
		t.Fatal("table placeholder left")
	}
	res, err := AnalyzeBytes(out)
	if err != nil {
		t.Fatal(err)
	}
	if res.Placeholders != 0 {
		t.Fatalf("placeholders = %d", res.Placeholders)
	}
}

func TestRenderImage(t *testing.T) {
	data, err := os.ReadFile("../../testdata/fixtures/advanced.docx")
	if err != nil {
		t.Fatal(err)
	}
	// 1x1 PNG
	png := "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="
	out, err := RenderBytes(data, map[string]any{
		"附件": map[string]any{
			"data": "data:image/png;base64," + png,
			"mime": "image/png", "width": 80, "height": 80,
		},
	}, RenderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := ooxml.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	names := pkg.PartNames()
	foundMedia := false
	for _, name := range names {
		if strings.HasPrefix(name, "word/media/") && strings.HasSuffix(name, ".png") {
			foundMedia = true
		}
	}
	if !foundMedia {
		t.Fatalf("no media part: %v", names)
	}
	doc, err := pkg.Part("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(doc), "<w:drawing>") || !strings.Contains(string(doc), "wp:inline") {
		t.Fatal("drawing missing")
	}
	if strings.Contains(string(doc), "{{附件") {
		t.Fatal("image placeholder left")
	}
	rels, err := pkg.Part("word/_rels/document.xml.rels")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rels), "relationships/image") {
		t.Fatalf("image relationship missing: %s", rels)
	}
	types, err := pkg.Part("[Content_Types].xml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(types), `Extension="png"`) {
		t.Fatal("png content type missing")
	}
}

func TestRenderNativeList(t *testing.T) {
	data, err := os.ReadFile("../../testdata/fixtures/advanced.docx")
	if err != nil {
		t.Fatal(err)
	}
	out, err := RenderBytes(data, map[string]any{
		"条目": []any{"条目一", "条目二"},
	}, RenderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := ooxml.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := pkg.Part("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(doc), "<w:numPr>") {
		t.Fatal("numPr missing")
	}
	if strings.Contains(string(doc), "• 条目") {
		t.Fatal("text bullet prefix should not be used with native numbering")
	}
	numbering, err := pkg.Part("word/numbering.xml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(numbering), `w:val="bullet"`) {
		t.Fatal("bullet numbering definition missing")
	}
}

func TestBulletNumberingCreatesPart(t *testing.T) {
	data, err := os.ReadFile("../../testdata/fixtures/basic.docx")
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := ooxml.Open(data)
	if err != nil {
		t.Fatal(err)
	}
	id, err := ensureBulletNumbering(pkg, "word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	if id <= 0 || !pkg.HasPart("word/numbering.xml") {
		t.Fatalf("numbering part not created: id=%d", id)
	}
	rels, err := pkg.Part("word/_rels/document.xml.rels")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rels), "relationships/numbering") {
		t.Fatal("numbering relationship missing")
	}
	types, err := pkg.Part("[Content_Types].xml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(types), "/word/numbering.xml") {
		t.Fatal("numbering content type override missing")
	}
	if _, err := pkg.Bytes(); err != nil {
		t.Fatal(err)
	}
}

func TestRenderHyperlink(t *testing.T) {
	data, err := os.ReadFile("../../testdata/fixtures/basic.docx")
	if err != nil {
		t.Fatal(err)
	}
	out, err := RenderBytes(data, map[string]any{
		"背景": `<p>查看 <a href="https://example.com/docs">文档</a></p>`,
	}, RenderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := ooxml.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := pkg.Part("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(doc), "<w:hyperlink") || !strings.Contains(string(doc), `r:id="rId`) {
		t.Fatalf("hyperlink missing: %s", doc)
	}
	rels, err := pkg.Part("word/_rels/document.xml.rels")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rels), "https://example.com/docs") || !strings.Contains(string(rels), `TargetMode="External"`) {
		t.Fatalf("hyperlink relationship missing: %s", rels)
	}
	if strings.Contains(string(doc), "{{背景") {
		t.Fatal("rich text placeholder left")
	}
}

func TestRenderTableVariables(t *testing.T) {
	data, err := os.ReadFile("../../testdata/fixtures/table-vars.docx")
	if err != nil {
		t.Fatal(err)
	}
	out, err := RenderBytes(data, map[string]any{
		"任务单号": "T-2026-001", "日期": "2026-12-05", "创建人": "张三",
		"背景": "背景内容", "摘要": "摘要内容", "项目名称": "智慧园区", "负责人": "李四",
	}, RenderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	text := documentText(t, out)
	for _, want := range []string{"智慧园区", "负责人：李四", "编号：T-2026-001"} {
		if !strings.Contains(text, want) {
			t.Fatalf("table cell value missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "{{") {
		t.Fatalf("placeholders left:\n%s", text)
	}
	res, err := AnalyzeBytes(out)
	if err != nil {
		t.Fatal(err)
	}
	if res.Placeholders != 0 {
		t.Fatalf("placeholders = %d", res.Placeholders)
	}
}
