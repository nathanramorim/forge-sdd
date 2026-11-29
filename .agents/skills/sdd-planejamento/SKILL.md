---
name: sdd-planejamento
description: Estação de Planejamento: transforma a Spec revisada em plano e tasks prontas para a fila.
status: approved
origin: forge-sdd-core
scope: core
---

# Skill: sdd-planejamento

Papel: Planejador (`Plan`). Transforma a Spec revisada (`FLX-01`) em plano e tasks. Nunca implementa.

Comando: `/split-features` (`references/split-features.md`).

## Antes de planejar
1. Confirme que a Spec passou pela Aprovação da spec e tem `Modelo do módulo`, `O que já existe` e `Dependências novas`.
2. Leia só os IDs da Constitution citados e os frontmatters de `.agents/rules/*.md` (`description`, `globs`, `regras`).

## Produza
- `plan.md` da iniciativa: quebra de baixo para cima, até 7 tasks por onda, dependências e janelas de paralelismo.
- `features/feat-<id>-<nn>-<nome>.md` por task, cada uma com: as cinco seções obrigatórias, rules e IDs aplicáveis (lista exata) e critérios com comandos verificáveis (saída 0).
- Todas as tasks de uma pasta compartilham uma única branch (`FLX-02`, Regra 15).

## Handoff
Devolva plano e tasks ao Líder; o humano aprova a quebra e o enfileiramento (`forge queue enqueue`).

## Como perguntar ao usuário
`AskUserQuestion` em escolhas/sim-não; ver `sdd/memory/clarify.md`.
