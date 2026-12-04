package cli

import (
	"bytes"
	"encoding/json"
	"testing"
)

const basicFixture = "../../testdata/fixtures/basic.docx"
const advancedFixture = "../../testdata/fixtures/advanced.docx"

type lintJSON struct {
	OK    bool `json:"ok"`
	Files []struct {
		OK     bool `json:"ok"`
		Result *struct {
			Fields []struct {
				Label string `json:"label"`
				Type  string `json:"type"`
			} `json:"fields"`
			Warnings []struct {
				Code string `json:"code"`
			} `json:"warnings"`
		} `json:"result"`
	} `json:"files"`
}

func TestLintJSON(t *testing.T) {
	var out, errb bytes.Buffer
	code := Run([]string{"lint", "--json", basicFixture}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, errb.String())
	}
	var got lintJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}
	if !got.OK || len(got.Files) != 1 || got.Files[0].Result == nil || len(got.Files[0].Result.Fields) != 5 {
		t.Fatalf("unexpected payload: %s", out.String())
	}
	if got.Files[0].Result.Fields[1].Type != "date" {
		t.Fatalf("日期 type = %q", got.Files[0].Result.Fields[1].Type)
	}
}

func TestLintStrict(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"lint", "--strict", advancedFixture}, &out, &errb); code != exitValidation {
		t.Fatalf("strict exit = %d, want %d", code, exitValidation)
	}
}

func TestLintMissingFile(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"lint", "/no/such/file.docx"}, &out, &errb); code != exitIO {
		t.Fatalf("exit = %d, want %d", code, exitIO)
	}
}

func TestUnknownCommand(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"nope"}, &out, &errb); code != exitUsage {
		t.Fatalf("exit = %d, want %d", code, exitUsage)
	}
}

func TestTypesJSON(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"types", "--json"}, &out, &errb); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	var got struct {
		Types []struct {
			ID string `json:"id"`
		} `json:"types"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Types) != 12 {
		t.Fatalf("types = %d, want 12", len(got.Types))
	}
}
