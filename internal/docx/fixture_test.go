package docx

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFixtureBasic(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "fixtures", "basic.docx")
	if _, err := os.Stat(path); err != nil {
		t.Skip("fixture 不存在，先运行 testdata/fixtures/generate.py")
	}
	res, err := AnalyzeFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"任务单号", "日期", "创建人", "背景", "摘要"}
	if len(res.Fields) != len(want) {
		t.Fatalf("fields = %d, want %d: %+v", len(res.Fields), len(want), res.Fields)
	}
	for i, label := range want {
		if res.Fields[i].Label != label {
			t.Fatalf("field[%d] = %q, want %q", i, res.Fields[i].Label, label)
		}
	}
	if res.Fields[1].Type != "date" {
		t.Fatalf("日期 type = %q, want date", res.Fields[1].Type)
	}
	if res.Fields[3].Type != "richtext" || res.Fields[4].Type != "paragraph" {
		t.Fatalf("背景/摘要 type = %q/%q", res.Fields[3].Type, res.Fields[4].Type)
	}
	if len(res.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %+v", res.Warnings)
	}
}

func TestFixtureAdvanced(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "fixtures", "advanced.docx")
	if _, err := os.Stat(path); err != nil {
		t.Skip("fixture 不存在，先运行 testdata/fixtures/generate.py")
	}
	res, err := AnalyzeFile(path)
	if err != nil {
		t.Fatal(err)
	}
	byLabel := map[string]*Field{}
	for _, f := range res.Fields {
		byLabel[f.Label] = f
	}
	for _, label := range []string{"章节号", "小节标题", "任务单号", "备注：补充说明", "条目", "附件", "负责人", "文档编号", "页码"} {
		if byLabel[label] == nil {
			t.Fatalf("missing field %q; got %+v", label, byLabel)
		}
	}
	if got := len(byLabel["任务单号"].Occurrences); got != 2 {
		t.Fatalf("任务单号 occurrences = %d, want 2", got)
	}
	if byLabel["小节标题"].Type != "heading" {
		t.Fatalf("小节标题 type = %q, want heading", byLabel["小节标题"].Type)
	}
	if byLabel["条目"].Type != "list" || byLabel["附件"].Type != "image" {
		t.Fatal("list/image type mismatch")
	}
	if len(byLabel["备注：补充说明"].Occurrences[0].TablePath) == 0 {
		t.Fatal("备注 should be in a table")
	}

	var hasTypo, hasEmpty bool
	for _, w := range res.Warnings {
		switch w.Code {
		case "TYPE_TYPO":
			hasTypo = true
		case "EMPTY_PLACEHOLDER":
			hasEmpty = true
		}
	}
	if !hasTypo || !hasEmpty {
		t.Fatalf("warnings = %+v, want TYPE_TYPO and EMPTY_PLACEHOLDER", res.Warnings)
	}
}
