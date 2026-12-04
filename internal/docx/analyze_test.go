package docx

import (
	"archive/zip"
	"bytes"
	"testing"
)

const testContentTypes = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
</Types>`

func buildTestDocx(t *testing.T, documentXML string, extra map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	write := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	write("[Content_Types].xml", testContentTypes)
	write("word/document.xml", documentXML)
	for name, content := range extra {
		write(name, content)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestAnalyzeSplitRunsAndTable(t *testing.T) {
	doc := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:body>
<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>背景</w:t></w:r></w:p>
<w:p><w:r><w:t>任务单号：{{任</w:t></w:r><w:r><w:t>务单号}}</w:t></w:r></w:p>
<w:p><w:r><w:t>{{日期：日期}}</w:t></w:r><w:r><w:t> / {{创建人}}</w:t></w:r><w:r><w:t>{{}}</w:t></w:r></w:p>
<w:tbl>
<w:tr><w:tc><w:p><w:r><w:t>{{备注：补充说明}}</w:t></w:r></w:p></w:tc></w:tr>
</w:tbl>
<w:p><w:r><w:t>{{负责人：字符传}}</w:t></w:r></w:p>
</w:body>
</w:document>`

	res, err := AnalyzeBytes(buildTestDocx(t, doc, nil))
	if err != nil {
		t.Fatal(err)
	}

	wantFields := []string{"任务单号", "日期", "创建人", "备注：补充说明", "负责人"}
	if len(res.Fields) != len(wantFields) {
		t.Fatalf("fields = %d, want %d: %+v", len(res.Fields), len(wantFields), res.Fields)
	}
	for i, want := range wantFields {
		if res.Fields[i].Label != want {
			t.Fatalf("field[%d] = %q, want %q", i, res.Fields[i].Label, want)
		}
	}

	// 拆分 run 的字段必须被识别为一个字段、一处锚点。
	f := res.Fields[0]
	if len(f.Occurrences) != 1 {
		t.Fatalf("任务单号 occurrences = %d, want 1", len(f.Occurrences))
	}
	if f.Occurrences[0].Paragraph != 1 {
		t.Fatalf("paragraph = %d, want 1", f.Occurrences[0].Paragraph)
	}
	if f.Occurrences[0].Heading != "背景" {
		t.Fatalf("heading = %q, want 背景", f.Occurrences[0].Heading)
	}

	// 表格位置。
	tf := res.Fields[3]
	if got := tf.Occurrences[0].TablePath; len(got) != 3 || got[0] != 0 || got[1] != 0 || got[2] != 0 {
		t.Fatalf("tablePath = %v, want [0 0 0]", got)
	}

	// 日期被显式标注，字符传被纠正。
	if res.Fields[1].Type != "date" {
		t.Fatalf("日期 type = %q, want date", res.Fields[1].Type)
	}
	if res.Fields[4].Type != "string" || !res.Fields[4].typeExplicit {
		t.Fatalf("负责人 = %+v, want string explicit", res.Fields[4])
	}

	var hasEmpty, hasTypo bool
	for _, w := range res.Warnings {
		switch w.Code {
		case "EMPTY_PLACEHOLDER":
			hasEmpty = true
		case "TYPE_TYPO":
			hasTypo = true
		}
	}
	if !hasEmpty || !hasTypo {
		t.Fatalf("warnings = %+v, want EMPTY_PLACEHOLDER and TYPE_TYPO", res.Warnings)
	}

	if res.Placeholders != 6 {
		t.Fatalf("placeholders = %d, want 6", res.Placeholders)
	}
}

func TestAnalyzeHeader(t *testing.T) {
	doc := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>
<w:p><w:r><w:t>{{正文}}</w:t></w:r></w:p></w:body></w:document>`
	header := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:hdr xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:p><w:r><w:t>{{页眉}}</w:t></w:r></w:p></w:hdr>`

	res, err := AnalyzeBytes(buildTestDocx(t, doc, map[string]string{"word/header1.xml": header}))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Fields) != 2 {
		t.Fatalf("fields = %d, want 2: %+v", len(res.Fields), res.Fields)
	}
	if res.Fields[1].Label != "页眉" || res.Fields[1].Occurrences[0].Part != "word/header1.xml" {
		t.Fatalf("header field = %+v", res.Fields[1])
	}
}

func TestAnalyzeDuplicateField(t *testing.T) {
	doc := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>
<w:p><w:r><w:t>{{任务单号}}</w:t></w:r></w:p>
<w:p><w:r><w:t>{{任务单号：字符串}}</w:t></w:r></w:p>
</w:body></w:document>`
	res, err := AnalyzeBytes(buildTestDocx(t, doc, nil))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Fields) != 1 {
		t.Fatalf("fields = %d, want 1", len(res.Fields))
	}
	if len(res.Fields[0].Occurrences) != 2 {
		t.Fatalf("occurrences = %d, want 2", len(res.Fields[0].Occurrences))
	}
	if !res.Fields[0].typeExplicit {
		t.Fatal("field should be upgraded to explicit type")
	}
}
