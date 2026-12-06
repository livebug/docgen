package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestAICommandJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"ai", "--json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit = %d, stderr=%s", code, stderr.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["skill"] != "skills/docgen/SKILL.md" || payload["ok"] != true {
		t.Fatalf("payload = %+v", payload)
	}
}

func TestAICommandSkill(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"ai", "--skill"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if !strings.Contains(stdout.String(), "name: docgen") || !strings.Contains(stdout.String(), "placeholdersLeft") {
		t.Fatalf("unexpected skill output: %s", stdout.String())
	}
}
