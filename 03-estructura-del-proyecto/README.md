# Lección 03 — Estructura del Proyecto OpenSpec

## La separación fundamental: specs vs changes

OpenSpec organiza el conocimiento en dos zonas con responsabilidades distintas:

```
openspec/
│
├── specs/              ← VERDAD ACTUAL (lo que el sistema HACE HOY)
│   ├── project.md      ← contexto global, stack, decisiones
│   ├── scanner.md      ← spec del módulo de escaneo
│   ├── cli.md          ← spec de la interfaz de línea de comandos
│   └── report.md       ← spec del sistema de reportes
│
└── changes/            ← CAMBIOS PROPUESTOS (lo que estamos construyendo AHORA)
    │
    ├── add-scanner/            ← cambio activo
    │   ├── proposal.md         ← por qué / qué cambia
    │   ├── specs/              ← delta spec (solo lo que cambia)
    │   │   └── scanner.md
    │   ├── design.md           ← cómo lo vamos a implementar
    │   └── tasks.md            ← checklist de implementación
    │
    ├── add-output-colors/      ← otro cambio activo en paralelo
    │   └── ...
    │
    └── archive/                ← cambios completados (historial)
        ├── 2025-01-10-init-project/
        ├── 2025-01-15-add-scanner/
        └── 2025-01-20-add-output-colors/
```

## `openspec/specs/` — La fuente de verdad

Los archivos en `specs/` describen el sistema **tal como está hoy**. Crecen
incrementalmente con cada `archive`. Al inicio están vacíos (o solo existe `project.md`).

### ¿Para qué sirven?

- El AI los lee al inicio de cada sesión para entender el proyecto
- Evitan que tengas que re-explicar el contexto en cada conversación
- Son la referencia para detectar regresiones ("esto debería funcionar así")

### Formato de un spec

```markdown
# Scanner Module

## Requirements

### Requirement: Detect hashing algorithms
The scanner MUST detect MD5, SHA-1, SHA-256, SHA-512 usage in source files.

#### Scenario: MD5 detection in Python
- GIVEN a Python file containing `hashlib.md5(`
- WHEN the scanner processes the file
- THEN it MUST return a finding with algorithm=MD5, severity=high

### Requirement: Report line numbers
The scanner MUST include line numbers for each finding.
```

## `openspec/changes/` — Los cambios en curso

Cada cambio tiene su propia carpeta con cuatro artefactos:

### `proposal.md` — El "por qué"

```markdown
# Proposal: add-scanner

## Summary
Add the core scanning engine that detects cryptographic algorithms in source files.

## Motivation
Without a scanner, CryptoScan cannot fulfill its primary purpose.

## In Scope
- Regex-based detection for Python, Go, JavaScript
- Support for MD5, SHA-1, AES, RSA detection
- Line number reporting

## Out of Scope
- AST-based detection (future improvement)
- Languages beyond Go/Python/JS
- Custom rule configuration

## Impact
- New package: internal/scanner/
- New package: internal/rules/
- Modifies: cmd/scan.go (adds scanning logic)
```

### `specs/` — El "qué" (delta)

Solo contiene lo que **cambia** respecto al estado actual. Usa marcadores:

```markdown
# Delta for Scanner

## ADDED Requirements

### Requirement: Core scanning
The scanner MUST accept a file path and return a list of findings.

#### Scenario: File not found
- GIVEN a path that does not exist
- WHEN scan is called
- THEN it MUST return an error

## MODIFIED Requirements
(ninguno en este cambio)

## REMOVED Requirements
(ninguno en este cambio)
```

### `design.md` — El "cómo"

```markdown
# Design: add-scanner

## Approach
Regex-based pattern matching against a static rules database.

## Data Structures

### Finding
```go
type Finding struct {
    Algorithm string
    Line      int
    Snippet   string
    Severity  string // "vulnerable" | "deprecated" | "secure"
}
```

## Algorithm Database
Static map in internal/rules/rules.go:
- Key: algorithm name
- Value: []Pattern{regex, language, severity}

## Alternatives Considered
- AST parsing: more accurate but complex, deferred to future
- External rules files: flexible but adds config complexity, deferred
```

### `tasks.md` — El "cuándo"

```markdown
# Tasks: add-scanner

## Group 1: Rules database
- [ ] 1.1 Create internal/rules/ package
- [ ] 1.2 Define Finding and Rule types
- [ ] 1.3 Add patterns for MD5, SHA-1, AES-128, AES-256, RSA

## Group 2: Scanner engine
- [ ] 2.1 Create internal/scanner/ package
- [ ] 2.2 Implement ScanFile(path string) ([]Finding, error)
- [ ] 2.3 Add line number tracking
- [ ] 2.4 Write unit tests for each pattern

## Group 3: Wire up CLI
- [ ] 3.1 Update cmd/scan.go to call scanner
- [ ] 3.2 Print findings to stdout (basic format)
- [ ] 3.3 Write integration test with testdata/
```

## El archivo `archive/`

Una vez completado un cambio, `/opsx:archive`:
1. Fusiona los delta specs de `changes/<nombre>/specs/` con los de `specs/`
2. Mueve toda la carpeta a `changes/archive/<fecha>-<nombre>/`
3. Los specs acumulados en `specs/` son la documentación viva del sistema

## Cuándo crear un spec nuevo vs modificar uno existente

| Situación | Acción |
|-----------|--------|
| Primera feature de un módulo | Crear `specs/<modulo>.md` |
| Ampliar un módulo existente | Modificar `specs/<modulo>.md` con secciones ADDED/MODIFIED |
| Feature transversal | Crear `specs/<nombre>.md` específico |
| Cambio de decisión arquitectónica | Modificar `specs/project.md` |

## Ejemplo del estado del proyecto en esta lección

Ver [`ejemplo/`](./ejemplo/) para ver la estructura completa del proyecto
CryptoScan antes de comenzar el primer cambio.
