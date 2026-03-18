# Delta for Scanner

## ADDED

### Requirement: Core scanner interface
The `internal/scanner` package MUST expose a `ScanFile(path string) ([]Finding, error)` function.

#### Scenario: File not found
- GIVEN a path that does not exist on disk
- WHEN `ScanFile` is called with that path
- THEN it MUST return a non-nil error
- AND the error MUST contain the file path in its message

#### Scenario: Successful scan with MD5 finding
- GIVEN a Python file containing `hashlib.md5(password.encode())`
- WHEN `ScanFile` is called on that file
- THEN it MUST return exactly one Finding
- AND the Finding's Algorithm MUST equal `"MD5"`
- AND the Finding's Severity MUST equal `"vulnerable"`
- AND the Finding's Line MUST equal the line number of the match

#### Scenario: Clean file
- GIVEN a Go file with no cryptographic algorithm usage
- WHEN `ScanFile` is called on that file
- THEN it MUST return an empty slice (not nil, not error)

#### Scenario: Empty file
- GIVEN an existing file with no content
- WHEN `ScanFile` is called
- THEN it MUST return an empty slice with no error

#### Scenario: Binary file
- GIVEN a file that is not valid UTF-8 text
- WHEN `ScanFile` is called
- THEN it MUST return an error indicating the file is not scannable

---

### Requirement: Finding structure
Each `Finding` MUST contain the following fields:
- `Algorithm` (string) — name of the detected algorithm (e.g. `"MD5"`, `"AES-256"`)
- `Line` (int) — 1-based line number of the match in the source file
- `Snippet` (string) — the matched line content (trimmed)
- `Severity` (string) — one of: `"vulnerable"`, `"deprecated"`, `"secure"`
- `Category` (string) — one of: `"hashing"`, `"symmetric"`, `"asymmetric"`

---

### Requirement: Algorithm rules
The `internal/rules` package MUST provide detection patterns for:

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

Each rule MUST have patterns for at least Python and Go.
Each rule MAY have patterns for JavaScript.

---

### Requirement: CLI scan command
The `cryptoscan scan <file>` command MUST:

#### Scenario: Findings present
- GIVEN a file with at least one finding
- WHEN `cryptoscan scan <file>` is run
- THEN it MUST print a table to stdout with columns: LINE, ALGORITHM, SEVERITY, CATEGORY
- AND it MUST exit with code 1

#### Scenario: No findings
- GIVEN a file with no findings
- WHEN `cryptoscan scan <file>` is run
- THEN it MUST print nothing to stdout
- AND it MUST exit with code 0

#### Scenario: File does not exist
- GIVEN a path that does not exist
- WHEN `cryptoscan scan <path>` is run
- THEN it MUST print an error message to stderr
- AND it MUST exit with code 2

#### Scenario: --verbose flag
- GIVEN a file with findings
- WHEN `cryptoscan scan --verbose <file>` is run
- THEN each row in the output table MUST also include the SNIPPET column

## MODIFIED
(none — this is the initial implementation)

## REMOVED
(none)
