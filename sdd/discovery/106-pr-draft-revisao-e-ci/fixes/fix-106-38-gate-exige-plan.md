# fix-106-38 — O portão não cobra o `plan.md` na spec nem no Gate 1

**Branch da spec:** `fix/106-38-gate-exige-plan`; **da correção:** uma branch própria, a partir da principal
**Origem:** iniciativa 106 (marcador `Gate 1: aprovado`), defeito visto na iniciativa 124
**Tamanho:** `M`
**Status:** `spec`

## Sintoma

A spec da 124 foi mesclada (#303) sem `plan.md`, e o Gate 1 chegou a ser registrado sem que nada acusasse. A falta só apareceu porque o dono percebeu.

## Feature Correlacionada

- **Arquivo de origem:** `internal/pipeline/goal.go` (`gate1Re`, `gate1Marked`, feat-106-22b) e `internal/gate/gate.go` (`RunChecks`).
- **Causa-raiz:** o `plan.md` só é exigido no despacho (`internal/pipeline/dispatch.go`, laço dos três artefatos) e no split (`internal/pipeline/split.go`, `CarregaPlanoAprovado`), ambos depois da spec. `RunChecks` não tem verificação de plano, e o passo do Gate 1 em `discovery.md` não manda rodar o portão.
- **Evidência:** o commit `88f568f` traz `discovery.md`, `criteria.md`, `status.md` e a ADR-0031, sem `plan.md`; `forge gate --spec` sobre o `criteria.md` da 124, ainda sem plano, não tinha verificação que olhasse para ele.

## Comportamento esperado

Nova verificação **`P-26` (`FLX-01`)** no `forge gate`, que reprova em dois casos:

1. **Spec sem plano:** `--spec` aponta para um arquivo dentro de `sdd/discovery/<id>-<nome>/` e essa pasta não tem `plan.md`.
2. **Gate 1 sem plano:** qualquer iniciativa de `sdd/discovery/` cujo `status.md` tem o marcador `Gate 1: aprovado` e não tem `plan.md`.

Regras:

- A evidência lista as iniciativas reprovadas, em ordem; a correção sugerida é gerar o `plan.md` pelo passo 7 do `/discovery`.
- Spec fora de `sdd/discovery/` (layout legado) não é avaliada pelo caso 1. Iniciativas em `sdd/archive/` não são avaliadas.
- `status.md` e `plan.md` só contam se forem arquivos regulares; a leitura do status mantém o teto de bytes atual (`SEG-02`).
- O passo do Gate 1 em `discovery.md` passa a mandar rodar `forge gate --spec <criteria.md>` antes de submeter ao humano e depois de gravar o marcador.

## Modelo do módulo

**Enxuto** (`ARQ-11`): uma verificação nova em `internal/gate`, sem estado, flag ou comando novos.

## Decisões do projeto aplicadas

- ADR-0022: o PR da spec continua separado do código; a verificação roda sobre a spec antes do Gate 1.
- `DUP-06` e `DUP-01`: a leitura que o split usa (`gate1Re`) passa a morar em `internal/gate`; `internal/pipeline`, que já importa `internal/gate`, reusa a função e perde essa cópia (`ARQ-02`, sem ciclo). A `P-26` segue o mesmo critério do split.
- `ARQ-01`: `cmd/` não ganha regra.
- Os modos `observacao` e `bloqueio` não mudam: no padrão `observacao`, a falha aparece no relatório e a saída segue 0.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| leitura do marcador do Gate 1 | `internal/pipeline/goal.go` | `gate1Re`, `gate1Marked` (usados pelo split) | **estender**: mover para `internal/gate` e reusar | `DUP-06` |
| segunda leitura do marcador | `internal/pipeline/gate1_marcador.go` | `gate1LinhaRe`, mais estrita e sem chamador fora do arquivo | **não mexer** | unificar é outra correção (ver `Fora do escopo`) |
| exigência do plano | `internal/pipeline/dispatch.go`, `split.go` | só no despacho e no split | **reusar** sem mudança | continuam como barreira posterior |
| verificações `P-xx` | `internal/gate/gate.go` `RunChecks` | `P-01` a `P-25`, sem plano | **criar** `P-26` | nenhuma cobre |
| caminhos das iniciativas | `internal/layout` | `Discovery`, `Initiative`, `InitiativeStatus` | **reusar** | sem caminho montado à mão |
| lista das verificações para o agente | rule `sdd-fluxo-e-portao` | cita `P-01` a `P-23` | **estender** com `P-26` | repo, template e golden |

## Arquivos que toca

- `internal/gate/` (verificação e testes) e `internal/pipeline/goal.go`, `split.go` (reuso do marcador).
- `.agents/rules/sdd-fluxo-e-portao.md` e `.agents/skills/sdd-concepcao/references/discovery.md`, com os templates e o golden (`TST-02`).

## Impacto e riscos

- **Abertura de PR:** `runGateA` (`internal/pipeline/pr.go`) trata verificação reprovada como falha, então a `P-26` também vale ali.
- **Projetos existentes:** o caso 2 olha todas as iniciativas. Um projeto com iniciativa antiga aprovada e sem plano passa a ter a falha em todo PR, até criar o plano.
- **Neste repositório:** nenhuma iniciativa com o marcador está sem plano (conferido em 29/11/2026). As iniciativas 67, 101, 102 e 114 não têm `plan.md` e só reprovam se a spec delas for passada em `--spec`.

## Decisão para o Gate 1

- **G1:** o caso 2 reprova por **qualquer** iniciativa (proposta, mais simples e pega o registro feito em qualquer branch), ou só pela iniciativa da `--spec` ou da branch ativa, apenas avisando sobre as demais (sem impacto em projeto antigo, mas deixa passar registro feito em branch fora do padrão)?

## Dependências novas

Nenhuma (`SEG-07`, `ARQ-04`).

## Rules e IDs da Constituição Aplicáveis

Rules `sdd-arquitetura.md`, `sdd-codigo-e-testes.md`, `sdd-fluxo-e-portao.md`, `sdd-reuso-e-duplicacao.md`, `sdd-seguranca.md`.
IDs: `FLX-01`, `ARQ-01`, `ARQ-02`, `ARQ-03`, `ARQ-11`, `DUP-01`, `DUP-02`, `DUP-06`, `SEG-02`, `SEG-07`, `COD-02`, `TST-02`, `TST-03`, `TST-04`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
T='^(TestP26SpecSemPlano|TestP26Gate1AprovadoSemPlano|TestP26ConformeComPlano|TestP26SemGate1NaoReprova|TestP26IgnoraSpecForaDeDiscovery|TestP26RecusaLinkSimbolico)$'
[ "$(go test ./internal/gate -list "$T" | grep -c '^Test')" -eq 6 ]
go test ./internal/gate -run "$T" -count=1

# a leitura do split saiu do pipeline e mora no gate
! grep -q 'Gate 1:(' internal/pipeline/goal.go
grep -rq 'Gate 1:(' internal/gate

# neste repositório a verificação passa
go run ./cmd/forge-sdd gate | grep -q '✓ \[P-26\]'

# rule e skill atualizadas no repo e no golden
grep -q 'P-26' .agents/rules/sdd-fluxo-e-portao.md
grep -q 'P-26' internal/scaffold/testdata/golden/.agents/rules/sdd-fluxo-e-portao.md
grep -q 'forge gate --spec' .agents/skills/sdd-concepcao/references/discovery.md

go vet ./...
go test ./...
```

## Fora do escopo

- Mudar o modo padrão do `forge gate`.
- Criar os `plan.md` que faltam nas iniciativas 67, 101, 102 e 114.
- Validar o conteúdo do plano (isso é do split).
- Unificar as duas leituras do marcador: a estrita não reconhece, por exemplo, `Gate 1: aprovado pelo dono em ...`, forma usada em `status.md` do repositório.
- Réplica na linha 6.0.
