# Lección 09 — Múltiples Cambios en Paralelo

## OpenSpec soporta cambios en paralelo

Una de las ventajas de separar `specs/` (verdad actual) de `changes/` (propuestas)
es que múltiples cambios pueden estar activos al mismo tiempo.

```
openspec/
└── changes/
    ├── add-output-colors/    ← en progreso (vos)
    ├── add-json-output/      ← en progreso (colega)
    └── add-directory-scan/   ← planificado (pendiente de apply)
```

## Listar cambios activos

```bash
openspec list

# Output:
# NAME                 STATUS    CREATED
# add-output-colors    active    2025-01-16
# add-json-output      active    2025-01-16
# add-directory-scan   active    2025-01-17
```

## Trabajar en un cambio específico

Si tenés múltiples cambios activos y querés continuar uno en particular:

```
/opsx:continue add-output-colors
```

El AI carga el contexto de ese cambio específico y retoma desde donde estaba.

## Gestionar dependencias entre cambios

A veces un cambio depende de otro. OpenSpec no tiene un sistema de dependencias
formal, pero el `proposal.md` es el lugar correcto para documentarlo:

```markdown
# Proposal: add-directory-scan

## Summary
Add support for scanning entire directories and glob patterns.

## Dependencies
**Requires** `basic-cli` to be archived before applying this change.
The directory scanner builds on `internal/scanner.ScanFile`.

## In Scope
- `cryptoscan scan <directory>` — recursively scan all source files
- `cryptoscan scan "src/**/*.py"` — glob pattern support
- Summary line at the end: "Scanned 42 files, found 7 issues"

## Out of Scope
- Parallel scanning (future optimization)
- .gitignore respect (separate change)
```

## El cambio `add-directory-scan` completo

### `proposal.md`

```markdown
# Proposal: add-directory-scan

## Summary
Extend the scan command to accept directories and glob patterns,
recursively scanning all source files.

## Motivation
Users typically want to scan an entire project, not individual files.
This is the most requested feature after the basic CLI.

## In Scope
- Accept a directory path: cryptoscan scan ./src
- Accept a glob pattern: cryptoscan scan "**/*.py"
- Recursively find all source files with known extensions
- Print aggregate results with file path as an extra column
- Summary at end: "X files scanned, Y findings"
- Exit code 1 if any findings, 0 if all clean

## Out of Scope
- .gitignore / .cryptoscanignore support (separate change: add-ignore-file)
- Parallel scanning (separate change: add-parallel-scan)
- Per-file summary (just aggregate)
```

### `specs/directory-scan.md` (delta)

```markdown
# Delta for Directory Scanning

## ADDED

### Requirement: Directory input
The `scan` command MUST accept a directory path as its argument.

#### Scenario: Directory with vulnerable files
- GIVEN a directory containing Python files with MD5 usage
- WHEN `cryptoscan scan <dir>` is run
- THEN it MUST print all findings with an additional FILE column
- AND the FILE column MUST show the relative path from <dir>

#### Scenario: Empty directory
- GIVEN a directory with no source files
- WHEN `cryptoscan scan <dir>` is run
- THEN it MUST print "No source files found" to stderr
- AND it MUST exit with code 0

### Requirement: Summary line
After the findings table, the tool MUST print:
`Scanned N files, found M findings`

## MODIFIED

### Requirement: CLI scan command (extends existing)
The `scan` command MUST now accept either a file path OR a directory path.
The existing file-scanning behavior MUST NOT change.
```

### `tasks.md`

```markdown
# Tasks: add-directory-scan

## Group 1: File discovery
- [ ] 1.1 Create `internal/scanner/discover.go`
- [ ] 1.2 Implement `FindSourceFiles(root string) ([]string, error)`
        — recursively walk, filter by known extensions
- [ ] 1.3 Write tests for FindSourceFiles with testdata/project/ fixture

## Group 2: Multi-file scanning
- [ ] 2.1 Implement `ScanDir(path string) (map[string][]Finding, error)`
        — returns map of filepath → findings
- [ ] 2.2 Write tests: verify correct files found, findings attributed to correct file

## Group 3: CLI updates
- [ ] 3.1 Update `cmd/scan.go` to detect if arg is file or directory
- [ ] 3.2 Add FILE column to table output when scanning directory
- [ ] 3.3 Add summary line: "Scanned N files, found M findings"
- [ ] 3.4 Handle empty directory case
- [ ] 3.5 Update integration tests

## Group 4: Test fixtures
- [ ] 4.1 Create testdata/project/ with multiple files (py, go, js)
```

## Archiving en orden

Si dos cambios tocan los mismos specs, el orden de archive importa.
La regla práctica: **archivar en el orden en que los cambios dependen entre sí**.

```
# Correcto:
archive basic-cli       → primero
archive add-output-colors  → después (depende de basic-cli)

# La fusión de specs preserva ambas contribuciones sin conflictos
# porque cada cambio toca secciones diferentes de scanner.md
```

Si hay conflictos reales en los specs (dos cambios modifican el mismo requisito),
el AI te lo avisa durante el archive y pedís que lo resolvás manualmente.

## El comando `openspec view`

Dashboard interactivo en la terminal:

```bash
openspec view

# Muestra:
# - Cambios activos con su estado
# - Últimos cambios archivados
# - Resumen de specs por módulo
```

## Ejemplo: el estado del proyecto con 3 cambios activos

Ver [`ejemplo/`](./ejemplo/) para ver cómo se ve `openspec/changes/` con
tres cambios en paralelo en distintos estados.
