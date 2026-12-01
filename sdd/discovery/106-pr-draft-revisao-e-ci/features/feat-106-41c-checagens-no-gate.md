# feat-106-41c: checagens determinísticas no gate (P-27, P-28, P-29) e selo no push forçado

**Iniciativa:** 106-pr-draft-revisao-e-ci
**Origem:** `fix-106-41` (`fixes/fix-106-41-ciclo-de-aprendizado.md`), seção "C. Checagens determinísticas no `forge gate`"
**Versão alvo:** 5.3.4-beta
**Status:** implementada (PR em draft)
**Tamanho:** L
**Depende de:** nenhuma

## Objetivo

Os achados mais repetidos das ondas 5.3.x (corpo do PR fora do template, `### Versão` no `history.md` de uma feature e orçamento estourado depois do rebase) viram checagens do `forge gate`, em vez de texto de lição. O `pr_guard` passa a exigir o selo do CI local no push forçado que vem depois do rebase.

## Modelo do módulo

**Completo** (`ARQ-11`). Três checks novos em `internal/gate`, flag `--base` em `cmd/forge-sdd/gate.go`, diff por `layout.Git` (`internal/layout/scan.go:199`, sem shell, `SEG-03`). Mudam `scripts/pr_guard.py`, `scripts/ci-local.sh`, `.github/workflows/ci.yml` e o passo do Builder antes do `gh pr ready`. Sem estado persistente novo.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/gate/gate.go` | `Options.Base`; P-27 junto do P-20 (`:165`), quando há corpo; P-28 e P-29 só com `Base` |
| `internal/gate/p27_template.go`, `p28_history.go`, `p29_instrucoes.go` (novos) e testes | os checks |
| `cmd/forge-sdd/gate.go` | flag `--base <ref>`; texto do `Long` passa a P-01..P-29 |
| `scripts/pr_guard.py` | `git push` com `--force`, `-f` ou `--force-with-lease` exige o selo do HEAD, como `gh pr ready` (`:385`) |
| `scripts/pr_guard_test.go` | `TestPRGuardPush*` |
| `scripts/ci-local.sh` | roda `forge gate --base origin/main --mode bloqueio` |
| `.github/workflows/ci.yml` | job `ready_for_review` grava o corpo do PR e roda `forge gate --base origin/main --mode bloqueio --pr-body <arquivo>` |
| `.agents/skills/sdd-build/references/implementar.md` | antes do `gh pr ready`: `gh pr view --json body` para arquivo e o mesmo gate; golden correspondente |

### Checks

| Check | Regra | Falha (ou aviso) quando | Passa |
|---|---|---|---|
| **P-27** | `FLX-03` | **aviso nesta primeira versão** (`Passed: true`, evidência `aviso: ...`): algum `## ` do `.github/pull_request_template.md` falta no corpo, aparece fora de ordem, ou uma linha-modelo ficou idêntica (linha do template com `[...]` ou `feat-XX`) | sem template ("sem template"); seções extras; comentário HTML removido |
| **P-28** | `FLX-07` | linha `### ` adicionada no `sdd/releases/history.md` em `merge-base(base, HEAD)..HEAD` que não casa `^### Em preparação para a \d+\.\d+\.\d+(-[a-z0-9.]+)?: .+`, ou que traz `### Versão X.Y.Z` | commit `^release: X.Y.Z` no intervalo com `### Versão` da mesma versão; branch que não toca o `history.md` |
| **P-29** | `DUP-10` | instrução raiz (`CLAUDE.md`, `GEMINI.md`, `OPENAI.md`, `AGENTS.md`, `.github/copilot-instructions.md`) alterada pela branch e, no HEAD, acima de `MaxInstructionBytes` | instrução acima do orçamento que a branch não tocou (segue aviso do P-24) |

Sem `--base`, P-28 e P-29 não rodam nem aparecem. Sem `--pr-body`, o P-27 não roda.

## Decisões do projeto aplicadas

