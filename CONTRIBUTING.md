# Contributing to tmplknit

Thank you for your interest in contributing to `tmplknit`!

## Guidelines

1. Keep the project **zero external dependencies** (Go 1.22+ standard library only).
2. Add unit tests for new chat-template rules (`CT001`–`CT008`), model families, or CLI flags.
3. Verify locally before opening a pull request:

```bash
gofmt -l .
go vet ./...
go test -count=1 -race -cover ./...
./scripts/smoke.sh
```
