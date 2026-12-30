package tmpl

import (
	"encoding/json"
	"fmt"
	"strings"
)

// FormatTable renders a crisp terminal chat-template audit summary.
func FormatTable(r *AuditReport) string {
	var b strings.Builder
	c := r.Config
	fmt.Fprintf(&b, "tmplknit — Zero-Dep Hugging Face Chat-Template & Tokenizer Config Auditor\n")
	fmt.Fprintf(&b, "=========================================================================\n")
	fmt.Fprintf(&b, "Source       : %s (family=%s | add_bos=%v | max_len=%.0g)\n",
		c.Source, c.Family, c.AddBOSToken, c.ModelMaxLength)
	fmt.Fprintf(&b, "Capabilities : gen_prompt=%v | eos_stop=%v | system=%v | tools=%v\n",
		r.HasGenerationPrompt, r.HasAssistantStopToken, r.HasSystemRole, r.HasToolSupport)
	fmt.Fprintf(&b, "Health Score : %d/100 (Grade %s) | HIGH=%d MEDIUM=%d LOW=%d\n",
		r.HealthScore, r.Grade, r.HighCount, r.MediumCount, r.LowCount)

	if len(r.Findings) == 0 {
		b.WriteString("\nPASS — Jinja syntax, BOS/EOS handling, generation prompt, tools, and max length are clean.\n")
		return b.String()
	}

	b.WriteString("\nFindings\n-------------------------------------------------------------------------\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "  [%-6s] %-5s %-26s scope=%s\n", f.Severity, f.RuleID, f.Kind, f.Scope)
		fmt.Fprintf(&b, "          %s\n", f.Detail)
		fmt.Fprintf(&b, "          Fix: %s\n", f.Suggestion)
	}
	return b.String()
}

// FormatMarkdown renders a GitHub PR / Model Card Markdown chat-template audit summary.
func FormatMarkdown(r *AuditReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## tmplknit Chat-Template Report — `%s`\n\n", r.Config.Source)
	fmt.Fprintf(&b, "**Health Score:** `%d/100 (Grade %s)` | **Family:** `%s` | **Tools:** `%v` | **Gen Prompt:** `%v`\n\n",
		r.HealthScore, r.Grade, r.Config.Family, r.HasToolSupport, r.HasGenerationPrompt)
	if len(r.Findings) == 0 {
		b.WriteString("> **PASS** — Tokenizer chat template is production-ready.\n")
		return b.String()
	}
	b.WriteString("| Rule | Severity | Scope | Detail |\n|---|---|---|---|\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "| `%s` | **%s** | `%s` | %s |\n", f.RuleID, f.Severity, f.Scope, f.Detail)
	}
	return b.String()
}

// FormatJSON marshals any struct to indented JSON.
func FormatJSON(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
