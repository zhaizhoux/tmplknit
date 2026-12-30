# tmplknit

> **零依赖 Hugging Face `tokenizer_config.json` 与 Jinja2 `chat_template` 审计器（`CT001`–`CT008`）— 在 vLLM / SGLang / TRL 上线前捕获双 BOS 精度掉点、缺失 EOS 死循环、Jinja 语法未闭合、缺 `add_generation_prompt` 与 `1e30` 上下文占位符。**

开源权重部署与微调中最隐蔽的线上陷阱往往藏在 `tokenizer_config.json` 中。`tmplknit` 离线毫秒级检查 ChatML / Llama-3 / Gemma / Mistral / DeepSeek 对话模板，并内置 `tmplknit init` 一键生成自检 100/100 的参考配置。

## 核心特性

- **8 项模板高危规则（`CT001`–`CT008`）**：覆盖 Jinja 标签闭合、双 BOS 缺陷、EOS 停止符缺失、`add_generation_prompt`、工具调用分支、`system` 角色、`1e30` `model_max_length` 占位值与空白裁剪控制。
- **自动识别主流家族**：支持 `tokenizer_config.json`（含多模板列表）与独立 `.jinja` 文件。
- **一键参考模板生成**：`tmplknit init --family chatml|llama3` 生成即自检 100/100 满分。
- **零外部依赖**：纯 Go 1.22+ 标准库实现，支持 Table / JSON / Markdown 与 `tmplknit demo`。

## 快速开始

```bash
go install github.com/zhaizhoux/tmplknit/cmd/tmplknit@latest

# 运行内置离线演示（缺陷模板 vs Llama-3 满分参考模板）
tmplknit demo

# 审计本地配置或生成 ChatML 参考配置
tmplknit audit examples/tokenizer_config.json --fail-on high
tmplknit init --family chatml > tokenizer_config.json
```

## 开源协议

MIT License，详见 [LICENSE](LICENSE)。
