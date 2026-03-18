# Tasks: basic-cli

## Group 1: Rules database

- [ ] 1.1 Create `internal/rules/` package with `rules.go`
- [ ] 1.2 Define `Rule` struct: `Algorithm`, `Category`, `Severity`, `Patterns map[string][]*regexp.Regexp`
- [ ] 1.3 Implement `All() []Rule` function returning the full rules slice
- [ ] 1.4 Add MD5 patterns for python (`hashlib\.md5\s*\(`, `MD5\s*\(`) and go (`md5\.New\(\)`, `md5\.Sum\(`)
- [ ] 1.5 Add SHA-1 patterns for python and go
- [ ] 1.6 Add SHA-256 and SHA-512 patterns for python and go
- [ ] 1.7 Add AES-128 and AES-256 patterns for python and go
- [ ] 1.8 Add DES and 3DES patterns for python and go
- [ ] 1.9 Add RSA patterns for python and go
- [ ] 1.10 Write `internal/rules/rules_test.go`: verify each rule has ≥1 pattern per language

## Group 2: Test fixtures

- [ ] 2.1 Create `testdata/vulnerable.py` — Python file using MD5 and DES (at specific line numbers)
- [ ] 2.2 Create `testdata/clean.go` — Go file with no cryptographic usage
- [ ] 2.3 Create `testdata/mixed.js` — JS file using SHA-1 and AES-128

## Group 3: Scanner engine

- [ ] 3.1 Create `internal/scanner/` package with `scanner.go`
- [ ] 3.2 Define `Finding` struct: `Algorithm`, `Line`, `Snippet`, `Severity`, `Category`
- [ ] 3.3 Implement `detectLanguage(path string) string` (by file extension)
- [ ] 3.4 Implement `ScanContent(content, language string) []Finding` (core matching logic)
- [ ] 3.5 Implement `ScanFile(path string) ([]Finding, error)` (reads file, calls ScanContent)
- [ ] 3.6 Handle error cases: file not found, permission denied, non-UTF8/binary content
- [ ] 3.7 Write `internal/scanner/scanner_test.go`:
  - Test ScanContent with each testdata/ file's content
  - Test ScanFile with testdata/vulnerable.py — expect MD5 at line 4, DES at line 8
  - Test ScanFile with testdata/clean.go — expect empty findings
  - Test ScanFile with nonexistent path — expect error

## Group 4: CLI command

- [ ] 4.1 Create `cmd/scan.go` with cobra command (`Use: "scan <file>"`, `Args: cobra.ExactArgs(1)`)
- [ ] 4.2 Add `--verbose` / `-v` boolean flag
- [ ] 4.3 Implement `runScan`: call `scanner.ScanFile`, handle error → exit 2
- [ ] 4.4 Implement table output using `text/tabwriter` — columns: LINE, ALGORITHM, SEVERITY, CATEGORY
- [ ] 4.5 Add SNIPPET column to table when `--verbose` is set
- [ ] 4.6 Implement exit codes: no findings → `os.Exit(0)`, findings → `os.Exit(1)`, error → `os.Exit(2)`
- [ ] 4.7 Register `scanCmd` in `cmd/root.go` or `main.go`
- [ ] 4.8 Write integration test `cmd/scan_test.go`:
  - Run `cryptoscan scan testdata/vulnerable.py` — expect exit 1, findings in output
  - Run `cryptoscan scan testdata/clean.go` — expect exit 0, no output
  - Run `cryptoscan scan nonexistent.go` — expect exit 2, error in stderr
