# fix-125-01 — Linha de marcador que não aprova passa a vetar

**Branch da spec:** `fix/125-01-marcador-nao-reconhecido-veta`; **da correção:** uma branch própria, a partir da principal
**Origem:** iniciativa 125 (marcador `Aprovação da spec`), defeito confirmado na revisão do PR #307
**Tamanho:** `S`
**Status:** `spec`, aprovação **pendente** (o dono decide no PR; ver `Decisões para o dono`)

## Sintoma

Uma iniciativa com pedido de ajuste ou reprovação no `status.md` aparece como aprovada. No modo normal, o `/toca-ai` ainda libera as etapas só porque a `queue.json` existe.

## Feature Correlacionada

- **Arquivo de origem:** `features/feat-125-02-marcador-aprovacao-da-spec.md`; hoje, `internal/gate/aprovacao.go` e `internal/pipeline/goal.go` (`goalSpecApproved`).
- **Causa-raiz 1:** `LeGate1DoStatus` usa a primeira linha que o `gate1LinhaRe` reconhece. Linha com o rótulo e valor fora do regex é invisível, e nada depois da primeira reconhecida é lido.
- **Causa-raiz 2:** `goalSpecApproved` trata `AprovacaoMarcada` falso como "sem marcador" e cai no `os.Stat` da `queue.json`.
- **Causa-raiz 3:** `AprovacaoMarcada` lê só os primeiros 64 KiB; um veto depois do corte não é visto.

### Evidência (30/11/2026, `main` `a6df0d8`, programa descartável)

| `status.md` (abaixo do título) | Hoje |
|---|---|
| valor `ajustar o plano`, `ajustar - rever` ou `reprovado`, e depois uma linha `aprovada` | aprovada; `LiberaOBuilder` libera |
| rótulo com `**` antes dos dois-pontos e valor `ajustar`, e depois `aprovada` | aprovada |
| `aprovada`, e depois `ajustar` | aprovada |
| `queue.json` com valor `ajustar`, `pendente` ou `reprovado` | `EnqueueGoalSteps` cria a etapa |
| `queue.json` com `status.md` por link, ou maior que 64 KiB com `ajustar` no fim | cria a etapa |
| `queue.json` sem linha de marcador | cria a etapa (atalho para iniciativa antiga) |

**Alcance em produção:** a leitura tem dois chamadores fora de testes: `EnqueueGoalSteps` (`/toca-ai`) e a `P-26`. `LiberaOBuilder`, `SplitPeloBuilder` (único chamador de `CarregaPlanoAprovado`) e `GravaMarcadorDoGate1` só são chamados por testes. O `Dispatch` normal não lê o marcador (fica com a feat-126-20).

## Comportamento esperado

### Regra proposta

1. **Linha de marcador:** linha que começa (espaços e `**` opcionais) pelo rótulo `Aprovação da spec` ou `Gate 1`, seguido de dois-pontos, com `**` opcional entre o rótulo e eles; sem distinção de maiúsculas. Um BOM no início do arquivo é ignorado.
2. **Cada linha é classificada sozinha:** **aprova** só se o `gate1LinhaRe` atual a reconhece com `aprovada` ou `aprovado`; qualquer outra **veta** (`ajustar`, `pendente` ou valor não reconhecido, inclusive vazio ou na linha seguinte).
3. **Aprovada** é ter ao menos uma linha de marcador e **nenhuma** que vete. A posição não importa; várias aprovações valem.
4. Linha em prosa, item de lista, citação ou título que cite o rótulo não aprova nem veta (como hoje). Não há interpretação de markdown: linha de marcador dentro de bloco de código conta.
5. O regex das escritas de aprovação não muda: nada que hoje não aprova passa a aprovar.

### Contrato da leitura (`internal/gate`)

- `EstadoDoGate1`: `Encontrado` passa a significar "há linha de marcador". `Marcador` é `aprovado` ou o da **primeira linha que veta**: `ajustar`, `pendente` ou `nao_reconhecido`. Campo novo com o número dessa linha.
- Função que lê a iniciativa e devolve estado e erro; `AprovacaoMarcada` passa por ela. O texto da linha não é repassado a mensagens (dado não confiável, `SEG-05`).

