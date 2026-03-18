# Ejercicios — Lección 08: Archive y Ciclo Completo

## Ejercicio 1 — Segundo ciclo completo: `add-output-colors`

Practicá el ciclo completo con el segundo cambio de CryptoScan.

**Objetivo:** agregar colores al output de la tabla:
- `vulnerable` → rojo
- `deprecated` → amarillo
- `secure` → verde

**Instrucciones:**
1. Iniciá el cambio: `/opsx:new add-output-colors`
2. Revisá y ajustá el proposal antes de seguir
3. Corrí `/opsx:ff` y revisá specs, design y tasks
4. Implementá con `/opsx:apply`
5. Archivá con `/opsx:archive`

**Preguntas guía para el proposal:**
- ¿Qué librería de colores usarías? (fatih/color es popular en Go)
- ¿Solo colorear la columna SEVERITY o también la fila completa?
- ¿Qué pasa cuando el output no es un terminal (pipe a grep)? ¿Desactivar colores?

<details>
<summary>Ver proposal de referencia</summary>

```markdown
# Proposal: add-output-colors

## Summary
Add color coding to the scan output table to improve readability.

## Motivation
The current monochrome output makes it difficult to quickly identify
critical findings. Color coding by severity level would allow users to
scan the results at a glance.

## In Scope
- Color the SEVERITY column: vulnerable=red, deprecated=yellow, secure=green
- Auto-detect if stdout is a TTY; disable colors when piping
- Add --no-color flag to force disable colors

## Out of Scope
- Coloring the entire row (just the severity cell)
- Colors for other columns
- Custom color configuration

## Success Criteria
- Running scan in a terminal shows colored SEVERITY values
- Piping to `grep` or `> file.txt` produces no ANSI escape codes
- `--no-color` flag disables all color output
```

</details>

---

## Ejercicio 2 — Detectar qué está fuera de scope

Dado el siguiente proposal, identificá 3 cosas que están en scope pero
deberían estar explícitamente en "Out of Scope" para evitar scope creep:

```markdown
# Proposal: add-json-output

## Summary
Add JSON output format to CryptoScan.

## In Scope
- --json flag to output findings as JSON
- JSON schema: array of findings with all fields

## Success Criteria
- cryptoscan scan --json file.go prints valid JSON
```

<details>
<summary>Ver respuesta</summary>

Cosas que deberían estar explícitamente en Out of Scope:
1. **JSON Schema validation** — no es necesario para la primera versión
2. **--output flag para elegir entre table/json** — puede venir después
3. **Streaming JSON** (ndjson) — solo JSON completo por ahora
4. **Integración con jq o herramientas externas** — out of scope del tool

</details>

---

## Ejercicio 3 — Specs con RFC 2119

Reescribí los siguientes requisitos usando correctamente MUST/SHOULD/MAY:

```
# Mal escrito:
- El flag --json muestra el output en formato JSON
- Podría ser bueno que el JSON sea pretty-printed por defecto
- Los errores también deberían ir en JSON si está activado el flag
```

<details>
<summary>Ver respuesta</summary>

```markdown
### Requirement: JSON output flag
When `--json` is provided, the tool MUST output findings as a JSON array to stdout.
The JSON MUST be pretty-printed (indented) by default.
The JSON SHOULD include all Finding fields (algorithm, line, snippet, severity, category).
A `--compact` flag MAY be provided to disable pretty-printing.

### Requirement: JSON error format
When `--json` is provided and an error occurs, the tool MUST output the error
as a JSON object to stderr: `{"error": "<message>"}` instead of plain text.
```

</details>
