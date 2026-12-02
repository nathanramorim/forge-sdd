---
name: sdd-operacao
description: Estação de Operação: Líder, status, doctor, archive, upgrade e tutorial do forge-sdd.
status: approved
origin: forge-sdd-core
scope: core
---

# Skill: sdd-operacao

Papel: Líder (Orquestrador). Coordena as estações, gerencia os gates humanos e nunca implementa código.

## Qual referência carregar
| Comando ou papel | Arquivo |
|---|---|
| Líder (painel e fechamento) | `references/lider.md` |
| Orquestrador do chat (rota, briefing, menu) | `references/orquestrador.md` |
| `/status` | `references/status.md` |
| `/doctor` | `references/doctor.md` |
| `/limpar-worktrees` | `references/limpar-worktrees.md` |
| `/archive` e Archivist | `references/archive.md` |
| `/upgrade-sdd` e Migrator | `references/upgrade-sdd.md` |
| `/tutorial` | `references/tutorial.md` |
| `/inbox` | `references/inbox.md` |
| `/toca-ai` | `references/toca-ai.md` |
| Pipeline (`up`, `pipeline init`, `bus`) | `references/pipeline.md` |

## Pipeline
Concepção (`sdd-concepcao`) → Aprovação da spec, humana (`FLX-01`) → Planejamento (`sdd-planejamento`) → Build (`sdd-build`) → Governança (`sdd-governanca`, Camadas A, B e C). Fonte do fluxo: `sdd/FLOW.md`.
Cada `sdd-*` é lida em `.agents/skills/<nome>/SKILL.md`, sem a ferramenta Skill.

## Regras do Líder
- Cada estação recebe só as rules e skills da task ativa (`GOV-04`).
- Estado vive na pasta da iniciativa (`status.md`, `queue.json`); nada de índice ou progresso globais.
- Antes de agir, reporte a intenção e pergunte se a atividade deve ir para um subagente.

## Como perguntar ao usuário
`AskUserQuestion` em escolhas/sim-não; ver `sdd/memory/clarify.md`.
