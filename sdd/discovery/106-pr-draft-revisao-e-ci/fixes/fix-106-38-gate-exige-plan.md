# fix-106-38 — O portão não cobra o `plan.md` na spec nem na Aprovação da spec

**Branch deste ajuste:** `fix/106-38-spec-pos-307`; **da correção:** uma branch própria, a partir da principal, depois das pré-condições
**Origem:** iniciativa 106 (marcador de aprovação no `status.md`), defeito visto na iniciativa 124
**Tamanho:** `M`
**Status:** `spec` **aprovada em 29/11/2026** (aprovação delegada pelo dono, com G1 a G4). A versão anterior, aprovada no #305 com G1 e G2, foi ajustada para valer depois do PR #307 (ADR-0033).

## Pré-condições

A correção só começa com as duas na principal. Se faltar uma, o Builder para e reporta; a correção da leitura é do #307, não deste fix.

1. **PR #307 mesclado** (em draft, HEAD remoto `2238d3e` na conferência de 29/11/2026): marcador `Aprovação da spec:`, leitura do `Gate 1:` legado e fim do `gate1Re`.
2. **Leitura do #307 reconhece**, nos dois rótulos e em `aprovada` ou `aprovado`: `pelo`/`pela` (`aprovado pelo dono em ...`), CRLF e espaços no fim da linha (commit `2238d3e`), e, em ajuste do #307 ainda sem commit nessa conferência, `aprovado por <quem>`, data direta (`aprovado 29/11/2026`), hífen ou meia-risca entre espaços antes da data e negrito na linha inteira (`**Gate 1: aprovado**`). Sem isso, as iniciativas 119 e 120 (`pelo dono`) deixam de contar como aprovadas.

O `TestLeituraDaAprovacaoDaSpec` (abaixo) prova a pré-condição 2 sobre o código movido; se ele falhar por forma não reconhecida, vale a regra acima.

## Sintoma

