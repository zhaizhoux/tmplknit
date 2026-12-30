# tmplknit

> **Zero-dependency Hugging Face `tokenizer_config.json` & Jinja2 `chat_template` auditor (`CT001`–`CT008`) — catches the infamous double-BOS bug, missing EOS infinite-loop risks, broken Jinja syntax, missing `add_generation_prompt`, missing tool-call branches, and `1e30` `model_max_length` placeholders before vLLM / SGLang / TRL deployment.**

A single subtle bug in `tokenizer_config.json` (`add_bos_token: true` combined with `{{ bos_token }}` in `chat_template`, or a missing `<|eot_id|>` / `add_generation_prompt` branch) silently drops open-weight LLM accuracy by 5–10% or causes runaway infinite token generation. `tmplknit` audits Hugging Face `tokenizer_config.json` and standalone `.jinja` templates offline in milliseconds, detects chat families (`chatml`, `llama3`, `gemma`, `mistral`, `deepseek`), and generates clean 100/100 reference configs via `tmplknit init`.

---

## Why `tmplknit`?

| Production Serving Footgun | Discovering Late on GPU Workers | `tmplknit` |
|---|---|---|
| Double-BOS (`<|begin_of_text|><|begin_of_text|>`) | Silent accuracy drop across evals & fine-tunes | **`CT002` catches `add_bos_token: true` + template BOS emission** |
| Missing EOS / turn stop marker | Infinite generation until `max_tokens` wall | **`CT003` verifies `eos_token` / `<|im_end|>` / `<|eot_id|>` stop markers** |
| Unclosed `{% if %}` / `{% for %}` or missing `add_generation_prompt` | Runtime `TemplateSyntaxError` or empty replies in vLLM | **`CT001` / `CT004` validate Jinja balance & generation cue statically** |
| Missing `tools` / `tool_calls` or `1e30` `model_max_length` | Crashes tool-calling agents & context-budget scripts | **`CT005` / `CT007` + `tmplknit init --family chatml\|llama3`** |

---

## Quick Start

### Install

```bash
go install github.com/zhaizhoux/tmplknit/cmd/tmplknit@latest
```

### Run Offline Demo

```bash
tmplknit demo
```

Real captured output:

```text
=== 1) Auditing Broken Hugging Face tokenizer_config.json (`tmplknit audit`) ===
tmplknit — Zero-Dep Hugging Face Chat-Template & Tokenizer Config Auditor
=========================================================================
Source       : demo/broken-tokenizer_config.json (family=custom | add_bos=true | max_len=1e+30)
Capabilities : gen_prompt=false | eos_stop=false | system=false | tools=false
Health Score : 0/100 (Grade F) | HIGH=4 MEDIUM=3 LOW=1

Findings
-------------------------------------------------------------------------
  [HIGH  ] CT001 UNBALANCED_JINJA_TAGS      scope=jinja_syntax
          Malformed Jinja2 template syntax: unclosed {% if %} block(s): 1 remaining.
          Fix: Balance every {% if %}/{% endif %}, {% for %}/{% endfor %}, and {{ ... }} expression.
  [HIGH  ] CT002 DOUBLE_BOS_BUG             scope=bos_token
          Both `add_bos_token: true` AND `chat_template` emit BOS token (causes silent double-BOS accuracy degradation in vLLM/TRL).
          Fix: Set `add_bos_token: false` or remove explicit `{{ bos_token }}` from `chat_template`.
  [HIGH  ] CT003 MISSING_ASSISTANT_EOS      scope=eos_token
          Chat template emits no EOS or end-of-turn stop token (`eos_token`, `<|im_end|>`, `<|eot_id|>`, `</s>`), risking infinite generation loops.
          Fix: Append `{{ eos_token }}` or your model's native end-of-turn marker after every assistant message.
  [HIGH  ] CT004 MISSING_GENERATION_PROMPT  scope=add_generation_prompt
          Chat template lacks an `{% if add_generation_prompt %}` block to prime assistant generation.
          Fix: Add `{%- if add_generation_prompt %}<|im_start|>assistant\n{%- endif %}` at the end of the template.
  [MEDIUM] CT005 NO_TOOL_CALL_SUPPORT       scope=tools
          Chat template has no `tools` / `tool_calls` / `role == 'tool'` branches (function-calling agents will fail).
          Fix: Add tool declaration and `tool_calls` / `tool` response rendering blocks.
  [MEDIUM] CT006 NO_SYSTEM_ROLE_SUPPORT     scope=system_role
          Chat template does not handle `system` role messages.
          Fix: Handle `message['role'] == 'system'` explicitly (or fold it into the first user turn).
  [LOW   ] CT008 MISSING_WHITESPACE_TRIM    scope=whitespace_control
          Multi-line Jinja template uses `{% ... %}` without `{%-` / `-%}` whitespace trimming (injects stray blank lines into prompts).
          Fix: Use `{%-` and `-%}` tags to keep rendered special-token boundaries exact.
  [MEDIUM] CT007 ABSURD_MODEL_MAX_LENGTH    scope=model_max_length
          `model_max_length` is 1e+30 (missing or Hugging Face's 1e30 placeholder breaks context-budget tooling).
          Fix: Set `model_max_length` to the model's real context window (e.g. 32768 or 131072).

=== 2) Auditing `tmplknit init --family llama3` Reference Config ===
tmplknit — Zero-Dep Hugging Face Chat-Template & Tokenizer Config Auditor
=========================================================================
Source       : demo/llama3-tokenizer_config.json (family=llama3 | add_bos=false | max_len=1e+05)
Capabilities : gen_prompt=true | eos_stop=true | system=true | tools=true
Health Score : 100/100 (Grade A) | HIGH=0 MEDIUM=0 LOW=0

PASS — Jinja syntax, BOS/EOS handling, generation prompt, tools, and max length are clean.
```

---

## CLI Usage

```bash
# Audit any Hugging Face tokenizer_config.json or standalone .jinja template
tmplknit audit ./model/tokenizer_config.json --fail-on high
tmplknit audit ./chat_template.jinja --format md

# Generate a hardened ChatML or Llama-3 reference tokenizer_config.json (passes 100/100)
tmplknit init --family chatml > tokenizer_config.json
tmplknit init --family llama3 > tokenizer_config.json
```

### Audit Rules (`CT001`–`CT008`)

| Rule ID | Severity | Check |
|---|---|---|
| `CT001` | `HIGH` | Missing `chat_template` or unbalanced Jinja2 `{% if %}` / `{% for %}` / `{{ }}` syntax |
| `CT002` | `HIGH` | Double-BOS bug (`add_bos_token: true` while `chat_template` also emits BOS) |
| `CT003` | `HIGH` | Missing EOS / end-of-turn stop token (infinite generation loop risk) |
| `CT004` | `HIGH` | Missing `add_generation_prompt` branch |
| `CT005` | `MEDIUM` | Missing `tools` / `tool_calls` / `role == 'tool'` branches |
| `CT006` | `MEDIUM` | Missing `system` role handling |
| `CT007` | `MEDIUM` | Missing or `1e30` Hugging Face `model_max_length` sentinel |
| `CT008` | `LOW` | Multi-line template missing `{%-` / `-%}` whitespace trimming |

---

## License

MIT License — see [LICENSE](LICENSE).
