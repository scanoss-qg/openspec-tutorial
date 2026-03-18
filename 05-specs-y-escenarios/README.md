# Lección 05 — Specs y Escenarios

## El comando `/opsx:ff` (fast-forward)

Una vez que el proposal está aprobado, escribís:

```
/opsx:ff
```

El AI genera los tres documentos restantes del cambio: `specs/`, `design.md` y `tasks.md`.
Los presenta de a uno para que los revises antes de continuar.

En esta lección nos enfocamos en el primero: los **specs**.

## ¿Qué son los specs en OpenSpec?

Los specs describen el **comportamiento del sistema**, no los detalles de implementación.
Son la fuente de verdad que el AI consultará durante `/opsx:apply`.

OpenSpec usa dos convenciones tomadas de estándares reales:

### 1. RFC 2119 — Palabras clave de requisitos

| Palabra | Significado |
|---------|-------------|
| `MUST` / `SHALL` | Obligatorio, sin excepción |
| `MUST NOT` / `SHALL NOT` | Prohibido absolutamente |
| `SHOULD` | Recomendado, con razones válidas para no cumplirlo |
| `SHOULD NOT` | No recomendado, pero no prohibido |
| `MAY` | Opcional |

```markdown
### Requirement: File handling
The scanner MUST return an error if the file does not exist.
The scanner MUST NOT modify the input file.
The scanner SHOULD process files up to 10MB; larger files MAY be rejected.
```

### 2. Given/When/Then — Escenarios

Los escenarios hacen los requisitos testables. Cada escenario es un caso de prueba
en lenguaje natural:

```markdown
#### Scenario: Detect MD5 in Python
- GIVEN a Python file containing `hashlib.md5(`
- WHEN the scanner processes the file
- THEN it MUST return a Finding with:
  - Algorithm = "MD5"
  - Severity = "vulnerable"
  - Line = the line number of the match

#### Scenario: Clean file returns no findings
- GIVEN a Python file with no cryptographic imports
- WHEN the scanner processes the file
- THEN it MUST return an empty findings list
- AND the exit code MUST be 0
```

## Delta specs: solo lo que cambia

Los specs dentro de `changes/<nombre>/specs/` son **deltas** — solo documentan
lo que este cambio agrega, modifica o elimina:

```markdown
# Delta for Scanner

## ADDED

### Requirement: Core scanner interface
The scanner package MUST expose a `ScanFile(path string) ([]Finding, error)` function.

#### Scenario: File not found
- GIVEN a path that does not exist on disk
- WHEN ScanFile is called with that path
- THEN it MUST return a non-nil error
- AND the error message MUST contain the path

#### Scenario: Successful scan with findings
- GIVEN a Python file containing `hashlib.md5(password)`
- WHEN ScanFile is called
- THEN it MUST return at least one Finding
- AND the Finding's Algorithm field MUST equal "MD5"

### Requirement: Finding structure
Each Finding MUST contain: Algorithm (string), Line (int), Snippet (string), Severity (string).

## MODIFIED
(none in this change)

## REMOVED
(none in this change)
```

## Cuántos escenarios escribir

No necesitás cubrir todos los casos edge desde el primer cambio.
La regla práctica: **un escenario por comportamiento observable importante**.

- ✅ Happy path (la cosa funciona)
- ✅ Error path más común (archivo no existe, input inválido)
- ✅ Casos límite conocidos (archivo vacío, línea muy larga)
- ❌ No es necesario cubrir cada combinación posible

## Revisando y ajustando los specs

Después de que el AI genera los specs, los revisás:

```
Vos: El escenario de "archivo vacío" debería retornar findings vacíos, no un error.
     Y agregá un escenario para archivos binarios.

AI:  Actualizando specs/scanner.md...
     [muestra cambios]
```

Este es el momento más valioso del ciclo. **Corregir un escenario mal definido
en el spec es trivial. Corregirlo después del apply puede requerir refactoring.**

## Ejemplo: los specs del cambio basic-cli

Ver [`ejemplo/openspec/changes/basic-cli/specs/`](./ejemplo/openspec/changes/basic-cli/specs/)
para los specs completos generados para CryptoScan.
