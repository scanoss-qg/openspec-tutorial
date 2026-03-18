# Lección 01 — ¿Qué es SDD y por qué existe OpenSpec?

## El problema: "vibe coding"

Los asistentes de IA para programación son muy potentes, pero tienen un problema fundamental:
cuando los requisitos viven solo en el historial del chat, el AI se vuelve impredecible.

```
Vos:  "agregá autenticación al proyecto"
AI:   [implementa JWT con Redis, cambia el schema de DB, agrega 3 endpoints nuevos,
       modifica el middleware existente, y de paso "arregla" un bug que no existía]
Vos:  "espera, eso no era lo que pedí..."
```

Este patrón se llama **vibe coding**: prompts vagos → resultados impredecibles → frustraciones.

Los síntomas más comunes son:

- El AI "se olvida" del contexto cuando la ventana de conversación se llena
- Cada sesión nueva requiere re-explicar cómo está el proyecto
- El AI hace cosas que no pediste ("helpfully" agrega features no solicitadas)
- Es difícil revisar qué cambió exactamente y por qué

## La solución: Spec-Driven Development (SDD)

SDD invierte el orden: **primero acordás el spec, después el AI codea**.

```
Flujo SDD:
1. Describís qué querés construir
2. El AI genera documentos de especificación
3. Revisás y corregís los specs (barato — solo markdown)
4. Recién entonces el AI implementa el código
5. Los specs se archivan como documentación viva del sistema
```

La clave es que **los errores de diseño son baratos en markdown** y caros en código.
Atrapar "este enfoque técnico no va a funcionar" en `design.md` es trivial.
Atrapar lo mismo después de 500 líneas de código generado no lo es.

## ¿Qué es OpenSpec?

OpenSpec es un framework open source de SDD para asistentes de IA. Agrega una capa de
especificación liviana que:

- **Persiste el contexto** — los specs viven en el repo, no en el chat
- **Organiza los cambios** — cada feature tiene su propia carpeta con proposal, specs, design y tasks
- **No te ata a ningún AI** — funciona con Claude Code, Cursor, Copilot, Windsurf y 20+ más
- **Es liviano** — 5 minutos de setup, no requiere Python ni configuración compleja

## Los dos espacios de OpenSpec

OpenSpec separa el conocimiento del proyecto en dos zonas:

```
openspec/
├── specs/          ← VERDAD ACTUAL del sistema (crece con cada archive)
│   ├── project.md  ← descripción del proyecto, stack, decisiones arquitectónicas
│   └── ...         ← specs por dominio: auth.md, scanner.md, cli.md, etc.
│
└── changes/        ← CAMBIOS PROPUESTOS (temporales, se archivan)
    ├── add-scanner/        ← cambio activo
    │   ├── proposal.md
    │   ├── specs/
    │   ├── design.md
    │   └── tasks.md
    └── archive/            ← cambios completados (historial)
        └── 2025-01-15-add-scanner/
```

## El ciclo de trabajo

Todo cambio en OpenSpec sigue el mismo ciclo:

```
/opsx:new <nombre>   →   /opsx:ff   →   /opsx:apply   →   /opsx:archive
    ↑                        ↑               ↑                  ↑
Crear carpeta         Generar todos      Implementar        Fusionar specs
del cambio            los docs del       el código          y mover a
                      spec (fast-        siguiendo          archive/
                      forward)           el spec
```

Podés iterar en cualquier paso — OpenSpec no tiene "phase gates" rígidos.

## OpenSpec vs alternativas

| | OpenSpec | Kiro (AWS) | Spec Kit (GitHub) | Sin nada |
|---|---|---|---|---|
| Setup | 5 min | IDE propio | 30 min | 0 |
| Lock-in | Ninguno | IDE + Claude | Ninguno | — |
| Complejidad | Baja | Media | Alta | — |
| Persistencia | ✅ en repo | ✅ en IDE | ✅ en repo | ❌ solo chat |
| Multi-AI | ✅ 20+ | ❌ solo Claude | ✅ | — |

## Nuestro proyecto: CryptoScan CLI

En este tutorial vamos a usar OpenSpec para desarrollar **CryptoScan**, una herramienta CLI
que escanea archivos de código fuente en busca de algoritmos criptográficos vulnerables.

Features que vamos a construir lección a lección:

1. **CLI básica** — comando `cryptoscan scan <file>` (lección 04-07)
2. **Output formateado** — colores, tabla de resultados (lección 08)
3. **Múltiples archivos** — soporte para directorios y glob patterns (lección 09)
4. **Config file** — `.cryptoscan.yaml` para personalizar reglas (lección 10)

En la próxima lección instalamos OpenSpec y lo inicializamos en el proyecto.
