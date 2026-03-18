# CryptoScan

## What is this?
CLI tool that scans source code files for cryptographic algorithm usage
and reports security vulnerabilities based on current NIST/OWASP standards.

## Tech Stack
- Language: Go 1.22
- CLI framework: cobra (github.com/spf13/cobra)
- Output formatting: tabwriter + fatih/color
- Testing: testify (github.com/stretchr/testify)

## Architecture
```
cryptoscan/
├── cmd/                    # cobra commands (main entry points)
├── internal/
│   ├── scanner/            # detection logic (regex-based)
│   ├── report/             # output formatting
│   └── rules/              # algorithm database and security levels
├── testdata/               # sample files for tests
└── main.go
```

## Key Decisions
- **Detection via regex** (not AST) — simpler to implement and extend
- **Initial language support**: Go, Python, JavaScript
- **Security levels**: secure / deprecated / vulnerable (aligned with NIST SP 800-131A)
- **Exit codes**: 0 = no findings, 1 = findings present, 2 = error
- **Output formats**: table (default), JSON (--json flag)

## Out of Scope (for now)
- IDE plugins
- CI/CD integrations
- Database of historical scans
- Remote scanning (only local files)
