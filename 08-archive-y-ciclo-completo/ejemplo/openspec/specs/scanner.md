# Scanner

> Spec acumulado después del archive de `basic-cli`.
> Este archivo refleja el estado actual del sistema.

## Requirements

### Requirement: Core scanner interface
The `internal/scanner` package MUST expose a `ScanFile(path string) ([]Finding, error)` function.
The package MUST also expose `ScanContent(content, language string) []Finding` for testing.

#### Scenario: File not found
- GIVEN a path that does not exist on disk
- WHEN `ScanFile` is called with that path
- THEN it MUST return a non-nil error containing the file path

#### Scenario: Successful scan with MD5 finding
- GIVEN a Python file containing `hashlib.md5(password.encode())`
- WHEN `ScanFile` is called on that file
- THEN it MUST return at least one Finding with Algorithm="MD5" and Severity="vulnerable"

#### Scenario: Clean file
- GIVEN a Go file with no cryptographic algorithm usage
- WHEN `ScanFile` is called
- THEN it MUST return an empty slice with no error

#### Scenario: Binary file
- GIVEN a file containing non-UTF8 bytes
- WHEN `ScanFile` is called
- THEN it MUST return an error indicating the file is not scannable

---

### Requirement: Finding structure
Each `Finding` MUST contain:
- `Algorithm` (string) — e.g. `"MD5"`, `"AES-256"`
- `Line` (int, 1-based) — line number of the match
- `Snippet` (string) — trimmed content of the matched line
- `Severity` (string) — one of: `"vulnerable"`, `"deprecated"`, `"secure"`
- `Category` (string) — one of: `"hashing"`, `"symmetric"`, `"asymmetric"`

---

### Requirement: Algorithm detection
The scanner MUST detect the following algorithms:

| Algorithm | Category   | Severity   |
|-----------|------------|------------|
| MD5       | hashing    | vulnerable |
| SHA-1     | hashing    | deprecated |
| SHA-256   | hashing    | secure     |
| SHA-512   | hashing    | secure     |
| AES-128   | symmetric  | deprecated |
| AES-256   | symmetric  | secure     |
| DES       | symmetric  | vulnerable |
| 3DES      | symmetric  | deprecated |
| RSA       | asymmetric | secure     |

Each algorithm MUST have detection patterns for Python and Go.
Each algorithm SHOULD have patterns for JavaScript.

---

### Requirement: CLI scan command
The `cryptoscan scan <file>` command MUST:
- Accept exactly one positional argument (the file path)
- Print findings as a table to stdout: LINE, ALGORITHM, SEVERITY, CATEGORY
- Print errors to stderr
- Exit with code 0 (no findings), 1 (findings present), or 2 (error)

The `--verbose` / `-v` flag MUST add a SNIPPET column to the output table.
