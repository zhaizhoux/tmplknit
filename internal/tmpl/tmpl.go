package tmpl

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// TokenizerConfig models a Hugging Face tokenizer_config.json or standalone .jinja chat template.
type TokenizerConfig struct {
	Source         string  `json:"source"`
	Family         string  `json:"family"` // chatml, llama3, mistral, gemma, deepseek, custom
	BOSToken       string  `json:"bos_token,omitempty"`
	EOSToken       string  `json:"eos_token,omitempty"`
	AddBOSToken    bool    `json:"add_bos_token"`
	ModelMaxLength float64 `json:"model_max_length,omitempty"`
	ChatTemplate   string  `json:"chat_template"`
	IsRawTemplate  bool    `json:"is_raw_template"`
}

// Finding represents one Hugging Face chat_template or tokenizer_config issue (CT001-CT008).
type Finding struct {
	RuleID     string `json:"rule_id"`
	Kind       string `json:"kind"`
	Severity   string `json:"severity"` // HIGH, MEDIUM, LOW
	Scope      string `json:"scope"`
	Detail     string `json:"detail"`
	Suggestion string `json:"suggestion"`
}

// AuditReport aggregates detected template family, capabilities, and CT001-CT008 findings.
type AuditReport struct {
	Config                TokenizerConfig `json:"config"`
	HasGenerationPrompt   bool            `json:"has_generation_prompt"`
	HasSystemRole         bool            `json:"has_system_role"`
	HasToolSupport        bool            `json:"has_tool_support"`
	HasAssistantStopToken bool            `json:"has_assistant_stop_token"`
	HighCount             int             `json:"high_count"`
	MediumCount           int             `json:"medium_count"`
	LowCount              int             `json:"low_count"`
	HealthScore           int             `json:"health_score"`
	Grade                 string          `json:"grade"`
	Findings              []Finding       `json:"findings"`
}

// LoadFile reads a Hugging Face tokenizer_config.json or standalone .jinja chat template.
func LoadFile(path string) (*TokenizerConfig, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return Parse(path, b)
}

func extractTokenString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case map[string]any:
		if c, ok := x["content"].(string); ok {
			return c
		}
	}
	return ""
}

// Parse parses tokenizer_config.json or raw Jinja chat template bytes.
func Parse(source string, raw []byte) (*TokenizerConfig, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return nil, fmt.Errorf("empty template/config %s", source)
	}
	cfg := &TokenizerConfig{Source: source}
	if strings.HasPrefix(trimmed, "{") && !strings.HasPrefix(trimmed, "{%") && !strings.HasPrefix(trimmed, "{{") {
		var m map[string]any
		if err := json.Unmarshal([]byte(trimmed), &m); err != nil {
			return nil, fmt.Errorf("parse json %s: %w", source, err)
		}
		cfg.BOSToken = extractTokenString(m["bos_token"])
		cfg.EOSToken = extractTokenString(m["eos_token"])
		if b, ok := m["add_bos_token"].(bool); ok {
			cfg.AddBOSToken = b
		}
		if ml, ok := m["model_max_length"].(float64); ok {
			cfg.ModelMaxLength = ml
		}
		switch ct := m["chat_template"].(type) {
		case string:
			cfg.ChatTemplate = ct
		case []any:
			// Support Hugging Face multi-template list [{name: "default", template: "..."}]
			for _, item := range ct {
				if im, ok := item.(map[string]any); ok {
					if t, ok := im["template"].(string); ok && t != "" {
						cfg.ChatTemplate = t
						break
					}
				}
			}
		}
	} else {
		cfg.IsRawTemplate = true
		cfg.ChatTemplate = trimmed
	}
	cfg.Family = detectFamily(cfg.ChatTemplate)
	return cfg, nil
}

func detectFamily(t string) string {
	switch {
	case strings.Contains(t, "<|im_start|>") && strings.Contains(t, "<|im_end|>"):
		return "chatml"
	case strings.Contains(t, "<|start_header_id|>") || strings.Contains(t, "<|eot_id|>"):
		return "llama3"
	case strings.Contains(t, "<start_of_turn>") || strings.Contains(t, "<end_of_turn>"):
		return "gemma"
	case strings.Contains(t, "[INST]") && strings.Contains(t, "[/INST]"):
		return "mistral"
	case strings.Contains(t, "<｜Assistant｜>") || strings.Contains(t, "<｜end▁of▁sentence｜>"):
		return "deepseek"
	default:
		return "custom"
	}
}

var (
	reJinjaTag   = regexp.MustCompile(`\{%-?\s*([a-zA-Z_]+)`)
	reOpenBrace  = regexp.MustCompile(`\{\{`)
	reCloseBrace = regexp.MustCompile(`\}\}`)
)

