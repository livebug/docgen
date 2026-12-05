package store

import (
	"os"
	"path/filepath"
	"testing"

	"docgen/internal/docx"
)

func TestStorePersistence(t *testing.T) {
	dir := t.TempDir()
	data, err := os.ReadFile("../../testdata/fixtures/basic.docx")
	if err != nil {
		t.Fatal(err)
	}
	scan, err := docx.AnalyzeBytes(data)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := s.Add("basic.docx", data, scan)
	if err != nil {
		t.Fatal(err)
	}
	if entry.ID == "" || entry.SHA256 == "" {
		t.Fatalf("bad entry: %+v", entry)
	}

	reopened, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	list := reopened.List()
	if len(list) != 1 || list[0].ID != entry.ID {
		t.Fatalf("reload list = %+v", list)
	}
	_, bytes, err := reopened.Get(entry.ID)
	if err != nil || len(bytes) != len(data) {
		t.Fatalf("get: %v len=%d", err, len(bytes))
	}
	if err := reopened.Delete(entry.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "files", entry.File)); !os.IsNotExist(err) {
		t.Fatalf("file not removed")
	}
}