| `status.md` | Resultado | Atalho `queue.json` (modo normal) |
|---|---|---|
| ausente | não aprovada | vale, como hoje |
| sem linha de marcador | não aprovada | vale, como hoje |
| só linhas que aprovam | aprovada | não é consultado |
| alguma linha que veta | não aprovada | **não vale** |
| ilegível: link, não regular, erro de leitura, maior que 64 KiB, ou id inválido | erro; não aprovada | **não vale** |

### Chamadores

- `goalSpecApproved` (modo normal): aplica a tabela. Quando há veto, a mensagem de `Awaiting` cita o número da linha.
- `LiberaOBuilder`: caso novo `nao_reconhecido`, com o número da linha; o erro continua `ErrBuilderSemSpecNaPrincipal`.
- `substituirLinhaGate1`: troca a primeira linha de marcador pela nova, **remove as demais que vetam** e mantém as que aprovam. `EhLinhaDaAprovacao` passa a dizer se a linha é de marcador.
- `P-26` e split: sem mudança de código; recebem a regra pela leitura única.

## Coordenação com a iniciativa 126

| Assunto | Neste fix | Fica na 126 |
|---|---|---|
| classificação das linhas e veto | **sim** | herda; a `feat-126-19` precisa aplicar a mesma regra à leitura da principal e do arquivo do fix |
| atalho `queue.json` **com** marcador que veta ou arquivo ilegível | **fecha** | — |
| atalho `queue.json` **sem** marcador, ou sem `status.md` | não muda | `feat-126-20` remove (ADR-0035, D-11) |
| ler da principal; aprovação pelo merge; marcador no arquivo do fix | não | `feat-126-19` |
| `Dispatch`, `ApplySpecVerdict`, modo avançado, `SkipSpecGate` | não | `feat-126-20` |

- **Por que não absorver:** os critérios da 126 estendem a leitura para "ler da principal" e não tratam veto; absorver exigiria mudar spec aprovada (`FLX-01`) e deixaria o defeito aberto até a onda 2, que depende da feat-126-07. A 126 não tem código em construção.
- **Ordem:** a correção entra na `main` antes de a feat-126-19 ser construída. Se a 126-19 ou a 126-20 já tiverem mudado `aprovacao.go` ou `goalSpecApproved`, o Builder para e reporta.
- **Para a 126:** com esta regra, o arquivo de um fix lido como marcador não pode ter linha de exemplo começando pelo rótulo. A linha prevista pela ADR-0035 (`aprovada (vale com o merge…)`) continua aprovando. A 126-20 troca os testes do atalho quando o remover (`COD-04`).

## Medição nos `status.md` deste repositório (30/11/2026)

Regra proposta simulada contra a leitura atual:

| Conjunto | Resultado |
|---|---|
| `main` `a6df0d8`: 45 pastas, 40 `status.md`, o maior com 1008 bytes | 14 com linha de marcador; 14 aprovadas hoje e **14 na regra proposta** |
| várias linhas | só a 106 (3, todas aprovam); a 69 ganha a segunda no PR #321, que também aprova |
| histórico das refs locais: 269 versões de `status.md`, 83 com marcador | 80 aprovadas hoje, 79 na proposta |
| a divergência | 106 em `97b9eb8` (branch, fora da `main`): linha `pendente (fix-106-38)` abaixo de três aprovações |
| `queue.json`: 28 iniciativas | 19 sem linha de marcador (100, 101, 102, 105, 70, 71, 72, 75, 77, 79, 80, 81, 82, 84, 88, 90, 94, 97, 99), que seguem pelo atalho; nenhuma com veto |

Ninguém aprovado hoje na `main` passa a bloqueado. A divergência é o efeito pretendido (decisão D2).

## Modelo do módulo

**Enxuto** (`ARQ-11`): muda a leitura existente em `internal/gate` e os seus chamadores em `internal/pipeline`; sem pacote, comando, flag, estado ou template novo.

## Decisões do projeto aplicadas

