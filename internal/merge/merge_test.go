package merge

import (
	"os"
	"testing"

	"docgen/internal/docx"
	"docgen/internal/placeholder"
)

func scanFixture(t *testing.T, name string) *docx.Result {
	t.Helper()
	data, err := os.ReadFile("../../testdata/fixtures/" + name)
	if err != nil {
		t.Fatal(err)
	}
	result, err := docx.AnalyzeBytes(data)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestMergeSameTemplate(t *testing.T) {
	scan := scanFixture(t, "basic.docx")
	result := Merge([]Input{
		{ID: "a", Name: "A.docx", Scan: scan},
		{ID: "b", Name: "B.docx", Scan: scan},
	})
	if len(result.Fields) != 5 {
		t.Fatalf("fields = %d", len(result.Fields))
	}
	if len(result.Conflicts) != 0 {
		t.Fatalf("conflicts = %+v", result.Conflicts)
	}
	for _, field := range result.Fields {
		if len(field.TemplateIDs) != 2 || len(field.Occurrences) != 2 {
			t.Fatalf("field %s not merged: %+v", field.Key, field)
		}
		if field.Occurrences[0].TemplateName != "A.docx" {
			t.Fatalf("occurrence template missing")
		}
	}
}

func TestMergeUnion(t *testing.T) {
	result := Merge([]Input{
		{ID: "a", Name: "A.docx", Scan: scanFixture(t, "basic.docx")},
		{ID: "b", Name: "B.docx", Scan: scanFixture(t, "advanced.docx")},
	})
	if len(result.Fields) != 13 {
		t.Fatalf("fields = %d", len(result.Fields))
	}
	order := findField(result, "任务单号")
	if order == nil || len(order.Occurrences) != 3 {
		t.Fatalf("任务单号 merge failed: %+v", order)
	}
	if len(result.Conflicts) != 0 {
		t.Fatalf("conflicts = %+v", result.Conflicts)
	}
}

func TestMergeTypeRules(t *testing.T) {
	cases := []struct {
		a, b placeholder.Type
		want placeholder.Type
		ok   bool
	}{
		{placeholder.TypeString, placeholder.TypeRichText, placeholder.TypeRichText, true},
		{placeholder.TypeParagraph, placeholder.TypeRichText, placeholder.TypeRichText, true},
		{placeholder.TypeHeading, placeholder.TypeParagraph, placeholder.TypeParagraph, true},
		{placeholder.TypeString, placeholder.TypeDate, placeholder.TypeDate, true},
		{placeholder.TypeDate, placeholder.TypeNumber, "", false},
		{placeholder.TypeImage, placeholder.TypeTable, "", false},
	}
	for _, c := range cases {
		got, ok := mergeType(c.a, c.b)
		if ok != c.ok || (ok && got != c.want) {
			t.Fatalf("mergeType(%s,%s) = %s,%v; want %s,%v", c.a, c.b, got, ok, c.want, c.ok)
		}
	}
}

func findField(result *Result, key string) *Field {
	for _, field := range result.Fields {
		if field.Key == key {
			return field
		}
	}
	return nil
}
