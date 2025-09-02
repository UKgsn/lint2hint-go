# Lint2Hint (Go)
A tool to convert linter output into human-friendly hints.

## Features
- Parses golangci-lint JSON reports
- Outputs Markdown or JSON hints
- Includes tests + CI

## Run locally
```bash
go run cmd/lint2hint/main.go --input sample.json --format md
```
