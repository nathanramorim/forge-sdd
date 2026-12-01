# feat-106-41d: lições das regras da task no `forge context`

**Iniciativa:** 106-pr-draft-revisao-e-ci
**Origem:** `fix-106-41` (`fixes/fix-106-41-ciclo-de-aprendizado.md`), seção "D. Lições das regras da task no contexto do Builder"
**Versão alvo:** 5.3.4-beta
**Status:** spec (enfileirada)
**Tamanho:** S
**Depende de:** `feat-106-41a` (leitura por regra em `internal/licoes` e a marca `[<assinatura>]`)

## Objetivo

As lições chegavam aos builders só porque o Líder as repetia nos prompts. O `forge context <task>` passa a trazer as lições de `sdd/memory/licoes/<ID>.md` dos IDs citados pela task, com teto de 1 KB, e a skill do Builder deixa de pedir a leitura inteira do `lessons.md` quando o contexto já as trouxe.

## Modelo do módulo

**Delta** (`ARQ-11`). Estende `internal/gate/context.go` (`BuildContext` `:57`, `Render` `:208`) com uma seção de lições, lida por `internal/licoes` (feat-106-41a), que depende só de `internal/layout`: sem ciclo. Sem estado persistente novo.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/gate/context.go` | `ContextPack.Licoes`; `Render` acrescenta, depois das rules, as entradas dos IDs citados, das mais recentes para as mais antigas, até 1024 bytes, com a linha `lições: N de <ID>` |
| `internal/licoes/licoes.go` | `LicoesDaRegra(dir, id string) ([]string, error)` (leitura, mais recente primeiro) |
| `cmd/forge-sdd/context_test.go` | `TestContext_*` |
| `.agents/skills/sdd-build/SKILL.md` e `references/worker-job.md` | "leia `sdd/memory/lessons.md`" só quando o `forge context` não trouxe lições; goldens correspondentes, dentro do orçamento de bytes |

## Decisões do projeto aplicadas

- `ARQ-02`: `internal/gate` lê lições por `internal/licoes`, sem importar `cmd/`.
- `DUP-01`: uma só leitura de lição por regra (a de `internal/licoes`).
- `DUP-10`: o texto do Builder encolhe; o `SKILL.md` segue no orçamento do P-24.
- O `lessons.md` segue como agregado (`sdd-build` ainda o lê sem lições no contexto).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Contexto da task | `internal/gate/context.go:57` `BuildContext`, `:139` `applicableRules`, `:208` `Render` | rules e skills, sem lições | estender | seção nova depois das rules |
| Leitura de lição por regra | `internal/licoes` (feat-106-41a) | gravação e leitura orçadas | reusar | mesma casa da gravação |
| Comando | `cmd/forge-sdd/context.go:46` `resolveContextTarget` | resolve a task e os IDs | reusar | sem mudança de flags |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-02`, `ARQ-11`, `DUP-01`, `DUP-02`, `DUP-10`, `COD-03`, `TST-01`, `TST-02`, `TST-03`.

Rules: `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./cmd/forge-sdd -list 'TestContext_TrazLicoesDasRegrasDaTask' | grep -F 'TestContext_TrazLicoesDasRegrasDaTask'
go test ./cmd/forge-sdd -list 'TestContext_LicoesRespeitam1KB' | grep -F 'TestContext_LicoesRespeitam1KB'
# negativo: lições de regra que a task não cita não entram; sem lições a seção não aparece
go test ./cmd/forge-sdd -list 'TestContext_IgnoraLicoesDeRegraNaoCitada' | grep -F 'TestContext_IgnoraLicoesDeRegraNaoCitada'
go test ./cmd/forge-sdd -list 'TestContext_SemLicoesNaoImprimeSecao' | grep -F 'TestContext_SemLicoesNaoImprimeSecao'
go test ./cmd/forge-sdd -run 'TestContext_TrazLicoesDasRegrasDaTask|TestContext_LicoesRespeitam1KB|TestContext_IgnoraLicoesDeRegraNaoCitada|TestContext_SemLicoesNaoImprimeSecao' -count=1
go test ./internal/gate -list 'TestCheckP24_' | grep -F 'TestCheckP24_DentroDoOrcamentoPassa'
go test ./internal/gate -run 'TestCheckP24_' -count=1
go test ./internal/scaffold -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestContext_IgnoraLicoesDeRegraNaoCitada` falha se uma entrada de `licoes/<ID>.md` de um ID fora da task aparecer na saída; `TestContext_LicoesRespeitam1KB` falha se a seção de lições passar de 1024 bytes; `TestContext_SemLicoesNaoImprimeSecao` falha se aparecer a linha `lições:` sem entradas.
