package docs

import (
	"strings"
	"testing"
)

func TestCatalogLoadAndOfflineImages(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	list := c.List()
	if len(list) < 15 {
		t.Fatalf("docs = %d, want >= 15", len(list))
	}
	doc, err := c.Get("api")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(doc.HTML, "docgen HTTP API") {
		t.Fatalf("unexpected api doc html")
	}
	if !strings.Contains(doc.Markdown, "# docgen HTTP API") {
		t.Fatalf("markdown missing")
	}

	readme, err := c.Get("readme")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(readme.HTML, "data:image/png;base64,") {
		t.Fatal("README screenshots should be embedded as data URI")
	}
	if strings.Contains(readme.HTML, `src="screenshots/`) || strings.Contains(readme.HTML, `src="../`) {
		t.Fatal("README image must not reference external files")
	}
}