A spec da 124 foi mesclada (#303) sem `plan.md`, e o antigo Gate 1 chegou a ser registrado sem que nada acusasse. A falta só apareceu porque o dono percebeu.

## Feature Correlacionada

- **Arquivo de origem:** `internal/gate/gate.go` (`RunChecks`); no estado posterior ao #307, `internal/pipeline/gate1_marcador.go` (`LeGate1DoStatus`) e `goal.go` (`gate1Marked`).
- **Causa-raiz:** o `plan.md` é exigido no despacho (`dispatch.go`, laço dos três artefatos), nas etapas do motor (`goal.go`) e no split (`split.go`, `CarregaPlanoAprovado`). `RunChecks` não verifica o plano, e `discovery.md` cita o `forge gate` como já executado, sem mandar rodá-lo.
- **Evidência:** os commits `88f568f` (spec da 124, #303) e `08257a3` (registro do Gate 1, branch do #304) não têm `plan.md` na pasta da 124.

## Comportamento esperado

Nova verificação **`P-26` (`FLX-01`)** no `forge gate`. Ela só avalia **iniciativa com `discovery.md`** em `sdd/discovery/<id>-<nome>/` e reprova em dois casos:

1. **Spec sem plano:** `--spec` aponta para um arquivo dentro da pasta de uma dessas iniciativas e ela não tem `plan.md`.
2. **Aprovação sem plano:** qualquer uma dessas iniciativas está aprovada no `status.md` e não tem `plan.md`.

Aprovada é o que a leitura única disser: `Aprovação da spec: aprovada` (ou `aprovado`) e o legado `Gate 1: aprovado`.

Regras:

- Iniciativa sem `discovery.md` não reprova em nenhum dos casos (formato enxuto do `/nova-feature`: `status.md` e `features/`).
- Como no #307, **vale a primeira linha de marcador reconhecida** (conferido em 29/11/2026 com `LeGate1DoStatus` no `4e12603` e no ajuste em andamento): `pendente` ou `ajustar` antes de uma linha aprovada deixa a iniciativa como não aprovada; linha de outra escrita, não reconhecida, não conta.
- A `P-26` aparece em todo relatório; sem `sdd/discovery/`, passa.
- A evidência lista as iniciativas reprovadas, em ordem e sem repetição; a correção sugerida é gerar o `plan.md` pelo passo 7 do `/discovery`.
- O caminho de `--spec` (relativo a `--dir` ou absoluto) é normalizado antes da comparação. Spec fora de `sdd/discovery/` não é avaliada pelo caso 1.
- Avalia só a árvore de trabalho. Pasta com nome recusado por `layout.ValidInitiative` e `sdd/archive/` ficam de fora.
- `discovery.md`, `status.md` e `plan.md` só contam se forem arquivos regulares: `plan.md` por link simbólico vale como ausente; `discovery.md` por link deixa a iniciativa fora da verificação; `status.md` por link vale como não aprovada. A leitura do status mantém o teto de 64 KiB (`SEG-02`).
- O passo 11 de `discovery.md` passa a terminar com `` Rode `forge gate --spec <criteria.md>` antes de submeter e após o marcador. `` (77 bytes com o espaço inicial).

## Modelo do módulo

**Enxuto** (`ARQ-11`): leitura que muda de pacote e uma verificação nova em `internal/gate`, sem estado, flag ou comando novos.

## Leitura única em `internal/gate`

`internal/pipeline` já importa `internal/gate`, e `gate` só importa `layout` e `skills`: não há ciclo (`ARQ-02`).

| Hoje (depois do #307), em `internal/pipeline` | Depois, em `internal/gate` |
|---|---|
| `gate1LinhaRe` e as constantes que o compõem, `EstadoDoGate1`, `Aprovado`, `LeGate1DoStatus` | mudam com os mesmos nomes (o regex segue privado) |
| `gate1Marked` e `maxStatusBytes` (`goal.go`) | `gate.AprovacaoMarcada(dir, iniciativa)` |
| uso do regex em `substituirLinhaGate1` | `gate.EhLinhaDaAprovacao(linha)` |

- `split.go`, `goalSpecApproved` e `LiberaOBuilder` chamam o `gate`; `pipeline` não guarda cópia nem apelido.
- Ficam em `pipeline` a escrita do marcador (constantes, `LinhaDoMarcador`, `GravaMarcadorDoGate1`) e o teto de 1 KB da gravação.
- Os chamadores mantêm o comportamento do #307 já corrigido. Os testes de leitura dele (`TestMarcadorAceitaPeloEPela`, `TestMarcadorLeAsLinhasReaisDosStatus`, a parte de leitura de `TestMarcadorAceitaCRLFEEspacosNoFim` e os de escritas comuns, se existirem) mudam para `internal/gate`; a parte de substituição na gravação fica em `pipeline` como `TestGravacaoSubstituiMarcadorComCRLF`.

## Decisões do projeto aplicadas

- ADR-0033: nome novo, legado lido, nada regravado em iniciativa existente.
- ADR-0022: a verificação roda sobre a spec antes da Aprovação da spec; o PR da spec continua separado do código.
- ADR-0032: o limite do conjunto de `/discovery` é 24.576 bytes desde a feat-124-01 (`ad3e3d3`); este fix não muda limite.
- `DUP-01`, `DUP-06`: uma leitura do marcador, numa casa só.
- `ARQ-01`: `cmd/` não ganha regra; só o texto de ajuda muda.
- Os modos `observacao` e `bloqueio` não mudam: no padrão `observacao`, o comando mostra a falha e sai com 0.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| leitura do marcador | `internal/pipeline/gate1_marcador.go` (#307) | `LeGate1DoStatus`, única, com os dois rótulos e testes de leitura | **estender**: mover para `internal/gate` | a `P-26` precisa dela e `gate` não pode importar `pipeline` |
| leitura do arquivo `status.md` | `internal/pipeline/goal.go` | `gate1Marked`: link recusado e teto de 64 KiB | **estender**: mover junto | `DUP-06`, `SEG-02` |
| escrita do marcador | `gate1_marcador.go` | `LinhaDoMarcador`, `GravaMarcadorDoGate1` | **reusar** no lugar | o portão não grava |
| exigência do plano | `dispatch.go`, `goal.go`, `split.go` | só depois da spec | **reusar** sem mudança | continuam como barreira posterior |
| verificações `P-xx` | `internal/gate` | até `P-25`; nenhuma olha o plano; `P-26` livre na principal e no #307 | **criar** `P-26` | nenhuma cobre |
| caminhos e nomes | `internal/layout` | `Discovery`, `Initiative`, `InitiativeStatus`, `ValidInitiative` | **reusar** | sem caminho montado à mão |
| lista das iniciativas | `layout.ListInitiatives` | lê também outras branches pelo git | **criar** laço sobre `layout.Discovery` | a verificação é só da árvore de trabalho |
| lista das verificações para o agente | rule `sdd-fluxo-e-portao` | cita até `P-23` | **estender** com `P-26` | repo, template e golden |

## Arquivos que toca

- `internal/gate/`: arquivo novo da leitura, arquivo novo da `P-26`, testes e a chamada em `RunChecks` (`gate.go`).
- `internal/pipeline/`: `gate1_marcador.go` e o seu teste (a leitura sai, as chamadas vão ao `gate`; os testes de leitura mudam de pacote), `goal.go` (sai `gate1Marked`), `split.go`.
- `cmd/forge-sdd/gate.go`: a ajuda passa de `P-01..P-25` para `P-01..P-26`.
- `.agents/rules/sdd-fluxo-e-portao.md` e `.agents/skills/sdd-concepcao/references/discovery.md`, com os templates e o golden (`TST-02`).

## Orçamento de leitura do `/discovery`

Medido em 29/11/2026 com `TestContextBudget_ConjuntoDeLeituraPorComando` (configuração padrão do teste), sobre a `main` `ad3e3d3` (limite 24.576 desde a feat-124-01) e sobre a mescla simulada da `main` com o #307 (`4e12603`):

| Estado | Bytes | Folga |
|---|---|---|
| `main` | 22.425 | 2.151 |
| `main` e a frase | 22.502 | 2.074 |
| com o #307 | 22.516 | 2.060 |
| #307 e a frase | 22.593 | 1.983 |
| #307, frase e a seção `UXI` da feat-124-03 (890 bytes, ADR-0032; soma, ainda não mesclada) | 23.483 | 1.093 |

- A frase cabe com folga e **nenhum texto da skill é cortado** (a decisão G4 da versão anterior, de cortar um parágrafo, deixou de ser necessária). Este fix não mexe em limite.
- Configuração longa (nome de 50 caracteres, `typescript`, `postgres`): 22.935 com o #307 e a frase; 23.825 com a seção `UXI`, folga de 751.

## Impacto e riscos

- **Abertura de PR:** `OpenPR` usa `runGateA` (`internal/pipeline/pr.go`), que recusa o PR com qualquer verificação reprovada, sem olhar o modo. A `P-26` também vale ali.
- **Projetos existentes:** o caso 2 olha todas as iniciativas com `discovery.md`. Um projeto com uma delas aprovada e sem plano passa a ter a falha em todo PR aberto por esse caminho, até criar o plano.
- **O que fica sem cobertura:** iniciativa sem `discovery.md`; marcador em escrita que a leitura do #307 não reconhece (por exemplo `aprovado;`), que a `P-26`, o split e o `/toca-ai` tratam como não aprovado.
- **Spec nova em iniciativa antiga:** passar em `--spec` um arquivo de iniciativa com `discovery.md` e sem plano reprova, mesmo antes da aprovação.
- **Neste repositório** (conferido em 29/11/2026 com `gate1Marked` do #307 sobre a `main` `ad3e3d3`): com `discovery.md` e aprovação estão 89, 98, 106, 112, 113, 115, 118, 119, 120, 124 e 125, todas com `plan.md`. Com `discovery.md` e sem plano há só 101 e 102, sem aprovação; reprovam apenas se a spec for passada em `--spec`. A 116 tem marcador e plano, sem `discovery.md`.

## Decisões do dono

Aprovadas em 29/11/2026, no então Gate 1, e mantidas:

- **G1:** o caso 2 reprova por **qualquer** iniciativa aprovada e sem `plan.md`, não só pela da spec avaliada. Fica aceito que um projeto com iniciativa antiga nessa situação passe a ter a falha até criar o plano.
- **G2:** o `plan.md` só é exigido em iniciativa que tem `discovery.md`, nos dois casos. O G1 vale com essa condição.

Da aprovação do ajuste (29/11/2026, delegada pelo dono):

- **G3:** resolvida no #307, que passa a reconhecer CRLF e espaços no fim (`2238d3e`) e, em ajuste em andamento, `aprovado por`, data direta, hífen ou meia-risca com espaço e negrito na linha inteira. Esta spec não corrige a leitura; só declara isso como pré-condição.
- **G4:** resolvida pela ordem das entregas. A feat-124-01 está na `main` (`ad3e3d3`) com o limite de `/discovery` em 24.576 bytes; nenhum texto da skill é cortado.

## Dependências novas

Nenhuma (`SEG-07`, `ARQ-04`).

## Rules e IDs da Constituição Aplicáveis

Rules `sdd-arquitetura.md`, `sdd-codigo-e-testes.md`, `sdd-fluxo-e-portao.md`, `sdd-reuso-e-duplicacao.md`, `sdd-seguranca.md`.
IDs: `FLX-01`, `ARQ-01`, `ARQ-02`, `ARQ-03`, `ARQ-11`, `DUP-01`, `DUP-02`, `DUP-06`, `SEG-02`, `SEG-07`, `COD-02`, `COD-04`, `TST-02`, `TST-03`, `TST-04`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
[ "$(go test ./internal/gate -list 'TestMarcadorAceitaPeloEPela|TestMarcadorLeAsLinhasReaisDosStatus|TestMarcadorAceitaCRLFEEspacosNoFim|TestLeituraDaAprovacaoDaSpec|TestLeituraDaAprovacaoDaSpecRecusa|TestP26SpecSemPlano|TestP26AprovadaSemPlano|TestP26ConformeComPlano|TestP26SemAprovacaoNaoReprova|TestP26SemDiscoveryNaoReprova|TestP26IgnoraSpecForaDeDiscovery|TestP26RecusaLinkSimbolico' | grep -o '^Test[A-Za-z0-9]*' | wc -l)" -eq 12 ]
go test ./internal/gate -run 'TestMarcador|TestLeituraDaAprovacaoDaSpec|TestP26' -count=1

# negativo: escrita recusada não aprova; spec sem plano e aprovação sem plano reprovam
go test ./internal/gate -run 'TestLeituraDaAprovacaoDaSpecRecusa|TestP26SpecSemPlano|TestP26AprovadaSemPlano' -count=1

# uma leitura só, no gate
! grep -rqE 'gate1Re|gate1LinhaRe|gate1Marked|maxStatusBytes|func LeGate1DoStatus|type EstadoDoGate1' internal/pipeline || exit 1
[ "$(grep -rlF --include='*.go' --exclude='*_test.go' '(?:Aprovação da spec|Gate 1)' internal cmd | wc -l)" -eq 1 ]
grep -rqF --include='*.go' --exclude='*_test.go' '(?:Aprovação da spec|Gate 1)' internal/gate

# chamadores sem regressão (a contagem impede que um nome ausente passe sem rodar)
[ "$(go test ./internal/pipeline -list 'TestGoalSpecApprovedPeloStatusDaPrincipal|TestAprovacaoDaSpecNomeNovoELegado|TestSpecVoltaAPrincipalAntesDoBuilder|TestBuilderNaoComecaSemSpecNaPrincipal|TestGravacaoSubstituiMarcadorComCRLF' | grep -o '^Test[A-Za-z0-9]*' | wc -l)" -eq 5 ]
go test ./internal/pipeline -run 'TestGoalSpecApprovedPeloStatusDaPrincipal|TestAprovacaoDaSpecNomeNovoELegado|TestSpecVoltaAPrincipalAntesDoBuilder|TestBuilderNaoComecaSemSpecNaPrincipal|TestGravacaoSubstituiMarcadorComCRLF' -count=1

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

Cobertura esperada dos testes:

- Os três `TestMarcador...` são os do #307, movidos para o `gate` sem perder caso (os de escritas comuns, se o #307 os trouxer, vão junto).
- `TestLeituraDaAprovacaoDaSpec`: uma forma aceita de cada escrita da pré-condição 2, nos dois rótulos (`pelo`, `por`, data direta, hífen e meia-risca com espaço, negrito na linha inteira, CRLF).
- `TestLeituraDaAprovacaoDaSpecRecusa`: `aprovado-sim-por-favor`, `pendente`, `ajustar`, marcador no meio de prosa, `pendente` antes de linha aprovada e `status.md` por link.
- `TestP26AprovadaSemPlano`: um caso por rótulo.
- `TestP26SemDiscoveryNaoReprova`: iniciativa sem `discovery.md` e sem plano, com spec em `--spec` e marcador aprovado; a `P-26` passa.
- `TestP26RecusaLinkSimbolico`: `plan.md` e `discovery.md` por link.

## Fora do escopo

- Mudar o modo padrão do `forge gate`.
- Criar os `plan.md` que faltam nas iniciativas 101 e 102.
- Validar o conteúdo do plano (isso é do split).
- Marcador por fix ou feature: vale um por iniciativa.
- Renomear os identificadores `Gate1` do código ou mudar a escrita do marcador.
- Corrigir ou ampliar a leitura do marcador (é do #307).
- Réplica na linha 6.0.
