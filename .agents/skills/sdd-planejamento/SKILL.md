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
- `plan.md` da iniciativa: fatias pelo critério de `split-features`, até 7 tasks por onda, dependências e janelas de paralelismo.
- Seção `## Fatias e validação` no plano: fatia piloto de baixo risco primeiro; como validar e como reverter cada fatia. Em migração de legado, Strangler: roteador, gateway ou flag desvia uma fatia pequena (um fluxo ou endpoint), valida em produção e repete até aposentar o legado; nunca construir o novo inteiro e virar a chave.
- `features/feat-<id>-<nn>-<nome>.md` por task, cada uma com: as cinco seções obrigatórias, rules e IDs aplicáveis (lista exata) e critérios com comandos verificáveis (saída 0).
- Uma branch e um PR por feature (`FLX-02`, ADR-0022).

## Handoff
Devolva plano e tasks ao Líder; o humano aprova a quebra e o enfileiramento (`forge queue enqueue`).

## Como perguntar ao usuário
`AskUserQuestion` em escolhas/sim-não; ver `sdd/memory/clarify.md`.
