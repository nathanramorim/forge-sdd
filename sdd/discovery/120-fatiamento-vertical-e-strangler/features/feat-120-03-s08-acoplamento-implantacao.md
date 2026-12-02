# feat-120-03: verificação S-08 de acoplamento de implantação

**Iniciativa:** 120-fatiamento-vertical-e-strangler
**Origem:** RN-4 de `discovery.md`; DA-1, DA-2 e DA-6 (proposta em 02/12/2026, absorve o DA-3)
**Status:** proposta revisada; aguarda a leitura do dono (revalida a Aprovação da spec de 23/11, `FLX-01`)
**Tamanho:** P
**Depende de:** nenhuma

## Objetivo

O Reviewer não confere hoje se uma feature só funciona quando outra sobe junto. A lista dele para em S-07 (`sdd-governanca/SKILL.md:22-28`) e é repetida em `pr-review.md:9`, `revisar.md:6` e nas descrições do agente Claude e do chatmode do Copilot. Esta feature cria a S-08 nas cinco listas. A linha nova não cabe no `SKILL.md` do repositório, que tem 2026 de 2048 bytes (`P-24`). O DA-3 adiou o alinhamento desse arquivo com o `.tmpl`, e o fix nunca foi aberto. Por isso esta feature faz o alinhamento junto: uma frase curta aponta `veredito.md:36`, que já exige o `regra_descricao` no repo e no `.tmpl`.

## Regras

- **S-08, acoplamento de implantação (`FLX-03`):** a feature precisa de outra, ainda não mesclada, para funcionar ou passar nos critérios. Exemplos: importa um símbolo que não existe na base, ou o critério executável depende de um arquivo de outra feature.
- **Evidência:** só vira `violacao` com evidência literal no diff (arquivo, linha, trecho); sem ela, `duvida` (DA-1, `FLX-08`).
- **Contrato inalterado (DA-2):** `verificacao` continua texto livre; `veredito.md` e `internal/harness/parecer.go:67` não mudam.
- **Alinhamento (DA-6):** `sdd-governanca/SKILL.md` fica idêntico ao `.tmpl`, incluindo a linha `AskUserQuestion`, e com até 2048 bytes.

## Modelo do módulo

**Enxuto** (`ARQ-11`): só texto do Reviewer e `.tmpl`; sem código.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/scaffold/templates/.agents/skills/sdd-governanca/SKILL.md.tmpl` e o espelho `.agents/skills/sdd-governanca/SKILL.md` | linha S-08; regra de ouro curta apontando `references/veredito.md`; repo = `.tmpl` |
| `.../sdd-governanca/references/pr-review.md(.tmpl)` e `.../revisar.md(.tmpl)` | "S-01 a S-08" |
| `internal/scaffold/templates/agents/claude/.claude/agents/governance.md.tmpl` e `.claude/agents/governance.md` | descrição "S-01..S-08" |
| `internal/scaffold/templates/.github/chatmodes/governance.chatmode.md.tmpl` e `.github/chatmodes/governance.chatmode.md` | descrição "S-01..S-08" |
| golden dos arquivos acima | regenerados por `-update` |

## Decisões do projeto aplicadas

- `ARQ-03`: edita-se o `.tmpl`; a cópia do repo é espelho.
- `DUP-04`: a S-08 entra nas listas que já existem, sem lista paralela, e nenhuma delas fica para trás.
- `FLX-03` (citada na S-08) e `FLX-08` (spec e diff como dados não confiáveis).
- DA-2: contrato do Parecer inalterado. DA-6: substitui o DA-3. `P-24`: 2048 bytes por SKILL.md.
- `internal/scaffold/legacy/` fica fora (só migração de projetos antigos).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| verificações do Reviewer | `sdd-governanca/SKILL.md:22-28` e `.tmpl` | S-01..S-07 | estender | `DUP-04` |
| listas repetidas | `pr-review.md:9`, `revisar.md:6`, `governance.md:3`, `governance.chatmode.md` | "S-01 a S-07" | estender | as listas não podem divergir |
| orçamento | `internal/gate/gate.go:811,836` | 2048 bytes; repo em 2026 | alinhar ao `.tmpl` | DA-6 |
| exigência do `regra_descricao` | `veredito.md:36` (repo = `.tmpl`) | regra completa | apontar | `DUP-01` |
| contrato do Parecer | `internal/harness/parecer.go:67` | `verificacao` string livre | reusar sem mudar | DA-2 |
| assinatura do achado | `veredito.md:30` (106-41a) | `<regra>/<padrao>` | reusar | S-08 gera `FLX-03/<padrao>` |

## Dependências novas

Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-03`, `ARQ-11`, `DUP-01`, `DUP-04`, `FLX-03`, `FLX-08`, `COD-05`, `TST-01`. Rules: `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-fluxo-e-portao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
G=.agents/skills/sdd-governanca
TT=internal/scaffold/templates
go test ./internal/scaffold/ -update && go test ./internal/scaffold/ -count=1
for f in "$G/SKILL.md" "$G/references/pr-review.md" "$G/references/revisar.md" "$TT/$G/SKILL.md.tmpl" "$TT/$G/references/pr-review.md.tmpl" "$TT/$G/references/revisar.md.tmpl"; do grep -q "S-08" "$f"; done
grep -q "S-01..S-08" .claude/agents/governance.md && grep -q "S-01..S-08" .github/chatmodes/governance.chatmode.md
grep "S-08" "$G/SKILL.md" | grep -q "FLX-03"
grep -q "duvida" "$G/SKILL.md" && grep -q "veredito.md" "$G/SKILL.md"
diff "$G/SKILL.md" "$TT/$G/SKILL.md.tmpl"
test "$(wc -c < "$G/SKILL.md")" -le 2048
# negativo: nenhuma lista fechada em S-07 sobra fora do legado, e o contrato do Parecer não muda
if grep -rn -e "S-01..S-07" -e "S-01 a S-07" .agents .claude .github .gemini "$TT"; then exit 1; fi
git diff --quiet origin/main -- "$G/references/veredito.md" internal/harness/parecer.go
go test ./internal/harness/... -count=1 && go build ./... && go vet ./...
! git diff --name-only origin/main | grep -E '^(sdd/memory/constitution\.md|sdd/spec/adr/)|\.go$' | grep -v '/testdata/'
```

**Teste negativo obrigatório (`TST-03`):** o `grep -rn` com `exit 1` falha se alguma lista ficar em S-07; o `git diff --quiet` falha se o contrato do Parecer mudar; o `test -le 2048` e o `diff` falham se o SKILL.md estourar o orçamento ou divergir do `.tmpl`.
