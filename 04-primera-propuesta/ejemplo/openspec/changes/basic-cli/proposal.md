# Proposal: basic-cli

## Summary
Implement the foundational CLI structure for CryptoScan with the primary
`cryptoscan scan <file>` command and core scanning logic.

## Motivation
CryptoScan needs a working entry point. Users need to be able to invoke the tool
from the terminal, pass a source file, and receive a report of cryptographic
algorithm usage. This change lays the groundwork for all future features.

## In Scope
- `cryptoscan scan <file>` command via cobra
- Regex-based detection for the following algorithms:
  - Hashing: MD5, SHA-1, SHA-256, SHA-512
  - Symmetric: AES-128, AES-256, DES, 3DES
  - Asymmetric: RSA
- Language support: Python, Go, JavaScript
- Basic tabular output to stdout (algorithm, line, severity)
- Errors printed to stderr
- Exit code 0 when no findings, exit code 1 when findings exist, exit code 2 on error
- `--verbose` flag to print matched snippet alongside each finding
- `--help` flag (automatic via cobra)
- Unit tests for scanner and rules packages
- Integration test using testdata/ files

## Out of Scope
- Colored or styled output (separate change: `add-output-colors`)
- Directory/glob scanning (separate change: `add-directory-scan`)
- JSON output format (separate change: `add-json-output`)
- Config file support (separate change: `add-config-file`)
- Custom rules (separate change: `add-custom-rules`)
- CI/CD integrations

## Success Criteria
- `cryptoscan scan testdata/vulnerable.py` prints a table with at least one finding
- `cryptoscan scan testdata/clean.go` exits 0 and prints nothing
- `cryptoscan scan nonexistent.go` exits 2 and prints error to stderr
- `go test ./...` passes with >80% coverage on scanner and rules packages

## Impact
- New packages: `internal/scanner/`, `internal/rules/`
- New command: `cmd/scan.go`
- New test fixtures: `testdata/`
- Modifies: `main.go` to register the scan command
