# fix-106-38 — O portão não cobra o `plan.md` na spec nem na Aprovação da spec

**Branch deste ajuste:** `fix/106-38-spec-pos-307`; **da correção:** uma branch própria, a partir da principal, depois das pré-condições
**Origem:** iniciativa 106 (marcador de aprovação no `status.md`), defeito visto na iniciativa 124
**Tamanho:** `M`
**Status:** **aguardando nova Aprovação da spec** (G3 e G4). A versão anterior foi aprovada em 29/11/2026 (#305, com G1 e G2); esta a ajusta para valer depois do PR #307 (ADR-0033).

## Pré-condições

A correção só começa com as duas na principal. Se faltar uma, o Builder para e reporta.

1. **PR #307 mesclado** (conferido aqui no HEAD `796c46f`, em draft): marcador `Aprovação da spec:`, leitura do `Gate 1:` legado e fim do `gate1Re`.
2. **Regressão do #307 corrigida** (comentário de 29/11/2026 no PR): a leitura reconhece `aprovado pelo dono em ...` e a forma com `pela`, nos dois rótulos. No HEAD conferido, não reconhece; as iniciativas 119 e 120 usam essa escrita.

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
- Como no #307, **vale a primeira linha de marcador reconhecida**: `pendente` ou `ajustar` antes de uma linha aprovada deixa a iniciativa como não aprovada.
- Marcador sozinho seguido de espaços ou de fim de linha CRLF também é reconhecido (**G3**).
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
| `gate1LinhaRe`, `EstadoDoGate1`, `Aprovado`, `LeGate1DoStatus` | mudam com os mesmos nomes (o regex segue privado) |
| `gate1Marked` e `maxStatusBytes` (`goal.go`) | `gate.AprovacaoMarcada(dir, iniciativa)` |
| uso do regex em `substituirLinhaGate1` | `gate.EhLinhaDaAprovacao(linha)` |

- `split.go`, `goalSpecApproved` e `LiberaOBuilder` chamam o `gate`; `pipeline` não guarda cópia nem apelido.
- Ficam em `pipeline` a escrita do marcador (constantes, `LinhaDoMarcador`, `GravaMarcadorDoGate1`) e o teto de 1 KB da gravação.
- Fora o G3, os chamadores mantêm o comportamento deixado pelo #307 já corrigido.

## Decisões do projeto aplicadas

- ADR-0033: nome novo, legado lido, nada regravado em iniciativa existente.
- ADR-0022: a verificação roda sobre a spec antes da Aprovação da spec; o PR da spec continua separado do código.
- ADR-0032: o limite do conjunto de `/discovery` passa a 24.576 bytes na implementação da 124; este fix não muda limite.
- `DUP-01`, `DUP-06`: uma leitura do marcador, numa casa só.
- `ARQ-01`: `cmd/` não ganha regra; só o texto de ajuda muda.
- Os modos `observacao` e `bloqueio` não mudam: no padrão `observacao`, o comando mostra a falha e sai com 0.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| leitura do marcador | `internal/pipeline/gate1_marcador.go` (#307) | `LeGate1DoStatus`, única, com os dois rótulos | **estender**: mover para `internal/gate` | a `P-26` precisa dela e `gate` não pode importar `pipeline` |
| leitura do arquivo `status.md` | `internal/pipeline/goal.go` | `gate1Marked`: link recusado e teto de 64 KiB | **estender**: mover junto | `DUP-06`, `SEG-02` |
| escrita do marcador | `gate1_marcador.go` | `LinhaDoMarcador`, `GravaMarcadorDoGate1` | **reusar** no lugar | o portão não grava |
| exigência do plano | `dispatch.go`, `goal.go`, `split.go` | só depois da spec | **reusar** sem mudança | continuam como barreira posterior |
| verificações `P-xx` | `internal/gate` | até `P-25`; nenhuma olha o plano; `P-26` livre na principal e no #307 | **criar** `P-26` | nenhuma cobre |
| caminhos e nomes | `internal/layout` | `Discovery`, `Initiative`, `InitiativeStatus`, `ValidInitiative` | **reusar** | sem caminho montado à mão |
| lista das iniciativas | `layout.ListInitiatives` | lê também outras branches pelo git | **criar** laço sobre `layout.Discovery` | a verificação é só da árvore de trabalho |
| lista das verificações para o agente | rule `sdd-fluxo-e-portao` | cita até `P-23` | **estender** com `P-26` | repo, template e golden |

## Arquivos que toca

- `internal/gate/`: arquivo novo da leitura, arquivo novo da `P-26`, testes e a chamada em `RunChecks` (`gate.go`).
- `internal/pipeline/`: `gate1_marcador.go` e o seu teste (chamadas ao `gate`), `goal.go` (sai `gate1Marked`), `split.go`.
- `cmd/forge-sdd/gate.go`: a ajuda passa de `P-01..P-25` para `P-01..P-26`.
- `.agents/rules/sdd-fluxo-e-portao.md` e `.agents/skills/sdd-concepcao/references/discovery.md`, com os templates e o golden (`TST-02`).

## Orçamento de leitura do `/discovery`

Medido em 29/11/2026 com `TestContextBudget_ConjuntoDeLeituraPorComando` (configuração padrão do teste), sobre a mescla simulada de `d7ac860` com `796c46f`:

| Estado | Bytes | Limite | Folga |
|---|---|---|---|
| principal | 22.425 | 22.528 | 103 |
| com o #307 | 22.516 | 22.528 | 12 |
| #307 e a frase | 22.593 | 22.528 | **-65 (teste falha)** |
| #307, frase e o corte do G4 | 22.382 | 22.528 | 146 |
| #307, frase e a 124, sem corte (soma com os 890 da ADR-0032) | 23.483 | 24.576 | 1.093 |

- A frase sozinha não cabe mais. **G4:** se a 124 ainda não tiver subido o limite, remover de `discovery.md` o parágrafo `> **Por que dois PRs e não um:** ...` (211 bytes com a linha em branco): é justificativa, o passo a passo acima dele fica. Se o limite já for 24.576, não cortar.
- Em nenhum caso este fix sobe o limite.
- Com o corte, a 124 depois deste fix soma 23.272 (folga 1.304).
- Configuração longa (nome de 50 caracteres, `typescript`, `postgres`), que o teste não limita: 22.858 com o #307 e 22.935 com a frase.

## Impacto e riscos

- **Abertura de PR:** `OpenPR` usa `runGateA` (`internal/pipeline/pr.go`), que recusa o PR com qualquer verificação reprovada, sem olhar o modo. A `P-26` também vale ali.
- **Projetos existentes:** o caso 2 olha todas as iniciativas com `discovery.md`. Um projeto com uma delas aprovada e sem plano passa a ter a falha em todo PR aberto por esse caminho, até criar o plano.
- **O que fica sem cobertura:** iniciativa sem `discovery.md`; marcador em escrita não reconhecida (por exemplo `**Gate 1: aprovado**`, `aprovado;` ou `aprovado por ...`), que a `P-26`, o split e o `/toca-ai` tratam como não aprovado.
- **Spec nova em iniciativa antiga:** passar em `--spec` um arquivo de iniciativa com `discovery.md` e sem plano reprova, mesmo antes da aprovação.
- **Neste repositório** (conferido na mescla simulada, supondo a pré-condição 2): com `discovery.md` e aprovação estão 89, 98, 106, 112, 113, 115, 118, 119, 120, 124 e 125, todas com `plan.md`. Com `discovery.md` e sem plano há só 101 e 102, sem aprovação; reprovam apenas se a spec for passada em `--spec`. A 116 tem marcador e plano, sem `discovery.md`.

## Decisões do dono

Aprovadas em 29/11/2026, no então Gate 1, e mantidas:

- **G1:** o caso 2 reprova por **qualquer** iniciativa aprovada e sem `plan.md`, não só pela da spec avaliada. Fica aceito que um projeto com iniciativa antiga nessa situação passe a ter a falha até criar o plano.
- **G2:** o `plan.md` só é exigido em iniciativa que tem `discovery.md`, nos dois casos. O G1 vale com essa condição.

Pendentes desta nova aprovação:

- **G3 (recomendado: sim):** reconhecer o marcador sozinho seguido de espaços ou CRLF. No HEAD conferido do #307, `Gate 1: aprovado` com fim de linha CRLF ou espaços no fim deixa de valer (o `gate1Re` aceitava), e o comentário do PR não trata disso. Se o #307 já corrigir, aqui ficam só os testes; se o dono recusar, saem a regra e os casos de teste.
- **G4 (recomendado: sim):** o corte do parágrafo descrito no orçamento. A alternativa é implementar só depois de a 124 subir o limite.

## Dependências novas

Nenhuma (`SEG-07`, `ARQ-04`).

## Rules e IDs da Constituição Aplicáveis

Rules `sdd-arquitetura.md`, `sdd-codigo-e-testes.md`, `sdd-fluxo-e-portao.md`, `sdd-reuso-e-duplicacao.md`, `sdd-seguranca.md`.
IDs: `FLX-01`, `ARQ-01`, `ARQ-02`, `ARQ-03`, `ARQ-11`, `DUP-01`, `DUP-02`, `DUP-06`, `SEG-02`, `SEG-07`, `COD-02`, `COD-04`, `TST-02`, `TST-03`, `TST-04`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
[ "$(go test ./internal/gate -list 'TestLeituraDaAprovacaoDaSpec|TestLeituraDaAprovacaoDaSpecRecusa|TestP26SpecSemPlano|TestP26AprovadaSemPlano|TestP26ConformeComPlano|TestP26SemAprovacaoNaoReprova|TestP26SemDiscoveryNaoReprova|TestP26IgnoraSpecForaDeDiscovery|TestP26RecusaLinkSimbolico' | grep -oE '^Test(P26|LeituraDaAprovacao)[A-Za-z0-9]*' | wc -l)" -eq 9 ]
go test ./internal/gate -run 'TestLeituraDaAprovacaoDaSpec|TestP26' -count=1

# negativo: escrita recusada não aprova; spec sem plano e aprovação sem plano reprovam
go test ./internal/gate -run 'TestLeituraDaAprovacaoDaSpecRecusa|TestP26SpecSemPlano|TestP26AprovadaSemPlano' -count=1

# uma leitura só, no gate
! grep -rqE 'gate1Re|gate1LinhaRe|gate1Marked|maxStatusBytes|func LeGate1DoStatus|type EstadoDoGate1' internal/pipeline || exit 1
[ "$(grep -rlF --include='*.go' --exclude='*_test.go' '(?:Aprovação da spec|Gate 1)' internal cmd | wc -l)" -eq 1 ]
grep -rqF --include='*.go' --exclude='*_test.go' '(?:Aprovação da spec|Gate 1)' internal/gate

# chamadores sem regressão
go test ./internal/pipeline -run 'TestGoalSpecApprovedPeloStatusDaPrincipal|TestAprovacaoDaSpecNomeNovoELegado|TestSpecVoltaAPrincipalAntesDoBuilder|TestBuilderNaoComecaSemSpecNaPrincipal' -count=1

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

- `TestLeituraDaAprovacaoDaSpec`: os dois rótulos, `aprovada` e `aprovado`, negrito no rótulo, `em`, `pelo`, `pela`, CRLF e espaços no fim (G3).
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
- Reconhecer outras escritas além das citadas.
- Réplica na linha 6.0.
