# feat-106-41b: Auto-Skill proposta pelo Go no fim da onda

**Iniciativa:** 106-pr-draft-revisao-e-ci
**Origem:** `fix-106-41` (`fixes/fix-106-41-ciclo-de-aprendizado.md`), seção "B. Auto-Skill proposta pelo Go no fim da onda"
**Versão alvo:** 5.3.4-beta
**Status:** implementada (PR em draft, aguarda Camada B)
**Tamanho:** M
**Depende de:** `feat-106-41a` (assinatura e `licoes.Ocorrencias`)

## Objetivo

A regra de três (`DUP-05`) passa a ser contada pelo Go: cada assinatura vista em 3 ou mais features vira uma skill `proposed`, gerada no fim da onda e no `forge archive`. O parecer também deixa de depender do LLM para o `candidate_skill`. A aprovação continua só com o dono (`forge skills approve`).

## Modelo do módulo

**Completo** (`ARQ-11`). Estende `internal/skills` com o modo de reincidências, que lê as ocorrências por `internal/licoes` (feat-106-41a). O gatilho de fim de onda fica em `internal/queue` (registro que deixa a iniciativa sem item em voo) e em `cmd/forge-sdd/archive.go`. Estado persistente novo: só `assinatura:` no frontmatter da skill proposta.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/skills/reincidencias.go` (novo) | `ProporReincidencias(dir string, dryRun bool) ([]Proposta, error)`, sobre `Propose` (`skills.go:58`) e `upsertIndex` (`:334`) |
| `internal/skills/reincidencias_test.go` (novo) | os testes `TestSkills_Reincidencias*` |
| `cmd/forge-sdd/skills.go` | `propose --reincidencias [--dry-run] [--json]` |
| `internal/queue/registro.go` | depois do registro, se a iniciativa ficou sem `in_progress` nem `review_pending`, roda `ProporReincidencias` e imprime `forge skills approve <slug>`; preenche `candidate_skill` quando uma assinatura do parecer chega a 3 features |
| `internal/pipeline/review.go` | `persistVerdict` (`:283`): mesmo preenchimento de `candidate_skill` |
| `cmd/forge-sdd/archive.go` | `:75` `archiveConcluidas` roda `ProporReincidencias` |
| `.agents/skills/sdd-governanca/references/revisar.md` | o relatório só lista as propostas pendentes; golden correspondente |

### Contrato

- Skill gerada: `.agents/skills/reincidencia-<regra-minúscula>-<padrao>/SKILL.md`, `status: proposed`, `origin: auto-governance`, `assinatura: <regra>/<padrao>`. Descrição "Evita `<padrao>` (`<regra>`), visto em N features". Passos: as `correcao` distintas, com as referências.
- Idempotente: assinatura que já tem skill `proposed` ou `approved` com a mesma `assinatura:` não gera nada.
- `candidate_skill` preenchido pelo Go: `name`, `reason: DUP-05`, `proposed_path`. Um `candidate_skill` vindo do agente é mantido.

## Decisões do projeto aplicadas

- Decisão do dono 3 (2026-12-01): fim de onda é a fila da iniciativa sem item em voo depois de um registro, mais o `forge archive`.
- `ADR-0003`, `GOV-03`: Auto-Skill nasce `proposed`; só o humano aprova. Texto novo vai para `references/` (o `SKILL.md` da Governança está a 2026/2048 bytes).
- `DUP-05`: a terceira repetição é contada por features distintas.
- `ADR-0018`: gravação pela função segura existente (`Propose`).
- `SEG-06`: a Governança não escreve; quem gera a proposta é o CLI.
- Fluxo "Ciclo de Vida de Auto-Skills": ganha gatilho no Go. Fluxo "Estados das tasks da fila": não muda.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Propor skill | `internal/skills/skills.go:58` `Propose`, `:334` `upsertIndex` | recebe nome e passos prontos | estender | o modo de reincidências monta nome e passos e chama `Propose` |
| Contagem por assinatura | `internal/licoes` (feat-106-41a) `Ocorrencias` | features distintas por assinatura | reusar | mesma fonte da lição (`DUP-01`) |
| `candidate_skill` | `internal/harness/parecer.go:80` `CandidateSkill` | só preenchido pelo LLM | reusar | o Go preenche o mesmo tipo |
| Archive | `cmd/forge-sdd/archive.go:75` | arquiva concluídas | estender | segundo gatilho do fim de onda |
| Estado da fila | `internal/queue` (status `in_progress`, `review_pending`) | existe | reusar | decide o fim de onda |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-11`, `DUP-01`, `DUP-02`, `DUP-05`, `DUP-10`, `GOV-03`, `SEG-06`, `COD-03`, `TST-01`, `TST-02`, `TST-03`.

