# CryptoScan

## What is this?
CLI tool that scans source code files for cryptographic algorithm usage
and reports security vulnerabilities based on NIST SP 800-131A and OWASP standards.

## Tech Stack
- Language: Go 1.22
- CLI framework: cobra (github.com/spf13/cobra)
- Output formatting: text/tabwriter + fatih/color
- Testing: testify (github.com/stretchr/testify)

## Architecture
```
cryptoscan/
├── cmd/
│   ├── root.go             # cobra root command
│   └── scan.go             # scan subcommand (file + directory)
├── internal/
│   ├── rules/
│   │   ├── rules.go        # Rule struct + All() function
│   │   └── rules_test.go
│   └── scanner/
│       ├── scanner.go      # ScanFile, ScanContent, ScanDir
│       ├── discover.go     # FindSourceFiles (directory walk)
│       └── scanner_test.go
├── testdata/
│   ├── vulnerable.py       # Python with MD5 + DES
│   ├── clean.go            # Go with no crypto
│   ├── mixed.js            # JS with SHA-1 + AES
│   └── project/            # directory fixture for dir scanning tests
└── main.go
```

## Key Decisions
- **Detection via regex** (not AST) — simpler, good enough for current needs
- **Initial language support**: Python, Go, JavaScript
- **Security levels**: vulnerable / deprecated / secure (NIST SP 800-131A aligned)
- **Exit codes**: 0=no findings, 1=findings, 2=error
- **Output formats**: table (default), JSON (--json), colored table (auto TTY detect)
- **Color**: auto-disabled when stdout is not a TTY (no --no-color needed by default)

## Completed Changes (see changes/archive/)
- `2025-01-15-basic-cli` — core scanner + CLI with --verbose
- `2025-01-18-add-output-colors` — colored severity output, TTY detection
- `2025-01-22-add-directory-scan` — recursive directory scanning

## Active Changes
- `add-json-output` — JSON output format with --json flag

## Out of Scope (product decisions)
- IDE plugins
- Remote/URL scanning
- Database of historical scan results
- SaaS version
