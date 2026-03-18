# Lección 02 — Instalación e Inicialización

## Instalación

OpenSpec requiere Node.js 20.19.0 o superior.

```bash
# npm
npm install -g @fission-ai/openspec@latest

# pnpm
pnpm add -g @fission-ai/openspec@latest

# yarn
yarn global add @fission-ai/openspec@latest

# bun
bun add -g @fission-ai/openspec@latest

# verificar instalación
openspec --version
```

## Inicializar un proyecto

Dentro de la carpeta de tu proyecto:

```bash
cd cryptoscan
openspec init
```

Durante el `init`, OpenSpec te pregunta:
1. **¿Qué herramienta AI usás?** — configura los slash commands específicos de cada tool
2. **¿Qué perfil querés?** — `core` (básico) o `expanded` (con comandos adicionales)

```
? Select your AI coding tool:
  ❯ Claude Code
    Cursor
    GitHub Copilot
    Windsurf
    RooCode
    Cline
    Other / Multiple

? Select profile:
  ❯ core     (propose, explore, apply, archive)
    expanded (+ new, continue, ff, verify, sync, bulk-archive, onboard)
```

### Init con flags (para CI o scripting)

```bash
# Configurar herramienta específica
openspec init --tools claude

# Configurar múltiples herramientas
openspec init --tools claude,cursor,github-copilot

# Todas las herramientas soportadas
openspec init --tools all

# Sin configurar tools (solo estructura)
openspec init --tools none

# Con perfil expandido
openspec init --profile expanded
```

## Qué genera `openspec init`

```
openspec/
├── AGENTS.md          ← instrucciones globales para el AI (leído automáticamente)
├── project.md         ← descripción del proyecto (vos lo completás)
└── specs/             ← vacío por ahora, crece con cada archive

.claude/               ← (si seleccionaste Claude Code)
└── commands/
    ├── opsx-new.md
    ├── opsx-ff.md
    ├── opsx-apply.md
    └── opsx-archive.md
```

### El archivo `AGENTS.md`

Este es el archivo más importante. El AI lo lee automáticamente al inicio de cada sesión
y contiene las instrucciones de cómo trabajar con OpenSpec en este proyecto:

```markdown
# OpenSpec Agent Instructions

This project uses OpenSpec for spec-driven development.
Before writing any code, create or update the change spec.

## Workflow
1. For new features: use /opsx:new <change-name>
2. Review and refine the generated specs
3. Use /opsx:apply to implement
4. Use /opsx:archive when complete
...
```

### El archivo `openspec/project.md`

Este archivo lo completás vos. Es el "contexto del proyecto" que el AI leerá en cada sesión:

```markdown
# CryptoScan

## What is this?
CLI tool that scans source code files for cryptographic algorithm usage
and reports security vulnerabilities.

## Tech Stack
- Language: Go 1.22
- CLI framework: cobra
- Output: tabwriter + color (fatih/color)
- Testing: testify

## Architecture
- cmd/ — cobra commands
- internal/scanner/ — detection logic
- internal/report/ — output formatting
- internal/rules/ — algorithm database

## Key Decisions
- Detection via regex patterns (not AST) for simplicity
- Support Go, Python, JavaScript initially
- Exit code 1 if any critical findings
```

## Actualizar tras cambios de tool o perfil

Si cambiás de herramienta AI o querés actualizar los slash commands:

```bash
openspec update
```

Esto regenera los archivos de configuración del AI sin tocar tus specs ni changes.

## Comandos CLI básicos

```bash
openspec list              # listar cambios activos
openspec show <change>     # ver detalles de un cambio
openspec validate <change> # validar formato del spec
openspec view              # dashboard interactivo
```

## Ejemplo: así queda el proyecto después del init

Ver la carpeta [`ejemplo/`](./ejemplo/) para ver cómo queda el proyecto
después de `openspec init` con el proyecto CryptoScan.
