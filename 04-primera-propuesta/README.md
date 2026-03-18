# Lección 04 — La Primera Propuesta

## Iniciando el primer cambio

Con el proyecto inicializado, llega el momento de construir la primera feature: la CLI básica
de CryptoScan con el comando `scan`.

En tu asistente de IA escribís:

```
/opsx:new basic-cli
```

El AI crea la carpeta `openspec/changes/basic-cli/` con la estructura inicial y
prepara el `proposal.md`.

## El comando `/opsx:new`

Este comando le indica al AI que:
1. Cree la carpeta `openspec/changes/<nombre>/`
2. Genere un borrador de `proposal.md` basándose en tu descripción
3. Te pida que lo revises antes de continuar

```
Vos: /opsx:new basic-cli
AI:  Creado openspec/changes/basic-cli/
     Generando proposal.md...
     [presenta el borrador]
     ¿Querés modificar algo antes de continuar?
```

## Anatomy de un `proposal.md`

El proposal es el documento más importante del cambio. Responde **por qué** y **qué**.
Es intencionalmente no técnico — el "cómo" va en `design.md`.

```markdown
# Proposal: basic-cli

## Summary
Implement the core CLI structure with the `cryptoscan scan <file>` command.

## Motivation
Users need a way to invoke CryptoScan from the terminal. Without a working
CLI entry point, no other feature can be used.

## In Scope
- `cryptoscan scan <file>` command
- Basic output: list of findings with algorithm, line, severity
- Exit code 1 when findings are present, 0 when clean
- --help flag (automatic via cobra)

## Out of Scope
- Colored output (separate change)
- Directory scanning (separate change)
- JSON output (separate change)
- Config file support (separate change)

## Success Criteria
- `cryptoscan scan testdata/vulnerable.py` prints findings
- `cryptoscan scan testdata/clean.go` exits 0 with no output
- `cryptoscan --help` shows usage
```

## La sección "Out of Scope" es tan importante como "In Scope"

Uno de los mayores valores de OpenSpec es obligarte a escribir explícitamente
qué **no** vas a hacer en este cambio. Esto evita el scope creep del AI.

Sin "Out of Scope", el AI podría "ayudarte" agregando colored output,
soporte para directorios, y un config file — todo en el mismo PR.

Con "Out of Scope" explícito, el AI sabe exactamente hasta dónde llegar.

## Refinando el proposal

Después de que el AI genera el borrador, lo revisás y podés pedir ajustes:

```
Vos: Agregá que el output debe ir a stdout y los errores a stderr.
     Y el scope debería incluir el flag --verbose también.

AI:  Actualizando proposal.md...
     [muestra la versión actualizada]
```

No hay que apurarse en esta etapa. **Los cambios en el proposal son gratis** (solo markdown).
Los cambios después del apply cuestan tiempo de desarrollo.

## El ciclo hasta acá

```
openspec init
     ↓
/opsx:new basic-cli
     ↓
[revisar y ajustar proposal.md]   ← estamos acá
     ↓
/opsx:ff  (lección 05-06)
     ↓
/opsx:apply  (lección 07)
     ↓
/opsx:archive  (lección 08)
```

## Ejemplo: el proposal de CryptoScan

Ver [`ejemplo/openspec/changes/basic-cli/proposal.md`](./ejemplo/openspec/changes/basic-cli/proposal.md)
para el proposal completo que usamos en el tutorial.
