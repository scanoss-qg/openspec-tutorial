# Design: basic-cli

## Approach

Regex-based pattern matching. Each rule in `internal/rules/` defines one or more
regex patterns per language. The scanner reads the file line-by-line using
`bufio.Scanner` and tests each active pattern against each line.

This approach is simple, fast, and easy to extend without requiring language-specific
AST parsers (deferred to a future change).

## Package Structure

### `internal/rules/rules.go`
```go
package rules

import "regexp"

type Rule struct {
    Algorithm string
    Category  string            // "hashing" | "symmetric" | "asymmetric"
    Severity  string            // "vulnerable" | "deprecated" | "secure"
    Patterns  map[string][]*regexp.Regexp // key: "python" | "go" | "js" | "any"
}

// All returns the full list of detection rules.
func All() []Rule { return all }

var all = []Rule{
    {
        Algorithm: "MD5",
        Category:  "hashing",
        Severity:  "vulnerable",
        Patterns: map[string][]*regexp.Regexp{
            "python": {regexp.MustCompile(`hashlib\.md5\s*\(`), regexp.MustCompile(`MD5\s*\(`)},
            "go":     {regexp.MustCompile(`md5\.New\(\)`), regexp.MustCompile(`md5\.Sum\(`)},
            "js":     {regexp.MustCompile(`createHash\(['"]md5['"]`)},
        },
    },
    // ... más reglas
}
```

### `internal/scanner/scanner.go`
```go
package scanner

type Finding struct {
    Algorithm string
    Line      int
    Snippet   string
    Severity  string
    Category  string
}

// ScanFile scans the file at path and returns all findings.
func ScanFile(path string) ([]Finding, error)

// ScanContent scans raw content with a known language hint.
// Useful for testing without creating temporary files.
func ScanContent(content, language string) []Finding

// detectLanguage returns the language based on file extension.
func detectLanguage(path string) string
```

`ScanFile` se implementa como:
1. Validar que el archivo existe y es legible
2. Detectar lenguaje por extensión
3. Leer línea por línea con `bufio.Scanner`
4. Por cada línea, testear todos los patrones del lenguaje detectado
5. Acumular findings
6. Retornar

### `cmd/scan.go`
```go
var verbose bool

var scanCmd = &cobra.Command{
    Use:   "scan <file>",
    Short: "Scan a source file for cryptographic algorithm usage",
    Args:  cobra.ExactArgs(1),
    RunE:  runScan,
    SilenceUsage: true,
}

func init() {
    scanCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Show matched snippet")
    rootCmd.AddCommand(scanCmd)
}
```

## Output Format

### Sin `--verbose`
```
LINE  ALGORITHM  SEVERITY    CATEGORY
4     MD5        vulnerable  hashing
12    DES        vulnerable  symmetric
```

### Con `--verbose`
```
LINE  ALGORITHM  SEVERITY    CATEGORY   SNIPPET
4     MD5        vulnerable  hashing    return hashlib.md5(password.encode()).hexdigest()
12    DES        vulnerable  symmetric  cipher = DES.new(key, DES.MODE_ECB)
```

Usar `text/tabwriter` con padding de 2 espacios entre columnas.

## Language Detection

| Extension | Language |
|-----------|----------|
| `.py`, `.pyw` | python |
| `.go` | go |
| `.js`, `.mjs`, `.cjs`, `.ts`, `.tsx` | js |
| Otros | `""` (se aplican todos los patrones) |

## Exit Codes

| Código | Situación |
|--------|-----------|
| 0 | Sin hallazgos |
| 1 | Al menos un hallazgo |
| 2 | Error (archivo no encontrado, sin permisos, no escaneable) |

## Alternatives Considered

- **AST parsing**: mayor precisión (no false positives en comentarios), pero requiere
  parsers por lenguaje. Deferred.
- **`os.ReadFile` en lugar de `bufio.Scanner`**: más simple pero carga el archivo entero
  en memoria. `bufio.Scanner` es mejor para archivos grandes.
- **`Finding` en `rules` en lugar de `scanner`**: se decidió mantenerlo en `scanner` para
  no crear dependencias circulares. `rules` solo define `Rule`.
