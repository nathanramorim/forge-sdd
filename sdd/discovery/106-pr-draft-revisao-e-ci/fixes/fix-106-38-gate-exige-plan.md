# fix-106-38 — O portão não cobra o `plan.md` na spec nem no Gate 1

**Branch da spec:** `fix/106-38-gate-exige-plan`; **da correção:** uma branch própria, a partir da principal
**Origem:** iniciativa 106 (marcador `Gate 1: aprovado`), defeito visto na iniciativa 124
**Tamanho:** `M`
**Status:** `spec` aguardando Gate 1 (29/11/2026; a spec mudou depois da aprovação anterior)

## Sintoma

A spec da 124 foi mesclada (#303) sem `plan.md`, e o Gate 1 chegou a ser registrado sem que nada acusasse. A falta só apareceu porque o dono percebeu.

## Feature Correlacionada

- **Arquivo de origem:** `internal/pipeline/goal.go` (`gate1Re`, `gate1Marked`, feat-106-22b) e `internal/gate/gate.go` (`RunChecks`).
- **Causa-raiz:** o `plan.md` é exigido no despacho (`internal/pipeline/dispatch.go`, laço dos três artefatos), nas etapas do motor (`goal.go`) e no split (`split.go`, `CarregaPlanoAprovado`). `RunChecks` não tem verificação de plano, e o passo do Gate 1 em `discovery.md` não manda rodar o portão.
- **Evidência:** os commits `88f568f` (spec da 124) e `08257a3` (registro do Gate 1, PR #304) não trazem `plan.md` na pasta da 124.

## Comportamento esperado

Nova verificação **`P-26` (`FLX-01`)** no `forge gate`. Ela só avalia **iniciativa com `discovery.md`** em `sdd/discovery/<id>-<nome>/` e reprova em dois casos:

1. **Spec sem plano:** `--spec` aponta para um arquivo dentro da pasta de uma dessas iniciativas e ela não tem `plan.md`.
2. **Gate 1 sem plano:** qualquer uma dessas iniciativas tem o marcador `Gate 1: aprovado` no `status.md` e não tem `plan.md`.

Regras:

- Iniciativa sem `discovery.md` não reprova em nenhum dos casos. É o formato da iniciativa enxuta do `/nova-feature` (`status.md` e `features/`).
- A `P-26` aparece em todo relatório; sem `sdd/discovery/`, passa.
- A evidência lista as iniciativas reprovadas, em ordem e sem repetição; a correção sugerida é gerar o `plan.md` pelo passo 7 do `/discovery`.
- O caminho de `--spec` (relativo a `--dir` ou absoluto) é normalizado antes da comparação. Spec fora de `sdd/discovery/` não é avaliada pelo caso 1.
- Pasta com nome recusado por `layout.ValidInitiative` e o conteúdo de `sdd/archive/` não são avaliados.
- `discovery.md`, `status.md` e `plan.md` só contam se forem arquivos regulares: `plan.md` por link simbólico vale como ausente; `discovery.md` por link deixa a iniciativa fora da verificação. A leitura do status mantém o teto de 64 KiB (`SEG-02`).
- O passo 11 de `discovery.md` passa a mandar rodar o portão com a frase `` Rode `forge gate --spec <criteria.md>` antes de submeter e após o marcador. `` (77 bytes com o espaço inicial).

## Modelo do módulo

**Enxuto** (`ARQ-11`): uma verificação nova em `internal/gate`, sem estado, flag ou comando novos.

## Decisões do projeto aplicadas

- ADR-0022: o PR da spec continua separado do código; a verificação roda sobre a spec antes do Gate 1.
- `DUP-06` e `DUP-01`: o regex, o teto de bytes e a leitura do marcador (`gate1Re`, `maxStatusBytes`, `gate1Marked`) passam a morar em `internal/gate`; `internal/pipeline`, que já importa `internal/gate`, reusa a função e perde a cópia (`ARQ-02`, sem ciclo). Os dois chamadores atuais, o split e `goalSpecApproved`, mantêm o comportamento. A `P-26` reconhece o marcador pelo mesmo critério deles.
- `ARQ-01`: `cmd/` não ganha regra; só o texto de ajuda muda.
- Os modos `observacao` e `bloqueio` não mudam: no padrão `observacao`, o comando mostra a falha e sai com 0.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| leitura do marcador do Gate 1 | `internal/pipeline/goal.go` | `gate1Re`, `gate1Marked` (split e `goalSpecApproved`) | **estender**: mover para `internal/gate` e reusar | `DUP-06` |
| segunda leitura do marcador | `internal/pipeline/gate1_marcador.go` | `gate1LinhaRe`, mais estrita; suas funções não têm chamador de produção fora do arquivo | **não mexer** | unificar é outra correção (ver `Fora do escopo`) |
| exigência do plano | `internal/pipeline/dispatch.go`, `goal.go`, `split.go` | só depois da spec | **reusar** sem mudança | continuam como barreira posterior |
| verificações `P-xx` | `internal/gate` | de `P-01` a `P-25`, nenhuma olha o plano | **criar** `P-26` | nenhuma cobre |
| caminhos e nomes das iniciativas | `internal/layout` | `Discovery`, `Initiative`, `InitiativeStatus`, `ValidInitiative` | **reusar** | sem caminho montado à mão |
| lista das verificações para o agente | rule `sdd-fluxo-e-portao` | cita verificações até `P-23` | **estender** com `P-26` | repo, template e golden |

## Arquivos que toca

- `internal/gate/` (verificação e testes) e `internal/pipeline/goal.go`, `split.go` (reuso do marcador).
- `cmd/forge-sdd/gate.go`: a ajuda cita `P-01..P-25`.
- `.agents/rules/sdd-fluxo-e-portao.md` e `.agents/skills/sdd-concepcao/references/discovery.md`, com os templates e o golden (`TST-02`).

## Impacto e riscos

- **Abertura de PR:** `OpenPR` usa `runGateA` (`internal/pipeline/pr.go`), que recusa o PR com qualquer verificação reprovada, sem olhar o modo. A `P-26` também vale ali.
- **Projetos existentes:** o caso 2 olha todas as iniciativas com `discovery.md`. Um projeto com uma delas aprovada e sem plano passa a ter a falha em todo PR aberto por esse caminho, até criar o plano.
- **O que fica sem cobertura:** iniciativa sem `discovery.md`, mesmo aprovada e sem plano.
- **Spec nova em iniciativa antiga:** passar em `--spec` um arquivo de iniciativa com `discovery.md` e sem plano reprova, mesmo antes do Gate 1.
- **Orçamento de leitura:** o conjunto de `/discovery` mede 22425 de 22528 bytes (103 de folga). A frase nova cabe; se a folga sumir antes da implementação (a seção `UX` da 124 entra na Constituição do template, que faz parte do conjunto), enxugar o próprio `discovery.md`, sem subir o limite.
- **Neste repositório** (conferido nesta branch em 29/11/2026): as iniciativas com `discovery.md` e marcador são 89, 98, 106, 112, 113, 115, 118, 119 e 120, todas com `plan.md`. Com `discovery.md` e sem plano há 101, 102 e 124, sem o marcador; reprovam só se a spec for passada em `--spec`. O PR #304, aberto, grava na 124 o marcador e o `plan.md`.

## Decisões do Gate 1 (dono, 29/11/2026)

- **G1:** o caso 2 reprova por **qualquer** iniciativa com o marcador e sem `plan.md`, não só pela da spec avaliada. Fica aceito que um projeto com iniciativa antiga nessa situação passe a ter a falha até criar o plano.
- **G2** (depois da revisão da spec): o `plan.md` só é exigido em iniciativa que tem `discovery.md`, nos dois casos. O G1 continua valendo com essa condição.

## Dependências novas

Nenhuma (`SEG-07`, `ARQ-04`).

## Rules e IDs da Constituição Aplicáveis

Rules `sdd-arquitetura.md`, `sdd-codigo-e-testes.md`, `sdd-fluxo-e-portao.md`, `sdd-reuso-e-duplicacao.md`, `sdd-seguranca.md`.
IDs: `FLX-01`, `ARQ-01`, `ARQ-02`, `ARQ-03`, `ARQ-11`, `DUP-01`, `DUP-02`, `DUP-06`, `SEG-02`, `SEG-07`, `COD-02`, `TST-02`, `TST-03`, `TST-04`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
[ "$(go test ./internal/gate -list 'TestP26SpecSemPlano|TestP26Gate1AprovadoSemPlano|TestP26ConformeComPlano|TestP26SemGate1NaoReprova|TestP26SemDiscoveryNaoReprova|TestP26IgnoraSpecForaDeDiscovery|TestP26RecusaLinkSimbolico' | grep -o '^TestP26[A-Za-z0-9]*' | wc -l)" -eq 7 ]
go test ./internal/gate -run 'TestP26SpecSemPlano|TestP26Gate1AprovadoSemPlano|TestP26ConformeComPlano|TestP26SemGate1NaoReprova|TestP26SemDiscoveryNaoReprova|TestP26IgnoraSpecForaDeDiscovery|TestP26RecusaLinkSimbolico' -count=1

# negativo: spec sem plano e Gate 1 aprovado sem plano reprovam
go test ./internal/gate -run 'TestP26SpecSemPlano|TestP26Gate1AprovadoSemPlano' -count=1

# a leitura do marcador saiu de goal.go e mora no gate
! grep -q 'Gate 1:(' internal/pipeline/goal.go || exit 1
grep -rq --include='*.go' --exclude='*_test.go' 'Gate 1:(' internal/gate

# neste repositório a verificação passa
saida="$(go run ./cmd/forge-sdd gate)"
grep -q '✓ \[P-26\]' <<<"$saida"

# rule no repo, no template e no golden
grep -q 'P-26' .agents/rules/sdd-fluxo-e-portao.md
grep -q 'P-26' internal/scaffold/templates/.agents/rules/sdd-fluxo-e-portao.md.tmpl
grep -q 'P-26' internal/scaffold/testdata/golden/.agents/rules/sdd-fluxo-e-portao.md

# referência do /discovery no repo, no template e no golden, dentro do orçamento
grep -q 'forge gate --spec' .agents/skills/sdd-concepcao/references/discovery.md
grep -q 'forge gate --spec' internal/scaffold/templates/.agents/skills/sdd-concepcao/references/discovery.md.tmpl
grep -q 'forge gate --spec' internal/scaffold/testdata/golden/.agents/skills/sdd-concepcao/references/discovery.md
go test ./internal/scaffold -run 'TestContextBudget_ConjuntoDeLeituraPorComando|TestGoldenInit' -count=1

go vet ./...
go test ./...
```

Cobertura esperada dos testes: `TestP26SemDiscoveryNaoReprova` cria iniciativa sem `discovery.md` e sem plano, com spec em `--spec` e marcador aprovado, e a `P-26` passa. `TestP26RecusaLinkSimbolico` cobre `plan.md` e `discovery.md` por link.

## Fora do escopo

- Mudar o modo padrão do `forge gate`.
- Criar os `plan.md` que faltam nas iniciativas 101 e 102 (o da 124 está no PR #304).
- Validar o conteúdo do plano (isso é do split).
- Marcador por fix ou feature: o regex olha o `status.md` inteiro, e uma linha aprovada basta para a iniciativa.
- Unificar as duas leituras do marcador: a estrita não reconhece, por exemplo, `Gate 1: aprovado pelo dono em ...`, forma usada nos `status.md` da 119 e da 120.
- Réplica na linha 6.0.