func checkJinjaBalance(t string) (bool, string) {
	ifCount := 0
	forCount := 0
	for _, m := range reJinjaTag.FindAllStringSubmatch(t, -1) {
		kw := m[1]
		switch kw {
		case "if":
			ifCount++
		case "endif":
			ifCount--
			if ifCount < 0 {
				return false, "extra {% endif %} without matching {% if %}"
			}
		case "for":
			forCount++
		case "endfor":
			forCount--
			if forCount < 0 {
				return false, "extra {% endfor %} without matching {% for %}"
			}
		}
	}
	if ifCount != 0 {
		return false, fmt.Sprintf("unclosed {%% if %%} block(s): %d remaining", ifCount)
	}
	if forCount != 0 {
		return false, fmt.Sprintf("unclosed {%% for %%} block(s): %d remaining", forCount)
	}
	opens := len(reOpenBrace.FindAllStringIndex(t, -1))
	closes := len(reCloseBrace.FindAllStringIndex(t, -1))
	if opens != closes {
		return false, fmt.Sprintf("mismatched expression braces: %d '{{' vs %d '}}'", opens, closes)
	}
	return true, ""
}

// Audit inspects a TokenizerConfig against 8 Hugging Face / vLLM chat_template rules (CT001-CT008).
func Audit(cfg *TokenizerConfig) *AuditReport {
	t := cfg.ChatTemplate
	low := strings.ToLower(t)

	rep := &AuditReport{
		Config:              *cfg,
		HasGenerationPrompt: strings.Contains(t, "add_generation_prompt"),
		HasSystemRole:       strings.Contains(low, "system") || strings.Contains(t, "message['role']") || strings.Contains(t, "message.role"),
		HasToolSupport:      strings.Contains(low, "tool_calls") || strings.Contains(low, "'tool'") || strings.Contains(low, `"tool"`) || strings.Contains(low, "tools"),
		HasAssistantStopToken: strings.Contains(t, "eos_token") ||
			strings.Contains(t, "<|eot_id|>") ||
			strings.Contains(t, "<|im_end|>") ||
			strings.Contains(t, "<end_of_turn>") ||
			strings.Contains(t, "</s>") ||
			strings.Contains(t, "<｜end▁of▁sentence｜>"),
	}

	add := func(rule, kind, sev, scope, detail, sug string) {
		rep.Findings = append(rep.Findings, Finding{
			RuleID:     rule,
			Kind:       kind,
			Severity:   sev,
			Scope:      scope,
			Detail:     detail,
			Suggestion: sug,
		})
		switch sev {
		case "HIGH":
			rep.HighCount++
		case "MEDIUM":
			rep.MediumCount++
		case "LOW":
			rep.LowCount++
		}
	}

	if strings.TrimSpace(t) == "" {
		add("CT001", "UNBALANCED_JINJA_TAGS", "HIGH", "chat_template",
			"Missing `chat_template` string in tokenizer_config.json (vLLM/Transformers will reject `/v1/chat/completions`).",
			"Provide an explicit Jinja2 `chat_template` via `tmplknit init --family chatml|llama3`.")
	} else {
		// CT001: Balanced Jinja tags
		if ok, reason := checkJinjaBalance(t); !ok {
			add("CT001", "UNBALANCED_JINJA_TAGS", "HIGH", "jinja_syntax",
				fmt.Sprintf("Malformed Jinja2 template syntax: %s.", reason),
				"Balance every {% if %}/{% endif %}, {% for %}/{% endfor %}, and {{ ... }} expression.")
		}

		// CT002: Double-BOS bug (add_bos_token=true AND template emits bos_token/literal BOS)
		emitsBOS := strings.Contains(t, "bos_token") ||
			(cfg.BOSToken != "" && strings.Contains(t, cfg.BOSToken)) ||
			strings.Contains(t, "<|begin_of_text|>") ||
			strings.Contains(t, "<s>")
		if !cfg.IsRawTemplate && cfg.AddBOSToken && emitsBOS {
			add("CT002", "DOUBLE_BOS_BUG", "HIGH", "bos_token",
				"Both `add_bos_token: true` AND `chat_template` emit BOS token (causes silent double-BOS accuracy degradation in vLLM/TRL).",
				"Set `add_bos_token: false` or remove explicit `{{ bos_token }}` from `chat_template`.")
		}

		// CT003: Missing EOS / turn stop token
		if !rep.HasAssistantStopToken {
			add("CT003", "MISSING_ASSISTANT_EOS", "HIGH", "eos_token",
				"Chat template emits no EOS or end-of-turn stop token (`eos_token`, `<|im_end|>`, `<|eot_id|>`, `</s>`), risking infinite generation loops.",
				"Append `{{ eos_token }}` or your model's native end-of-turn marker after every assistant message.")
		}

		// CT004: Missing add_generation_prompt branch
		if !rep.HasGenerationPrompt {
			add("CT004", "MISSING_GENERATION_PROMPT", "HIGH", "add_generation_prompt",
				"Chat template lacks an `{% if add_generation_prompt %}` block to prime assistant generation.",
				"Add `{%- if add_generation_prompt %}<|im_start|>assistant\\n{%- endif %}` at the end of the template.")
		}

		// CT005: Missing tool-calling / tool role support
		if !rep.HasToolSupport {
			add("CT005", "NO_TOOL_CALL_SUPPORT", "MEDIUM", "tools",
				"Chat template has no `tools` / `tool_calls` / `role == 'tool'` branches (function-calling agents will fail).",
				"Add tool declaration and `tool_calls` / `tool` response rendering blocks.")
		}

		// CT006: Explicit system role handling check (flag if template restricts only user/assistant without system)
		hasExplicitSystem := strings.Contains(low, "'system'") || strings.Contains(low, `"system"`) ||
			strings.Contains(t, "message['role']") || strings.Contains(t, "message.role")
		if !hasExplicitSystem {
			add("CT006", "NO_SYSTEM_ROLE_SUPPORT", "MEDIUM", "system_role",
				"Chat template does not handle `system` role messages.",
				"Handle `message['role'] == 'system'` explicitly (or fold it into the first user turn).")
		}

		// CT008: Missing whitespace trim control ({%- / -%}) on multi-line templates
		if strings.Contains(t, "\n") && strings.Contains(t, "{% ") && !strings.Contains(t, "{%-") && !strings.Contains(t, "-%}") {
			add("CT008", "MISSING_WHITESPACE_TRIM", "LOW", "whitespace_control",
				"Multi-line Jinja template uses `{% ... %}` without `{%-` / `-%}` whitespace trimming (injects stray blank lines into prompts).",
				"Use `{%-` and `-%}` tags to keep rendered special-token boundaries exact.")
		}
	}

	// CT007: Missing or absurd Hugging Face 1e30 model_max_length sentinel
	if !cfg.IsRawTemplate && (cfg.ModelMaxLength <= 0 || cfg.ModelMaxLength > 10_000_000) {
		add("CT007", "ABSURD_MODEL_MAX_LENGTH", "MEDIUM", "model_max_length",
			fmt.Sprintf("`model_max_length` is %.0g (missing or Hugging Face's 1e30 placeholder breaks context-budget tooling).", cfg.ModelMaxLength),
			"Set `model_max_length` to the model's real context window (e.g. 32768 or 131072).")
	}

	score := 100 - rep.HighCount*22 - rep.MediumCount*12 - rep.LowCount*5
	if score < 0 {
		score = 0
	}
	rep.HealthScore = score
	switch {
	case score >= 90:
		rep.Grade = "A"
	case score >= 80:
		rep.Grade = "B"
	case score >= 70:
		rep.Grade = "C"
	case score >= 55:
		rep.Grade = "D"
	default:
		rep.Grade = "F"
	}
	return rep
}

