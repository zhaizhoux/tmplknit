package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/zhaizhoux/tmplknit/internal/tmpl"
)

const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	switch args[0] {
	case "audit", "check":
		return runAudit(args[1:], stdout, stderr)
	case "init", "generate":
		return runInit(args[1:], stdout, stderr)
	case "demo":
		return runDemo(stdout, stderr)
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "tmplknit v%s\n", version)
		return 0
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "tmplknit: unknown subcommand %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `tmplknit — Zero-dep Hugging Face chat_template & tokenizer_config.json auditor

Usage:
  tmplknit audit <tokenizer_config.json|chat.jinja> [--format table|json|md] [--fail-on high|medium|low|none]
  tmplknit init  [--family chatml|llama3]
  tmplknit demo
  tmplknit version
`)
}

func splitFlagsAndPositional(args []string, valueFlags map[string]bool) ([]string, []string) {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && len(a) > 1 {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && valueFlags[a] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else {
			pos = append(pos, a)
		}
	}
	return flags, pos
}

func runAudit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("audit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "table", "output format: table, json, or md")
	failOn := fs.String("fail-on", "high", "exit non-zero threshold: high, medium, low, or none")

	flagArgs, posArgs := splitFlagsAndPositional(args, map[string]bool{
		"--format": true, "-format": true,
		"--fail-on": true, "-fail-on": true,
	})
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	if len(posArgs) == 0 {
		fmt.Fprintln(stderr, "tmplknit: missing tokenizer_config.json or .jinja file path")
		return 2
	}

	cfg, err := tmpl.LoadFile(posArgs[0])
	if err != nil {
		fmt.Fprintf(stderr, "tmplknit: %v\n", err)
		return 2
	}
	rep := tmpl.Audit(cfg)

	switch strings.ToLower(*format) {
	case "table":
		fmt.Fprint(stdout, tmpl.FormatTable(rep))
	case "md", "markdown":
		fmt.Fprint(stdout, tmpl.FormatMarkdown(rep))
	case "json":
		b, err := tmpl.FormatJSON(rep)
		if err != nil {
			fmt.Fprintf(stderr, "tmplknit: marshal json: %v\n", err)
			return 2
		}
		fmt.Fprintln(stdout, string(b))
	default:
		fmt.Fprintf(stderr, "tmplknit: unsupported format %q\n", *format)
		return 2
	}

	switch strings.ToLower(*failOn) {
	case "none":
		return 0
	case "high":
		if rep.HighCount > 0 {
			return 1
		}
	case "medium":
		if rep.HighCount > 0 || rep.MediumCount > 0 {
			return 1
		}
	case "low":
		if len(rep.Findings) > 0 {
			return 1
		}
	default:
		fmt.Fprintf(stderr, "tmplknit: unsupported --fail-on %q\n", *failOn)
		return 2
	}
	return 0
}

func runInit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(stderr)
	family := fs.String("family", "chatml", "template family: chatml or llama3")
	flagArgs, _ := splitFlagsAndPositional(args, map[string]bool{
		"--family": true, "-family": true,
	})
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	out, err := tmpl.GenerateReference(*family)
	if err != nil {
		fmt.Fprintf(stderr, "tmplknit: %v\n", err)
		return 2
	}
	fmt.Fprint(stdout, out)
	return 0
}

func runDemo(stdout, _ io.Writer) int {
	broken := `{
  "bos_token": "<|begin_of_text|>",
  "eos_token": "<|eot_id|>",
  "add_bos_token": true,
  "model_max_length": 1000000000000000019884624838656,
  "chat_template": "{{ bos_token }}\n{% for m in messages %}\n{% if m['role'] == 'user' %}\nUser: {{ m['content'] }}\n{% endfor %}"
}`
	badCfg, _ := tmpl.Parse("demo/broken-tokenizer_config.json", []byte(broken))
	fmt.Fprintln(stdout, "=== 1) Auditing Broken Hugging Face tokenizer_config.json (`tmplknit audit`) ===")
	fmt.Fprintln(stdout, tmpl.FormatTable(tmpl.Audit(badCfg)))

	goodRaw, _ := tmpl.GenerateReference("llama3")
	goodCfg, _ := tmpl.Parse("demo/llama3-tokenizer_config.json", []byte(goodRaw))
	fmt.Fprintln(stdout, "=== 2) Auditing `tmplknit init --family llama3` Reference Config ===")
	fmt.Fprint(stdout, tmpl.FormatTable(tmpl.Audit(goodCfg)))
	return 0
}
