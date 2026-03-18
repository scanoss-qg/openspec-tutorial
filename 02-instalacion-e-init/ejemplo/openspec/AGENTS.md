# OpenSpec Agent Instructions

This project uses **OpenSpec** for spec-driven development (SDD).
Read this file at the start of every session.

## Core Principle
Agree before you build. Do not write implementation code until specs are reviewed and approved.

## Project Context
See `openspec/project.md` for the full project description, tech stack, and key decisions.
See `openspec/specs/` for the current system specifications.

## Workflow

### Starting a new change
```
/opsx:new <change-name>
```
Creates `openspec/changes/<change-name>/` with the initial structure.

### Fast-forward (generate all spec docs)
```
/opsx:ff
```
Generates `proposal.md`, `specs/`, `design.md`, and `tasks.md` for the active change.
Present each document to the user for review before moving to the next.

### Applying a change
```
/opsx:apply
```
Implement the tasks in `tasks.md` one by one. After each task, confirm completion.
Do not deviate from the spec without flagging it first.

### Archiving a change
```
/opsx:archive
```
Merge the change's delta specs into `openspec/specs/` and move the change folder to `openspec/changes/archive/`.

## Spec Format
- Requirements use RFC 2119 keywords: MUST, SHALL, SHOULD, MAY, MUST NOT
- Scenarios use Given/When/Then format
- Delta specs mark changes as ADDED, MODIFIED, or REMOVED

## Important Rules
1. Always read `openspec/specs/` before starting any work
2. Do not implement anything not covered in the current change's specs
3. If you discover scope creep, flag it and create a separate change
4. Keep tasks atomic — each task should be implementable and testable independently
