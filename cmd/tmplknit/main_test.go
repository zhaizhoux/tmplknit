package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIDemoInitAndAudit(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"version"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "tmplknit v") {
		t.Fatalf("version failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"--help"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "tmplknit audit") {
		t.Fatalf("help failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"demo"}, &out, &errBuf); code != 0 {
		t.Fatalf("demo failed: code=%d err=%q", code, errBuf.String())
	}
	for _, want := range []string{"CT001", "CT002", "CT003", "CT004", "CT007", "100/100 (Grade A)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("demo missing %q:\n%s", want, out.String())
		}
	}

	// Init ChatML -> write -> audit 100/100 PASS
	out.Reset()
	if code := run([]string{"init", "--family", "chatml"}, &out, &errBuf); code != 0 {
		t.Fatalf("init failed: code=%d err=%q", code, errBuf.String())
	}
	dir := t.TempDir()
	goodP := filepath.Join(dir, "tokenizer_config.json")
	if err := os.WriteFile(goodP, out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := run([]string{"audit", goodP, "--format", "json", "--fail-on", "low"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), `"health_score": 100`) {
		t.Fatalf("expected 100/100 json pass, code=%d out=%s", code, out.String())
	}
	out.Reset()
	if code := run([]string{"check", goodP, "--format", "md", "--fail-on", "none"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "**PASS**") {
		t.Fatalf("expected md pass, code=%d", code)
	}

	// Broken config -> exit 1
	badP := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(badP, []byte(`{"add_bos_token":true,"chat_template":"{{ bos_token }} hi"}`), 0o644)
	out.Reset()
	if code := run([]string{"audit", badP, "--fail-on", "high"}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on broken config, got %d", code)
	}

	// Error codes
	if code := run(nil, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on empty args, got %d", code)
	}
	if code := run([]string{"audit"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on missing path, got %d", code)
	}
	if code := run([]string{"unknown"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on unknown command, got %d", code)
	}
	if code := run([]string{"audit", goodP, "--format", "xml"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on bad format, got %d", code)
	}
	if code := run([]string{"audit", goodP, "--fail-on", "bogus"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on bad fail-on, got %d", code)
	}
	if code := run([]string{"init", "--family", "bogus"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on bad family, got %d", code)
	}
}