Rules: `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-fluxo-e-portao`, `sdd-seguranca`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/skills -list 'TestSkills_ReincidenciasPropoeNaTerceiraFeature' | grep -F 'TestSkills_ReincidenciasPropoeNaTerceiraFeature'
go test ./internal/skills -list 'TestSkills_ReincidenciasIdempotente' | grep -F 'TestSkills_ReincidenciasIdempotente'
# negativo: 2 features não propõem; a proposta nunca nasce aprovada
go test ./internal/skills -list 'TestSkills_ReincidenciasDuasFeaturesNaoPropoe' | grep -F 'TestSkills_ReincidenciasDuasFeaturesNaoPropoe'
go test ./internal/skills -list 'TestSkills_ReincidenciasNaoAprova' | grep -F 'TestSkills_ReincidenciasNaoAprova'
go test ./internal/skills -list 'TestSkills_Reincidencias' | grep -F 'TestSkills_ReincidenciasNaoAprova'
go test ./internal/skills -run 'TestSkills_Reincidencias' -count=1
go test ./internal/queue -list 'TestRevisar_FimDeOndaRodaPropostas' | grep -F 'TestRevisar_FimDeOndaRodaPropostas'
# negativo: com outro item em in_progress o passo de fim de onda não roda
go test ./internal/queue -list 'TestRevisar_ComItemEmVooNaoRodaPropostas' | grep -F 'TestRevisar_ComItemEmVooNaoRodaPropostas'
go test ./internal/queue -list 'TestRevisar_PreencheCandidateSkillNaTerceiraFeature' | grep -F 'TestRevisar_PreencheCandidateSkillNaTerceiraFeature'
go test ./internal/queue -list 'TestRevisar_CandidateSkillDoAgenteMantido' | grep -F 'TestRevisar_CandidateSkillDoAgenteMantido'
go test ./internal/queue -run 'TestRevisar_FimDeOndaRodaPropostas|TestRevisar_ComItemEmVooNaoRodaPropostas|TestRevisar_PreencheCandidateSkillNaTerceiraFeature|TestRevisar_CandidateSkillDoAgenteMantido' -count=1
go test ./cmd/forge-sdd -list 'TestArchive_RodaPropostasDeReincidencia' | grep -F 'TestArchive_RodaPropostasDeReincidencia'
go test ./cmd/forge-sdd -run 'TestArchive_RodaPropostasDeReincidencia' -count=1
go run ./cmd/forge-sdd skills propose --reincidencias --dry-run --json | python3 -c 'import json,sys; json.load(sys.stdin)'
go test ./internal/scaffold -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestSkills_ReincidenciasDuasFeaturesNaoPropoe` falha se surgir qualquer pasta `reincidencia-*` com a assinatura em 2 features; `TestSkills_ReincidenciasNaoAprova` falha se o status gerado for diferente de `proposed` ou se algum adaptador for sincronizado; `TestRevisar_ComItemEmVooNaoRodaPropostas` falha se a saída listar proposta com outro item `in_progress`.
