# feat-104-20c: passo pós-merge na skill, na regra e na documentação

**Iniciativa:** 104-pipeline-em-subagentes
**Origem:** `fix-104-20` (`fixes/fix-104-20-status-merged-na-fila.md`), item 5 do Desenho
**Versão alvo:** 5.3.4-beta
**Status:** implementada (aguarda revisão)
**Tamanho:** P
**Depende de:** feat-104-20a

## Objetivo

O agente passa a fechar o ciclo do merge: depois do `gh pr merge` (ou do aviso do humano de que mesclou), roda `forge queue merged <tasks> --pr <n>` na raiz principal e reconcilia. O `/implementar` reconcilia antes de ler as opções. A regra **Quem executa** registra que esses dois passos o agente executa sem devolver ao humano. `flows.md` e `concepts.md` passam a citar `merged`, `queue.Mesclada` e `queue.Concluida`.

Paralela à feat-104-20b (arquivos diferentes). O texto cita `forge queue reconcile`, que nasce na 20b; o critério daqui só confere o texto, não roda o comando.

## Modelo do módulo

**Enxuto** (`ARQ-11`): só texto canônico (skill, rule e templates do scaffold, com o golden) e documentação de spec. Sem código Go novo além do golden.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `.agents/skills/sdd-build/references/implementar.md` | seção 3, passo 1 (`:27`): `forge queue reconcile` antes de `forge queue opcoes --json`; novo passo depois do merge: `forge queue merged <tasks> --pr <n>` na raiz principal; "bloqueada" = dependência não `merged` |
| `internal/scaffold/templates/.agents/skills/sdd-build/references/implementar.md.tmpl` | mesmo texto |
| `.agents/rules/sdd-fluxo-e-portao.md` | linha **Quem executa** (`:11`): depois do merge, o agente marca `merged` (`forge queue merged`) e reconcilia (`forge queue reconcile`), sem devolver ao humano |
| `internal/scaffold/templates/.agents/rules/sdd-fluxo-e-portao.md.tmpl` | mesmo texto |
| `internal/scaffold/testdata/golden/.agents/skills/sdd-build/references/implementar.md`, `internal/scaffold/testdata/golden/.agents/rules/sdd-fluxo-e-portao.md` | golden regenerado |
| `sdd/spec/flows.md` | §3 (`:66-73`): aresta `approved --> merged: PR mesclado (forge queue merged ou reconcile)`; `merged --> [*]`; "uma task `approved` ou `merged` nunca regride" |
| `sdd/spec/concepts.md` | `:20` (Filas por Estação) e `:39` (Status de Task por Iniciativa): citam `merged`, `queue.Mesclada` (dependência) e `queue.Concluida` (exibição) |

## Decisões do projeto aplicadas

- **fix-104-19 / regra "Quem executa":** o merge e o `gh pr ready` seguem com o humano; marcar `merged` e reconciliar o agente executa sozinho.
- **ADR-0015:** a marcação roda na raiz principal, onde o Líder lê a fila.
- **ADR-0021:** `forge queue opcoes` segue a porta do `/implementar`.
- `DUP-01`: o texto canônico e o template dizem o mesmo; o golden prova. `GOV-01`: a regra muda junto da skill, sem conflito com a Constitution.
- **Fluxos:** "Estados das tasks da fila" (`flows.md` §3) e "Modo chat: pipeline em subagentes" (passo pós-merge).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Passo de opções do `/implementar` | `.agents/skills/sdd-build/references/implementar.md:27` | `forge queue opcoes --json` sem reconciliar | estender | reconcilia antes |
| Regra "Quem executa" | `.agents/rules/sdd-fluxo-e-portao.md:11` | lista o que o agente executa | estender | acrescenta `forge queue merged` e `reconcile` |
| Diagrama de estados | `sdd/spec/flows.md:66-73` | termina em `approved` | estender | aresta para `merged` |
| Teste do texto do handoff | `internal/scaffold/implementar_handoff_test.go` | cobre o handoff | reusar | golden e teste existentes provam a paridade |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`FLX-01`, `FLX-02`, `DUP-01`, `DUP-02`, `ARQ-11`, `COD-04`, `TST-01`, `TST-02`, `GOV-01`.

Rules: `sdd-fluxo-e-portao`, `sdd-reuso-e-duplicacao`, `sdd-arquitetura`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
grep -F 'forge queue merged' .agents/skills/sdd-build/references/implementar.md
grep -F 'forge queue reconcile' .agents/skills/sdd-build/references/implementar.md
grep -F 'forge queue merged' internal/scaffold/templates/.agents/skills/sdd-build/references/implementar.md.tmpl
grep -F 'forge queue reconcile' internal/scaffold/templates/.agents/skills/sdd-build/references/implementar.md.tmpl
grep -F 'forge queue merged' .agents/rules/sdd-fluxo-e-portao.md
grep -F 'forge queue merged' internal/scaffold/templates/.agents/rules/sdd-fluxo-e-portao.md.tmpl
grep -F 'forge queue merged' internal/scaffold/testdata/golden/.agents/rules/sdd-fluxo-e-portao.md
grep -F 'approved --> merged' sdd/spec/flows.md
grep -F 'queue.Mesclada' sdd/spec/concepts.md
# negativo: o diagrama não termina mais em approved
if grep -nF 'approved --> [*]' sdd/spec/flows.md; then exit 1; fi
# negativo: o merge segue com o humano; a regra não manda o agente rodar gh pr merge sozinho
if grep -nE 'agente (roda|executa) .*gh pr merge' .agents/rules/sdd-fluxo-e-portao.md; then exit 1; fi
go test ./internal/scaffold -count=1
go vet ./...
```

**Teste negativo obrigatório (`TST-03`):** o golden de `internal/scaffold` falha se o template e o canônico divergirem; os dois `if grep` acima falham se o diagrama ainda terminar em `approved` ou se a regra passar o merge ao agente.
