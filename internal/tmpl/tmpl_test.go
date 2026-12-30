package tmpl

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditBrokenAndReferenceTemplates(t *testing.T) {
	// 1) Broken tokenizer_config.json triggering CT001-CT008
	broken := `{
		"bos_token": {"content": "<|begin_of_text|>"},
		"eos_token": "<|eot_id|>",
		"add_bos_token": true,
		"model_max_length": 1000000000000000019884624838656,
		"chat_template": "{{ bos_token }}\n{% for m in messages %}\n{% if m['role'] == 'user' %}\nUser: {{ m['content'] }}\n{% endfor %}"
	}`
	cfgBad, err := Parse("broken/tokenizer_config.json", []byte(broken))
	if err != nil {
		t.Fatalf("Parse broken: %v", err)
	}
	repBad := Audit(cfgBad)
	got := map[string]bool{}
	for _, f := range repBad.Findings {
		got[f.RuleID] = true
	}
	for _, want := range []string{"CT001", "CT002", "CT003", "CT004", "CT005", "CT006", "CT007", "CT008"} {
		if !got[want] {
			t.Errorf("expected rule %s to trigger, findings=%+v", want, repBad.Findings)
		}
	}
	if repBad.Grade != "F" {
		t.Errorf("expected Grade F, got %s (%d)", repBad.Grade, repBad.HealthScore)
	}
	if !strings.Contains(FormatTable(repBad), "DOUBLE_BOS_BUG") || !strings.Contains(FormatMarkdown(repBad), "`CT002`") {
		t.Errorf("missing expected output markers")
	}

	// 2) Generated ChatML & Llama3 reference configs pass 100/100 Grade A
	for _, fam := range []string{"chatml", "llama3"} {
		ref, err := GenerateReference(fam)
		if err != nil {
			t.Fatalf("GenerateReference(%s): %v", fam, err)
		}
		cfgGood, err := Parse(fam+"/tokenizer_config.json", []byte(ref))
		if err != nil {
			t.Fatalf("Parse %s: %v", fam, err)
		}
		repGood := Audit(cfgGood)
		if len(repGood.Findings) != 0 || repGood.HealthScore != 100 || repGood.Grade != "A" {
			t.Errorf("family=%s expected 100/100 Grade A, got score=%d findings=%+v", fam, repGood.HealthScore, repGood.Findings)
		}
		if !strings.Contains(FormatTable(repGood), "PASS") || !strings.Contains(FormatMarkdown(repGood), "**PASS**") {
			t.Errorf("expected PASS across renderers for %s", fam)
		}
	}
}

func TestRawTemplateLoadAndErrors(t *testing.T) {
	dir := t.TempDir()
	rawP := filepath.Join(dir, "chat.jinja")
	rawTmpl := "{%- for message in messages -%}<|im_start|>{{ message['role'] }}\n{{ message['content'] }}<|im_end|>{%- endfor -%}{%- if add_generation_prompt -%}<|im_start|>assistant\n{%- endif -%}"
	if err := os.WriteFile(rawP, []byte(rawTmpl), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFile(rawP)
	if err != nil || !cfg.IsRawTemplate || cfg.Family != "chatml" {
		t.Fatalf("LoadFile raw jinja unexpected: %+v err=%v", cfg, err)
	}
	if js, err := FormatJSON(Audit(cfg)); err != nil || !strings.Contains(string(js), `"chatml"`) {
		t.Errorf("FormatJSON error: %v", err)
	}
	if _, err := LoadFile("/nonexistent/tokenizer_config.json"); err == nil {
		t.Error("expected missing file error")
	}
	if _, err := Parse("empty.json", []byte("  ")); err == nil {
		t.Error("expected empty error")
	}
	if _, err := Parse("bad.json", []byte("{bad")); err == nil {
		t.Error("expected invalid json error")
	}
	if _, err := GenerateReference("unknown"); err == nil {
		t.Error("expected unsupported family error")
	}
}
