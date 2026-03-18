# Lección 08 — Archive y el Ciclo Completo

## El comando `/opsx:archive`

Una vez que el apply está completo y los tests pasan, cerrás el ciclo:

```
/opsx:archive
```

El AI hace tres cosas:
1. **Fusiona los delta specs** de `changes/basic-cli/specs/` con `openspec/specs/`
2. **Mueve la carpeta** `changes/basic-cli/` a `changes/archive/YYYY-MM-DD-basic-cli/`
3. **Confirma** que `openspec/specs/` refleja el estado actual del sistema

```
AI: Archivando basic-cli...
    ✓ Fusionado openspec/changes/basic-cli/specs/scanner.md
      → openspec/specs/scanner.md (archivo nuevo)
    ✓ Actualizado openspec/specs/project.md con los nuevos paquetes
    ✓ Movido a openspec/changes/archive/2025-01-15-basic-cli/
    Listo. El sistema ahora tiene documentada la feature de scanning.
    ¿Empezamos el próximo cambio?
```

## El resultado: specs que crecen como documentación viva

Después del archive, `openspec/specs/scanner.md` contiene el spec **completo y actual**
(no el delta, sino la versión fusionada):

```markdown
# Scanner

## Requirements

### Requirement: Core scanner interface
The `internal/scanner` package MUST expose a `ScanFile(path string) ([]Finding, error)` function.

#### Scenario: File not found
- GIVEN a path that does not exist on disk
- WHEN `ScanFile` is called with that path
- THEN it MUST return a non-nil error

#### Scenario: Successful scan with MD5 finding
...

### Requirement: Algorithm detection
The scanner MUST detect the following algorithms:
| Algorithm | Category   | Severity   |
...
```

## Por qué el archive importa

### Contexto persistente entre sesiones

En tu próxima sesión de trabajo, el AI lee `openspec/specs/` y sabe exactamente
cómo funciona el sistema. No tenés que re-explicar nada.

```
[nueva sesión de Claude Code]
AI: Leyendo openspec/specs/...
    Veo que CryptoScan tiene scanner básico con soporte para
    Python/Go/JS, 8 algoritmos detectados, CLI con --verbose.
    ¿En qué trabajamos hoy?
```

### Detectar regresiones

Si en el futuro el AI "arregla" algo y rompe un comportamiento existente,
los specs sirven como referencia:

```
Vos: Algo en el último cambio rompió el exit code — ahora siempre
     sale con 0 aunque haya findings.

AI:  Revisando specs/scanner.md...
     El spec dice: "it MUST exit with code 1 when findings are present"
     Buscando qué cambio rompió esto...
```

## El ciclo completo resumido

```
openspec init
    │
    ▼
/opsx:new <nombre>
    │  → Crea openspec/changes/<nombre>/
    │
    ▼
/opsx:ff
    │  → Genera proposal.md, specs/, design.md, tasks.md
    │  → Revisás cada uno antes de continuar
    │
    ▼
[revisión y ajustes] ← podés volver acá las veces que necesites
    │
    ▼
/opsx:apply
    │  → AI implementa tarea por tarea
    │  → Consulta specs ante dudas
    │  → Reporta scope creep
    │
    ▼
[verificación manual: tests, build, QA]
    │
    ▼
/opsx:archive
    │  → Fusiona delta specs → openspec/specs/
    │  → Mueve a changes/archive/
    │
    ▼
[listo para el próximo cambio]
```

## Estado del repositorio después del primer ciclo

```
openspec/
├── AGENTS.md
├── project.md
├── specs/
│   ├── project.md      ← actualizado con los nuevos paquetes
│   └── scanner.md      ← NUEVO — spec completo del scanner
└── changes/
    └── archive/
        └── 2025-01-15-basic-cli/
            ├── proposal.md
            ├── specs/
            │   └── scanner.md  ← delta original (preservado como historial)
            ├── design.md
            └── tasks.md
```

## Ejercicio

Ver [`ejercicios.md`](./ejercicios.md) para practicar el ciclo completo
con el segundo cambio de CryptoScan: `add-output-colors`.
