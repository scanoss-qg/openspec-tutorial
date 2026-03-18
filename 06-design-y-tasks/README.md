# Lección 06 — Design y Tasks

Continuando con el `/opsx:ff`, el AI genera `design.md` y `tasks.md`.

## `design.md` — El "cómo técnico"

El design doc responde **cómo** se va a implementar lo que los specs definen.
Es el puente entre los requisitos y el código.

```markdown
# Design: basic-cli

## Approach
Regex-based pattern matching. Each rule defines one or more regex patterns
per language. The scanner iterates line-by-line and tests each pattern.

## Package Structure

### internal/rules/
```go
type Rule struct {
    Algorithm string
    Category  string
    Severity  string
    Patterns  map[string][]*regexp.Regexp // key: language ("python", "go", "js")
}

var Rules []Rule // populated at init time
```

### internal/scanner/
```go
type Finding struct {
    Algorithm string
    Line      int
    Snippet   string
    Severity  string
    Category  string
}

func ScanFile(path string) ([]Finding, error)
func detectLanguage(path string) string  // by extension
```

### cmd/scan.go
```go
var scanCmd = &cobra.Command{
    Use:   "scan <file>",
    Short: "Scan a source file for cryptographic algorithm usage",
    Args:  cobra.ExactArgs(1),
    RunE:  runScan,
}
```

## Output Format (table)
Use `text/tabwriter` for aligned columns.

Without --verbose:
```
LINE  ALGORITHM  SEVERITY    CATEGORY
4     MD5        vulnerable  hashing
12    DES        vulnerable  symmetric
```

With --verbose:
```
LINE  ALGORITHM  SEVERITY    CATEGORY   SNIPPET
4     MD5        vulnerable  hashing    hashlib.md5(password.encode())
```

## Language Detection
By file extension:
- `.py`, `.pyw` → python
- `.go` → go
- `.js`, `.mjs`, `.ts`, `.tsx` → javascript

Unknown extensions → attempt all patterns (slower, may have false positives)

## Error Handling
- File not found → exit 2, stderr: "error: file not found: <path>"
- Permission denied → exit 2, stderr: "error: cannot read file: <path>"
- Binary/non-UTF8 → exit 2, stderr: "error: file is not scannable: <path>"
- No findings → exit 0, no output
- Findings present → exit 1, table to stdout

## Alternatives Considered
- **AST parsing**: more accurate but requires per-language parsers. Deferred.
- **External rules file**: flexible but adds config complexity. Deferred to add-config-file change.
- **bufio.Scanner vs os.ReadFile**: use bufio.Scanner for line-by-line to support large files.
```

## `tasks.md` — El checklist de implementación

Las tasks son el corazón del `/opsx:apply`. Cada tarea debe ser:
- **Atómica** — implementable y testeable por sí sola
- **Específica** — sin ambigüedad sobre qué hay que hacer
- **Ordenada** — las dependencias primero

```markdown
# Tasks: basic-cli

## Group 1: Rules database
- [ ] 1.1 Create `internal/rules/` package with `rules.go`
- [ ] 1.2 Define `Rule` struct with Algorithm, Category, Severity, Patterns fields
- [ ] 1.3 Define `Finding` struct (move here or in scanner — your call, note in design)
- [ ] 1.4 Add MD5 patterns for Python and Go
- [ ] 1.5 Add SHA-1 patterns for Python and Go
- [ ] 1.6 Add SHA-256 and SHA-512 patterns
- [ ] 1.7 Add AES-128, AES-256, DES, 3DES patterns
- [ ] 1.8 Add RSA patterns
- [ ] 1.9 Write unit tests: verify each rule has at least one match per language

## Group 2: Scanner engine
- [ ] 2.1 Create `internal/scanner/` package with `scanner.go`
- [ ] 2.2 Implement `detectLanguage(path string) string`
- [ ] 2.3 Implement `ScanFile(path string) ([]Finding, error)`
- [ ] 2.4 Handle file-not-found, permission-denied, binary-file cases
- [ ] 2.5 Write unit tests for ScanFile using testdata/ files

## Group 3: Test fixtures
- [ ] 3.1 Create `testdata/vulnerable.py` — Python file with MD5 and DES
- [ ] 3.2 Create `testdata/clean.go` — Go file with no cryptographic usage
- [ ] 3.3 Create `testdata/mixed.js` — JS file with SHA-1 and AES

## Group 4: CLI command
- [ ] 4.1 Create `cmd/scan.go` with cobra command definition
- [ ] 4.2 Add --verbose flag
- [ ] 4.3 Implement table output with text/tabwriter (without verbose)
- [ ] 4.4 Implement table output with SNIPPET column (with --verbose)
- [ ] 4.5 Implement exit codes (0, 1, 2)
- [ ] 4.6 Register scan command in main.go
- [ ] 4.7 Write integration test: run binary against testdata/ files
```

## Cómo el AI usa las tasks durante `/opsx:apply`

Cuando corrés `/opsx:apply`, el AI:
1. Lee `tasks.md` y marca cada tarea pendiente
2. Implementa una tarea a la vez
3. Confirma el resultado antes de pasar a la siguiente
4. Si algo no está claro, consulta `specs/` y `design.md` antes de preguntar

Si el AI se desvía del spec (agrega algo no pedido), lo ideal es que lo
marque explícitamente: *"Notando que esto requeriría X, que está fuera de scope.
¿Lo agrego como un nuevo change o lo omito?"*

## Iterando en design y tasks antes de aplicar

Antes de `/opsx:apply` todavía podés ajustar:

```
Vos: En tasks 2.3, el ScanFile debería también aceptar el contenido
     como string para tests más simples. Actualizá design y tasks.

AI:  Actualizando design.md y tasks.md...
```

## Ejemplo completo

Ver [`ejemplo/openspec/changes/basic-cli/`](./ejemplo/openspec/changes/basic-cli/)
para el design.md y tasks.md completos del cambio basic-cli.