// GenerateReference emits a hardened tokenizer_config.json (chatml or llama3) that passes Audit at 100/100 Grade A.
func GenerateReference(family string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(family)) {
	case "chatml", "qwen", "":
		cfg := map[string]any{
			"bos_token":        "<|im_start|>",
			"eos_token":        "<|im_end|>",
			"add_bos_token":    false,
			"model_max_length": 131072,
			"chat_template": `{%- if tools -%}
<|im_start|>system
You may call these tools: {{ tools | tojson }}<|im_end|>
{%- endif -%}
{%- for message in messages -%}
{%- if message['role'] == 'system' -%}
<|im_start|>system
{{ message['content'] }}<|im_end|>
{%- elif message['role'] == 'tool' -%}
<|im_start|>tool
{{ message['content'] }}<|im_end|>
{%- elif message['role'] == 'assistant' and message.get('tool_calls') -%}
<|im_start|>assistant
{{ message['tool_calls'] | tojson }}<|im_end|>
{%- else -%}
<|im_start|>{{ message['role'] }}
{{ message['content'] }}<|im_end|>
{%- endif -%}
{%- endfor -%}
{%- if add_generation_prompt -%}
<|im_start|>assistant
{%- endif -%}`,
		}
		b, err := json.MarshalIndent(cfg, "", "  ")
		return string(b) + "\n", err

	case "llama3", "llama":
		cfg := map[string]any{
			"bos_token":        "<|begin_of_text|>",
			"eos_token":        "<|eot_id|>",
			"add_bos_token":    false,
			"model_max_length": 131072,
			"chat_template": `{{- bos_token -}}
{%- if tools -%}
<|start_header_id|>system<|end_header_id|>

Available tools: {{ tools | tojson }}<|eot_id|>
{%- endif -%}
{%- for message in messages -%}
{%- if message['role'] == 'tool' -%}
<|start_header_id|>ipython<|end_header_id|>

{{ message['content'] }}<|eot_id|>
{%- else -%}
<|start_header_id|>{{ message['role'] }}<|end_header_id|>

{{ message['content'] }}{%- if message.get('tool_calls') -%}{{ message['tool_calls'] | tojson }}{%- endif -%}<|eot_id|>
{%- endif -%}
{%- endfor -%}
{%- if add_generation_prompt -%}
<|start_header_id|>assistant<|end_header_id|>

{%- endif -%}`,
		}
		b, err := json.MarshalIndent(cfg, "", "  ")
		return string(b) + "\n", err

	default:
		return "", fmt.Errorf("unsupported family %q (use chatml or llama3)", family)
	}
}
