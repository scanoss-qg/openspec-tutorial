# Lección 10 — Patrones Avanzados

## Perfil `expanded`

El perfil `core` tiene 4 comandos. El perfil `expanded` agrega comandos
para flujos más complejos:

```bash
# Cambiar a perfil expanded
openspec config profile expanded
openspec update
```

### Comandos adicionales del perfil expanded

| Comando | Descripción |
|---------|-------------|
| `/opsx:new` | Crear cambio (equivalente a `propose` en core) |
| `/opsx:continue <nombre>` | Retomar un cambio en progreso |
| `/opsx:ff` | Fast-forward: generar todos los docs del spec |
| `/opsx:verify` | Verificar que el código implementado cumple el spec |
| `/opsx:sync` | Sincronizar specs con el estado real del código |
| `/opsx:bulk-archive` | Archivar múltiples cambios a la vez |
| `/opsx:onboard` | Generar specs desde código existente (brownfield) |

---

## Brownfield: incorporar OpenSpec a proyectos existentes

OpenSpec no es solo para proyectos nuevos. Para proyectos ya en producción,
el comando `/opsx:onboard` genera specs desde el código existente:

```
/opsx:onboard
```

El AI analiza el código, genera specs que describen el comportamiento actual,
y los coloca en `openspec/specs/`. A partir de ahí, cada nuevo cambio
sigue el ciclo normal.

### Estrategia incremental para brownfield

No es necesario documentar todo el sistema de una vez. La estrategia recomendada:

```
1. openspec init
2. Completar openspec/project.md con contexto del sistema
3. Solo documentar los módulos que vas a tocar
4. /opsx:onboard internal/auth    ← solo el módulo auth
5. /opsx:new add-2fa               ← cambio que afecta auth
6. Ciclo normal
```

### Ejemplo: onboarding del módulo `internal/auth`

```
Vos: /opsx:onboard internal/auth

AI:  Analizando internal/auth/...
     Encontré: auth.go, tokens.go, middleware.go, auth_test.go
     Generando specs/auth.md con el comportamiento actual...
     [presenta draft]
     ¿Querés ajustar algo antes de guardarlo?
```

El spec generado documenta lo que el código *hace*, no lo que *debería hacer*.
Si hay bugs existentes, van a aparecer en el spec y es una buena oportunidad
para decidir si son features o bugs.

---

## Custom schemas

Por defecto OpenSpec usa su schema estándar (proposal + specs + design + tasks).
Podés personalizarlo para tu dominio:

```bash
openspec config schema
```

### Ejemplo: schema para un equipo de data engineering

```yaml
# openspec/schema.yaml
change:
  artifacts:
    - name: proposal
      description: What we're building and why
    - name: data-contract
      description: Input/output schemas, SLAs, data quality rules
    - name: pipeline-design
      description: DAG structure, dependencies, failure modes
    - name: tasks
      description: Implementation checklist
```

### Ejemplo: schema minimalista para side projects

```yaml
change:
  artifacts:
    - name: proposal
      description: What and why (keep it short)
    - name: tasks
      description: Steps to implement
  # Sin design.md para proyectos simples
```

---

## Integrar OpenSpec con Linear / Jira

OpenSpec funciona bien con herramientas de gestión de tareas vía MCP:

```
Vos: Tengo el ticket LIN-142 "Add 2FA support". Creá un change de OpenSpec
     para ese ticket y sincronizalo con Linear.

AI:  [lee el ticket via Linear MCP]
     /opsx:new add-2fa
     Generando proposal basado en el ticket LIN-142...
     [propone linkear el change al ticket]
```

---

## `/opsx:verify` — Verificación post-apply

Antes de archivar, podés pedirle al AI que verifique que el código cumple el spec:

```
/opsx:verify add-output-colors
```

El AI revisa cada escenario del spec y verifica que el código lo cumple:

```
AI: Verificando add-output-colors contra specs/...

    ✓ Scenario: vulnerable shows red — encontrado en cmd/scan.go:47
    ✓ Scenario: deprecated shows yellow — encontrado en cmd/scan.go:51
    ✓ Scenario: secure shows green — encontrado en cmd/scan.go:55
    ✗ Scenario: no colors when piping — NO encontrado
      El código usa color.NoColor pero no detecta si stdout es TTY.
      Falta: if !isTerminal(os.Stdout) { color.NoColor = true }

    1 escenario no cumplido. ¿Querés que lo corrija antes de archivar?
```

---

## `/opsx:sync` — Sincronizar specs con realidad

Si el código fue modificado fuera de OpenSpec (hotfix, merge de otra rama),
los specs pueden quedar desactualizados:

```
/opsx:sync
```

El AI compara `openspec/specs/` con el código actual y reporta divergencias:

```
AI: Comparando specs con el código...

    ⚠ scanner.md dice que el exit code por error es 2,
      pero cmd/scan.go usa os.Exit(3) en una rama de error nueva.
    ⚠ scanner.md no menciona el flag --timeout que fue agregado
      directamente en cmd/scan.go.

    ¿Querés actualizar los specs para reflejar estos cambios?
```

---

## Buenas prácticas para equipos

### 1. Un cambio por feature/PR

Cada PR de código debería corresponder a un cambio archivado de OpenSpec.
El revisor puede leer el `proposal.md` para entender el contexto sin
revisar el código.

### 2. Specs en code review

Antes de mergear, el team lead puede revisar `openspec/changes/<nombre>/`
para validar el diseño antes de que el código esté escrito.

### 3. `openspec update` en el onboarding

Cuando un nuevo developer se une al equipo:

```bash
git clone repo
openspec update --tools cursor   # configura para su herramienta preferida
```

Los specs en `openspec/specs/` le dan contexto del sistema sin necesidad
de leer todo el código.

### 4. Specs como ADRs (Architecture Decision Records)

`design.md` en el archive sirve como registro histórico de decisiones
arquitectónicas. La sección "Alternatives Considered" es particularmente
valiosa para entender por qué se tomó cierto camino.

---

## Resumen del tutorial

Lo que aprendiste:

| Concepto | Descripción |
|----------|-------------|
| SDD | Especificar antes de codear |
| `openspec init` | Inicializar el framework en un proyecto |
| `openspec/specs/` | Verdad actual del sistema |
| `openspec/changes/` | Cambios propuestos en curso |
| `/opsx:new` | Iniciar un cambio |
| `/opsx:ff` | Generar proposal, specs, design, tasks |
| RFC 2119 | MUST/SHOULD/MAY para requisitos precisos |
| Given/When/Then | Escenarios testables |
| Delta specs | Solo documentar lo que cambia |
| `/opsx:apply` | Implementar desde el spec |
| `/opsx:archive` | Fusionar specs y cerrar el ciclo |
| Brownfield | `/opsx:onboard` para proyectos existentes |
| `/opsx:verify` | Validar que el código cumple el spec |

---

## Próximos pasos

- Repo oficial: [github.com/Fission-AI/OpenSpec](https://github.com/Fission-AI/OpenSpec)
- Documentación: [openspec.pro](https://openspec.pro)
- Discord: [discord.gg/openspec](https://discord.gg/openspec)
