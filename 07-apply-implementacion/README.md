# Lección 07 — Apply: Implementar desde el Spec

## El comando `/opsx:apply`

Con los cuatro artefactos listos y revisados, llegó el momento de implementar:

```
/opsx:apply
```

El AI lee `tasks.md` y ejecuta cada tarea en orden. La diferencia clave con el
"vibe coding" es que el AI tiene un contrato explícito de qué hacer — y qué NO hacer.

## Cómo el AI trabaja durante apply

### Tarea por tarea

El AI implementa una tarea, confirma, y pasa a la siguiente:

```
AI: ✓ 1.1 Creado internal/rules/rules.go con el package y el struct Rule
    ✓ 1.2 Definido Rule struct con campos Algorithm, Category, Severity, Patterns
    → Trabajando en 1.3: Implement All() function...
    ✓ 1.3 Implementado All() retornando el slice de reglas
    → Trabajando en 1.4: MD5 patterns...
```

### Consulta los specs ante dudas

Si surge algo no cubierto en `tasks.md`, el AI consulta `specs/` y `design.md`
antes de tomar una decisión unilateral:

```
AI: La tarea 3.4 menciona "core matching logic" pero no especifica cómo
    manejar patrones que coinciden múltiples veces en la misma línea.
    Según specs/scanner.md, solo se debe reportar una Finding por línea
    por algoritmo. ¿Es correcto?

Vos: Sí, una finding por línea por algoritmo es suficiente.

AI: Entendido. Implementando con deduplicación por (línea, algoritmo)...
```

### Detecta scope creep y lo reporta

```
AI: Notando que para implementar la detección en archivos TypeScript (tarea 1.4)
    necesitaría agregar extensiones .ts y .tsx a detectLanguage. Esto está
    implícito en el scope pero no está en tasks.md.
    ¿Lo agrego a la tarea 3.3 o lo dejo para un cambio separado?

Vos: Agregalo a 3.3, está dentro del scope.
```

## El resultado: código generado desde el spec

Después del apply, el proyecto tiene:

```
cryptoscan/
├── internal/
│   ├── rules/
│   │   ├── rules.go        ← generado por tarea 1.1-1.9
│   │   └── rules_test.go   ← generado por tarea 1.10
│   └── scanner/
│       ├── scanner.go      ← generado por tarea 3.1-3.6
│       └── scanner_test.go ← generado por tarea 3.7
├── cmd/
│   ├── root.go
│   ├── scan.go             ← generado por tarea 4.1-4.7
│   └── scan_test.go        ← generado por tarea 4.8
├── testdata/
│   ├── vulnerable.py       ← generado por tarea 2.1
│   ├── clean.go            ← generado por tarea 2.2
│   └── mixed.js            ← generado por tarea 2.3
└── main.go
```

## Verificar el resultado

Después del apply, verificás que todo funciona:

```bash
go build ./...
go test ./...

# Probar manualmente
go run . scan testdata/vulnerable.py
go run . scan testdata/clean.go
go run . scan --verbose testdata/vulnerable.py
```

Si algo no funciona como debería, podés:

```
# Pedir corrección de una tarea específica
Vos: La tarea 3.7 falló — el test espera MD5 en línea 4 pero el scanner
     retorna línea 5. Revisá la lógica de line counting.

AI:  El problema es que bufio.Scanner inicia el contador en 0.
     Corrigiendo para que Line sea 1-based...
```

## Qué hacer si hay que desviarse del spec

A veces durante el apply descubrís que el spec tiene un error o falta algo.
La regla es: **actualizar el spec antes de actualizar el código**.

```
Vos: Me di cuenta de que el diseño de ScanContent no funciona bien
     para archivos con BOM (Byte Order Mark). Necesitamos manejar eso.

AI:  Voy a actualizar design.md para documentar el manejo de BOM,
     y agregar una tarea 3.4b en tasks.md. ¿Procedo?

Vos: Sí.

AI:  [actualiza design.md y tasks.md]
     Ahora implementando tarea 3.4b: strip BOM if present...
```

## Ejemplo: el código generado para CryptoScan

Ver [`ejemplo/`](./ejemplo/) para ver los archivos Go generados durante
el apply del cambio `basic-cli`.
