package placeholder

import "testing"

func TestParseContent(t *testing.T) {
	cases := []struct {
		in       string
		name     string
		typ      Type
		explicit bool
		codes    []string
	}{
		{"任务单号", "任务单号", TypeString, false, nil},
		{"ID：字符串", "ID", TypeString, true, nil},
		{"日期:日期", "日期", TypeDate, true, nil},
		{"背景：富文本", "背景", TypeRichText, true, nil},
		{"摘要: 段落", "摘要", TypeParagraph, true, nil},
		{" 任务单号 ： 字符串 ", "任务单号", TypeString, true, nil},
		{"金额：number", "金额", TypeNumber, true, nil},
		{"备注：补充说明", "备注：补充说明", TypeString, false, nil},
		{"备注：", "备注", TypeString, false, nil},
		{"a:b:c", "a:b:c", TypeString, false, nil},
		{"日期：日期：日期", "日期：日期", TypeDate, true, nil},
		{"负责人：字符传", "负责人", TypeString, true, []string{"TYPE_TYPO"}},
		{"字段：字符", "字段", TypeString, true, []string{"TYPE_TYPO"}},
		{"：字符串", "", "", false, []string{"EMPTY_NAME"}},
		{"   ", "", "", false, []string{"EMPTY_PLACEHOLDER"}},
	}
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) {
			spec, issues := ParseContent(c.in)
			if spec.Name != c.name {
				t.Fatalf("name = %q, want %q", spec.Name, c.name)
			}
			if spec.Type != c.typ {
				t.Fatalf("type = %q, want %q", spec.Type, c.typ)
			}
			if spec.TypeExplicit != c.explicit {
				t.Fatalf("explicit = %v, want %v", spec.TypeExplicit, c.explicit)
			}
			got := make([]string, len(issues))
			for i, is := range issues {
				got[i] = is.Code
			}
			if len(got) != len(c.codes) {
				t.Fatalf("issues = %v, want %v", got, c.codes)
			}
			for i := range got {
				if got[i] != c.codes[i] {
					t.Fatalf("issues = %v, want %v", got, c.codes)
				}
			}
		})
	}
}

func TestFind(t *testing.T) {
	text := "前{{甲}}中{{乙：日期}}后"
	got := Find(text)
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0].Raw != "{{甲}}" || got[0].Start != len("前") || got[0].End != len("前{{甲}}") {
		t.Fatalf("first match = %+v", got[0])
	}
	if got[1].Spec.Type != TypeDate || got[1].Spec.Name != "乙" {
		t.Fatalf("second spec = %+v", got[1].Spec)
	}
}

func TestFindEmpty(t *testing.T) {
	got := Find("a{{}}b{{  }}c")
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2: %+v", len(got), got)
	}
	for _, m := range got {
		if len(m.Issues) != 1 || m.Issues[0].Code != "EMPTY_PLACEHOLDER" {
			t.Fatalf("issues = %+v, want EMPTY_PLACEHOLDER", m.Issues)
		}
	}
}

func TestNormalizeKey(t *testing.T) {
	if NormalizeKey("  Task   ID ") != NormalizeKey("task id") {
		t.Fatal("NormalizeKey should fold spaces and case")
	}
	if NormalizeKey("任务单号") != NormalizeKey("任务单号") {
		t.Fatal("chinese key unstable")
	}
	if NormalizeKey("任务单号") == NormalizeKey("任务 单号") {
		t.Fatal("chinese internal spaces should not be removed")
	}
}

func TestTypeAliases(t *testing.T) {
	pairs := map[string]Type{
		"文本": TypeString, "TEXT": TypeString, "复杂段落": TypeRichText,
		"枚举": TypeSelect, "是否": TypeBool, "照片": TypeImage, "title": TypeHeading,
	}
	for token, want := range pairs {
		if got, ok := LookupType(token); !ok || got != want {
			t.Fatalf("LookupType(%q) = %q,%v, want %q", token, got, ok, want)
		}
	}
}
