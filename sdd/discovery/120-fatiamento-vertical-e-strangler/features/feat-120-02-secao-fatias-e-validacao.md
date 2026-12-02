# feat-120-02: seção `Fatias e validação` no plano

**Iniciativa:** 120-fatiamento-vertical-e-strangler
**Origem:** RN-2 e RN-3 de `discovery.md`; DA-4 (sem template de `plan.md`) e DA-7 (proposta em 02/12/2026)
**Status:** proposta revisada; aguarda a leitura do dono (revalida a Aprovação da spec de 23/11, `FLX-01`)
**Tamanho:** P
**Depende de:** nenhuma

## Objetivo

Hoje o passo 7 do `/discovery` (`discovery.md:11`) e o bloco "Produza" do planejamento (`sdd-planejamento/SKILL.md:20`) descrevem o plano como "quebra de baixo para cima". Nenhum dos dois pede piloto, nem diz como validar ou reverter cada parte. Migração de legado não tem orientação. Esta feature acrescenta ao plano a seção `## Fatias e validação`. O mesmo bloco ainda diz que "todas as tasks de uma pasta compartilham uma única branch" (`SKILL.md:22`), contra a ADR-0022, e essa linha é corrigida junto.

## Regras

- **Seção `## Fatias e validação` no `plan.md`:** a fatia piloto, de baixo risco, vai primeiro; diz como cada fatia é validada e como é revertida.
- **Variante Strangler**, só para migração ou substituição de legado: desvia por roteador, gateway ou feature flag o tráfego de uma fatia pequena (um fluxo ou endpoint, não o módulo), valida em produção e repete até aposentar o legado. "Construir o novo inteiro e virar a chave" é proibido.
- **Aponta, não repete (`DUP-01`):** o critério de fatia é citado pelo nome do passo 4 de `split-features.md` (feat-120-01), sem copiar o texto.
- **Uma branch e um PR por feature** no lugar da "única branch" (ADR-0022, `FLX-02`).
- **Curto:** o passo 7 cresce no máximo uma frase; o conjunto de leitura do `/discovery` tem cerca de 1 KB de folga (`budget_test.go:170`).

## Modelo do módulo

**Enxuto** (`ARQ-11`): só texto de skills e `.tmpl`; sem código.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/scaffold/templates/.agents/skills/sdd-concepcao/references/discovery.md.tmpl` | passo 7: plano com `Fatias e validação` |
| `internal/scaffold/templates/.agents/skills/sdd-planejamento/SKILL.md.tmpl` | "Produza": seção, Strangler e uma branch por feature |
| `.agents/skills/sdd-concepcao/references/discovery.md` e `.agents/skills/sdd-planejamento/SKILL.md` | espelhos |
| golden dos dois arquivos | regenerados por `-update` |

## Decisões do projeto aplicadas

- `ARQ-03`: edita-se o `.tmpl` embutido; a cópia em `.agents/` é espelho.
- `DUP-01`: aponta o critério da feat-120-01. `DUP-04`: sem template novo; sem template de `plan.md` (DA-4).
- ADR-0022 e `FLX-02`: uma branch e um PR por feature. `P-24`: SKILL.md de estação até 2048 bytes.
- `COD-05`: pt-BR.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| descrição do plano | `discovery.md:11`, `sdd-planejamento/SKILL.md:20` e `.tmpl` | "quebra de baixo para cima" | estender | mesmo lugar |
| regra de branch | `sdd-planejamento/SKILL.md:22` e `.tmpl` | "única branch", contra ADR-0022 | corrigir | DA-7 |
| critério de fatia | `split-features.md` passo 4 (feat-120-01) | casa única | apontar, não copiar | `DUP-01` |
| cobrança do `plan.md` | `internal/gate/p26_plano.go` (`P-26`) | só exige que o arquivo exista | não mudar | DA-4: sem validação da seção |

## Dependências novas

Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-03`, `ARQ-11`, `DUP-01`, `DUP-04`, `FLX-02`, `COD-05`, `TST-01`. Rules: `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-fluxo-e-portao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
D=.agents/skills/sdd-concepcao/references/discovery.md
P=.agents/skills/sdd-planejamento/SKILL.md
TT=internal/scaffold/templates
go test ./internal/scaffold/ -update && go test ./internal/scaffold/ -count=1
for f in "$D" "$P" "$TT/$D.tmpl" "$TT/$P.tmpl"; do grep -q "Fatias e validação" "$f"; done
grep -qi "strangler" "$P" && grep -qi "roteador" "$P" && grep -qi "piloto" "$P" && grep -qi "revert" "$P"
grep -q "split-features" "$P"
diff "$D" "$TT/$D.tmpl"
test "$(wc -c < "$P")" -le 2048
# negativo: a regra de branch única e a quebra horizontal saem
if grep -n "única branch" "$P" "$TT/$P.tmpl"; then exit 1; fi
if grep -n "quebra ordenada de baixo para cima" "$D" "$TT/$D.tmpl"; then exit 1; fi
go test ./internal/scaffold/ -run 'ContextBudget|Orcamento' -count=1
go test ./internal/harness/... && go build ./... && go vet ./...
! git diff --name-only origin/main | grep -E '^(sdd/memory/constitution\.md|sdd/spec/adr/)|\.go$' | grep -v '/testdata/'
```

**Teste negativo obrigatório (`TST-03`):** os `grep` com `exit 1` falham se "única branch" ou a quebra horizontal sobreviverem; o teste de orçamento falha se o passo 7 estourar o conjunto de leitura do `/discovery`.
