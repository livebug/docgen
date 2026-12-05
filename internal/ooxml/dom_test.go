package ooxml

import (
	"strings"
	"testing"
)

func TestParseRoundTripPreservesPrefixes(t *testing.T) {
	src := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<w:body><w:p w:rsidR="00A1"><w:r><w:t xml:space="preserve"> 你好 &amp; hello </w:t></w:r><w:r><w:br/><w:t/></w:r></w:p><!--c--></w:body>
</w:document>`

	root, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	out, err := root.Encode()
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, want := range []string{
		`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`,
		`xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"`,
		`w:rsidR="00A1"`,
		`xml:space="preserve"`,
		` 你好 &amp; hello `,
		`<w:br/>`,
		`<w:t/>`,
		`<!--c-->`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("encoded XML missing %q:\n%s", want, got)
		}
	}

	root2, err := Parse(out)
	if err != nil {
		t.Fatal(err)
	}
	if root2.TextContent() != root.TextContent() {
		t.Fatalf("text changed: %q != %q", root2.TextContent(), root.TextContent())
	}
}

func TestParseRejectsEmpty(t *testing.T) {
	if _, err := Open(nil); err == nil {
		t.Fatal("Open(nil) should fail")
	}
	if _, err := Open([]byte("not a zip")); err == nil {
		t.Fatal("Open(garbage) should fail")
	}
}

func TestAttrHelpers(t *testing.T) {
	root, err := Parse([]byte(`<w:p xmlns:w="urn:w"><w:pPr><w:pStyle w:val="Heading1"/></w:pPr></w:p>`))
	if err != nil {
		t.Fatal(err)
	}
	p := root.FirstChild("p")
	if p == nil {
		t.Fatal("missing p")
	}
	pPr := p.FirstChild("pPr")
	if pPr == nil {
		t.Fatal("missing pPr")
	}
	style := pPr.FirstChild("pStyle")
	if style == nil {
		t.Fatal("missing pStyle")
	}
	if v, ok := style.Attr("val"); !ok || v != "Heading1" {
		t.Fatalf("val = %q, %v", v, ok)
	}
}