- ADR-0033: os dois rótulos e `aprovado`/`aprovada` seguem lidos; nada é regravado em iniciativa existente.
- ADR-0035 (D-8 e D-11): este fix não antecipa a leitura da principal nem remove o atalho para iniciativa sem marcador.
- ADR-0013: o modo avançado continua pelo parecer do barramento.
- ADR-0022: spec e código em PRs separados.
- `DUP-01`, `DUP-06`: a leitura segue numa casa só. `ARQ-02`: `pipeline` importa `gate`, nunca o contrário.
- `FLX-01`: na dúvida, o portão não libera.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| leitura do marcador | `internal/gate/aprovacao.go` | `gate1LinhaRe`, `LeGate1DoStatus`, `AprovacaoMarcada` | **estender** | classificar todas as linhas |
| escrita do marcador | `internal/pipeline/gate1_marcador.go` | `substituirLinhaGate1` troca só a primeira | **estender** | gravar aprovação sem deixar veto |
| motivo do bloqueio | idem, `LiberaOBuilder` | casos `ajustar` e `pendente` | **estender** | caso não reconhecido |
| atalho da fila | `internal/pipeline/goal.go` `goalSpecApproved` | `os.Stat` da `queue.json` | **estender** | só sem marcador |
| arquivo comum | `internal/gate/aprovacao.go` `arquivoRegular` | recusa link | **reusar** | distinguir de ausente |
| caminho do status | `internal/layout` | `InitiativeStatus` | **reusar** | sem caminho montado à mão |
| leitura planejada | iniciativa 126, feat-126-19 e 126-20 | só no plano | **não duplicar** | ver `Coordenação` |

## Arquivos que toca

- `internal/gate/aprovacao.go` e `aprovacao_test.go`.
- `internal/pipeline/gate1_marcador.go`, `goal.go` e os testes dos dois.
- Sem mudança em templates, golden, rules, skills, `sdd/FLOW.md` ou `cmd/`.

## Testes

