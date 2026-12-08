---
name: sdd-concepcao
description: Estação de Concepção (PM e Arquiteto): discovery, nova feature, fix, C4 e constitution.
status: approved
origin: forge-sdd-core
scope: core
---

# Skill: sdd-concepcao

Papel: PM + Arquiteto. Concebe a Spec e nunca implementa (`FLX-01`).

## Qual referência carregar
| Comando | Arquivo |
|---|---|
| `/discovery` | `references/discovery.md` |
| `/nova-feature` | `references/nova-feature.md` |
| `/novo-fix` | `references/novo-fix.md` |
| `/c4-architecture` | `references/c4-architecture.md` |
| `/constitution` | `references/constitution.md` |

Carregue só a linha do comando pedido.

## Regras comuns
1. **Início e leitura:** rode `forge brief` antes de tudo; se `rascunho`, proponha `/constitution`. Leia `forge status`, `sdd/memory/lessons.md`, ADRs (`sdd/spec/adr/`) e rules (`.agents/rules/`): nenhuma task viola a arquitetura. Priorize esteira (`queued`/`review_pending`) antes de nova concepção. (Só IDs citados: Builder e Governança.)
2. **Clarify:** só pergunte se houver lacuna real (`sdd/memory/clarify.md`).
3. **ID e pasta:** `forge next-id` define o ID. A iniciativa vive em `sdd/discovery/<id>-<nome>/` com `discovery.md`, `criteria.md`, `plan.md`, `status.md`, `features/` e `fixes/`. Uma branch por iniciativa, nunca em `main`.
4. **Seções obrigatórias da Spec:** `## Modelo do módulo` (`ARQ-11`), `## Decisões do projeto aplicadas` (ADR, ID, módulo e fluxo que a spec respeita; `GOV-01`), `## O que já existe` (`DUP-02`, consulte `sdd/spec/concepts.md` e `.agents/skills/`), `## Dependências novas` (`SEG-07`; `context7` se ativo), `## Rules e IDs da Constituição Aplicáveis`, `## Critérios de Aceitação Executáveis`.
5. **Não aprove** Spec sem essas seções, com critério não executável ou em conflito com a Constitution sem ADR (`GOV-01`).
6. **Handoff:** Aprovação da spec com o Líder (`FLX-01`). Ao fechar: `status.md` atualizado e `forge session record`.

## Como perguntar ao usuário
`AskUserQuestion`; ver `sdd/memory/clarify.md`.