- Decisão do dono 4 (2026-12-01): o P-27 **só avisa** na primeira versão; não reprova o job `ready_for_review`. Virar falha fica para uma versão seguinte, com nova decisão.
- `ADR-0027`: o `pr_guard` segue fail-open sem `scripts/ci-local.sh` ou sem `uv`.
- `FLX-07`: a entrada de feature no `history.md` é `### Em preparação para a ...`; `### Versão` só no commit de release.
- `DUP-10`: P-29 falha só para o que a branch tocou; P-24 continua aviso para o resto (`managed=false`).
- `SEG-03`: `git` por argv explícito (`layout.Git`). O gate continua local: o corpo do PR vem por arquivo, nunca pela rede.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Corpo do PR no gate | `internal/gate/gate.go:32` `PRBodyPath`, `:452` P-20 | flag e leitura do arquivo | reusar | P-27 lê o mesmo corpo |
| Orçamento das instruções raiz | `internal/gate/gate.go:817` `budgetGroups`, P-24 `:873` | aviso para arquivos do projeto | reusar | P-29 mede com o mesmo limite, só para arquivos tocados |
| Git sem shell | `internal/layout/scan.go:199` `layout.Git` | existe | reusar | diff `merge-base..HEAD` |
| Selo do CI local | `scripts/pr_guard.py:385`, `scripts/ci-local.sh` | selo por HEAD no `gh pr ready` | estender | mesmo selo no `git push --force*` |
| Job de CI fora do draft | `.github/workflows/ci.yml:17` `ready_for_review` | existe | estender | passa a rodar o gate com `--base` e `--pr-body` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-11`, `DUP-02`, `DUP-10`, `FLX-03`, `FLX-06`, `FLX-07`, `SEG-01`, `SEG-02`, `COD-03`, `TST-01`, `TST-02`, `TST-03`.

Rules: `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-fluxo-e-portao`, `sdd-seguranca`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/gate -list 'TestP27_CorpoForaDoTemplateAvisa' | grep -F 'TestP27_CorpoForaDoTemplateAvisa'
go test ./internal/gate -list 'TestP27_CorpoConformePassa' | grep -F 'TestP27_CorpoConformePassa'
go test ./internal/gate -list 'TestP27_SemTemplatePassa' | grep -F 'TestP27_SemTemplatePassa'
# negativo: na primeira versão o P-27 não reprova o gate em modo bloqueio
go test ./internal/gate -list 'TestP27_ForaDoTemplateNaoBloqueia' | grep -F 'TestP27_ForaDoTemplateNaoBloqueia'
go test ./internal/gate -list 'TestP28_VersaoEmFeatureReprova' | grep -F 'TestP28_VersaoEmFeatureReprova'
go test ./internal/gate -list 'TestP28_EmPreparacaoPassa' | grep -F 'TestP28_EmPreparacaoPassa'
# negativo: o commit de release com ### Versão da mesma versão passa; sem --base o check não aparece
go test ./internal/gate -list 'TestP28_CommitDeReleaseComVersaoPassa' | grep -F 'TestP28_CommitDeReleaseComVersaoPassa'
go test ./internal/gate -list 'TestP28_SemBaseNaoRoda' | grep -F 'TestP28_SemBaseNaoRoda'
go test ./internal/gate -list 'TestP29_InstrucaoTocadaAcimaReprova' | grep -F 'TestP29_InstrucaoTocadaAcimaReprova'
# negativo: instrução acima do orçamento que a branch não tocou só avisa
go test ./internal/gate -list 'TestP29_InstrucaoNaoTocadaSoAvisa' | grep -F 'TestP29_InstrucaoNaoTocadaSoAvisa'
go test ./internal/gate -list 'TestP27_' | grep -F 'TestP27_ForaDoTemplateNaoBloqueia'
go test ./internal/gate -list 'TestP28_' | grep -F 'TestP28_CommitDeReleaseComVersaoPassa'
go test ./internal/gate -list 'TestP29_' | grep -F 'TestP29_InstrucaoNaoTocadaSoAvisa'
go test ./internal/gate -run 'TestP27_|TestP28_|TestP29_' -count=1
go test ./scripts -list 'TestPRGuardPushForcadoSemSeloBloqueia' | grep -F 'TestPRGuardPushForcadoSemSeloBloqueia'
# negativo: push comum e projeto sem ci-local.sh passam (fail-open, ADR-0027)
go test ./scripts -list 'TestPRGuardPushComumPassa' | grep -F 'TestPRGuardPushComumPassa'
go test ./scripts -list 'TestPRGuardPushForcadoSemCiLocalPassa' | grep -F 'TestPRGuardPushForcadoSemCiLocalPassa'
go test ./scripts -list 'TestPRGuardPush' | grep -F 'TestPRGuardPushForcadoSemSeloBloqueia'
go test ./scripts -run 'TestPRGuardPush' -count=1
grep -F -- '--base' scripts/ci-local.sh
grep -F -- '--pr-body' .github/workflows/ci.yml
go run ./cmd/forge-sdd gate --help | grep -F -- '--base'
go test ./internal/scaffold -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestP27_ForaDoTemplateNaoBloqueia` falha se `HasFailures` for verdadeiro com só o P-27 divergente; `TestP28_CommitDeReleaseComVersaoPassa` falha se o commit `release: 5.3.4-beta` com `### Versão 5.3.4` reprovar; `TestP29_InstrucaoNaoTocadaSoAvisa` falha se uma instrução não tocada reprovar; `TestPRGuardPushComumPassa` falha se `git push` sem força sair com código diferente de 0.