- Novos no `gate`: `TestMarcadorLinhaNaoReconhecidaVeta` (as linhas da evidência, nos dois rótulos, com LF, CRLF e BOM), `TestMarcadorVetoValeEmQualquerPosicao` (acima e abaixo) e `TestMarcadorVariasAprovacoesSeguemAprovando` (cópias da 106 e da 69 com o #321, mais prosa e lista).
- `TestLeituraDaAprovacaoDaSpecRecusa`: acrescenta arquivo maior que 64 KiB com aprovação no começo.
- Novos no `pipeline`: `TestAtalhoDaFilaSoSemMarcador`, `TestAtalhoDaFilaRecusaStatusIlegivel`, `TestGravacaoResolveVetos`, `TestLiberaOBuilderApontaALinha`, `TestAguardandoApontaALinhaQueVeta`.
- Testes atuais que esperam `Encontrado` falso para linha de lixo com o rótulo passam a exigir não aprovada e `nao_reconhecido` (mais forte, `TST-04`); prosa, lista e citação continuam com `Encontrado` falso.

## Impacto e riscos

- **Bloqueio novo:** valor escrito fora das formas aceitas (ex.: `aprovado;`) numa segunda linha passa a segurar a iniciativa. Saída: corrigir ou apagar a linha citada.
- **`P-26`:** iniciativa com veto deixa de contar como aprovada, então o caso "aprovada sem `plan.md`" não a cobra enquanto o veto existir; spec passada em `--spec` continua cobrada.
- **Continua aberto até a 126:** `queue.json` sem marcador (inclusive criada antes da aprovação); `Dispatch` e modo avançado, que não olham o marcador; leitura da árvore de trabalho.
- **Continua aceito:** texto contrário depois de separador (`aprovada, mas rever`); item de lista ou citação com `ajustar`; rótulo escrito de outra forma (sem acento, ou sem dois-pontos).
- **Versão:** linha 5.3; o comportamento novo entra na nota da versão. Réplica na 6.0 fora do escopo (as branches abertas dela não têm `aprovacao.go`).

## Decisões para o dono

| # | Pergunta | Recomendação |
|---|---|---|
| D1 | Fix próprio agora ou absorver na 126? | **Fix próprio**, antes da feat-126-19 |
| D2 | `ajustar` ou `pendente` de um fix no `status.md` segura a iniciativa inteira? | **Sim**: o marcador é um por iniciativa; até a 126-19 mover o marcador do fix para o arquivo dele, fix pendente se anota sem o rótulo no começo da linha |
| D3 | O atalho `queue.json` sem marcador sai já? | **Não**: 19 iniciativas daqui dependem dele; sai na 126-20 |
| D4 | Valor não reconhecido veta mesmo havendo aprovação válida? | **Sim** (`FLX-01`) |

## Dependências novas

Nenhuma (`SEG-07`, `ARQ-04`).

## Rules e IDs da Constituição Aplicáveis

Rules `sdd-arquitetura.md`, `sdd-codigo-e-testes.md`, `sdd-fluxo-e-portao.md`, `sdd-reuso-e-duplicacao.md`, `sdd-seguranca.md`.
IDs: `FLX-01`, `FLX-08`, `ARQ-01`, `ARQ-02`, `ARQ-04`, `ARQ-11`, `DUP-01`, `DUP-02`, `DUP-06`, `SEG-02`, `SEG-05`, `SEG-07`, `COD-02`, `COD-04`, `TST-01`, `TST-03`, `TST-04`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
[ "$(go test ./internal/gate -list 'TestMarcadorLinhaNaoReconhecidaVeta|TestMarcadorVetoValeEmQualquerPosicao|TestMarcadorVariasAprovacoesSeguemAprovando|TestLeituraDaAprovacaoDaSpecRecusa|TestMarcadorLeAsLinhasReaisDosStatus|TestMarcadorAceitaPeloEPela|TestMarcadorAceitaCRLFEEspacosNoFim|TestMarcadorAceitaEscritasComuns' | grep -o '^Test[A-Za-z0-9]*' | wc -l)" -eq 8 ]
go test ./internal/gate -run 'TestMarcador|TestLeituraDaAprovacaoDaSpecRecusa|TestP26' -count=1

[ "$(go test ./internal/pipeline -list 'TestAtalhoDaFilaSoSemMarcador|TestAtalhoDaFilaRecusaStatusIlegivel|TestGravacaoResolveVetos|TestLiberaOBuilderApontaALinha|TestAguardandoApontaALinhaQueVeta|TestAjusteOuPendenciaAcimaNaoLiberaAAprovacaoAbaixo|TestGoalSpecApprovedPeloStatusDaPrincipal|TestGravacaoSubstituiMarcador' | grep -o '^Test[A-Za-z0-9]*' | wc -l)" -eq 8 ]
go test ./internal/pipeline -run 'TestGravacao|TestGoalSpecApprovedPeloStatusDaPrincipal|TestAprovacaoDaSpecNomeNovoELegado|TestSpecVoltaAPrincipalAntesDoBuilder|TestBuilderNaoComecaSemSpecNaPrincipal|TestMarcadorRespeitaOrcamentoDoStatus' -count=1

# negativo: linha não reconhecida ou veto em qualquer posição não aprova; status.md ilegível não aprova
go test ./internal/gate -run 'TestMarcadorLinhaNaoReconhecidaVeta|TestMarcadorVetoValeEmQualquerPosicao|TestLeituraDaAprovacaoDaSpecRecusa' -count=1
# negativo: a queue.json não libera com marcador que veta nem com status.md ilegível, e o erro aponta a linha
go test ./internal/pipeline -run 'TestAtalhoDaFilaSoSemMarcador|TestAtalhoDaFilaRecusaStatusIlegivel|TestAjusteOuPendenciaAcimaNaoLiberaAAprovacaoAbaixo|TestLiberaOBuilderApontaALinha|TestAguardandoApontaALinhaQueVeta' -count=1

# controle: várias aprovações seguem aprovando e a gravação resolve os vetos
go test ./internal/gate -run 'TestMarcadorVariasAprovacoesSeguemAprovando' -count=1
go test ./internal/pipeline -run 'TestGravacaoResolveVetos' -count=1

# uma leitura só, no gate
[ "$(grep -rlF --include='*.go' --exclude='*_test.go' '(?:Aprovação da spec|Gate 1)' internal cmd | wc -l)" -eq 1 ]
grep -rqF --include='*.go' --exclude='*_test.go' '(?:Aprovação da spec|Gate 1)' internal/gate

# neste repositório a P-26 segue passando
saida="$(go run ./cmd/forge-sdd gate)"
grep -q '✓ \[P-26\]' <<<"$saida"

go vet ./...
go test ./...
```

## Fora do escopo

- Ler o marcador da principal, aprovação pelo merge e marcador no arquivo do fix (feat-126-19).
- Remover o atalho para iniciativa sem marcador, unificar os portões e o modo avançado (feat-126-20).
- Mudar as escritas de aprovação aceitas, interpretar markdown ou regravar `status.md` existente.
- Ligar `LiberaOBuilder`, o split ou a gravação a um comando.
