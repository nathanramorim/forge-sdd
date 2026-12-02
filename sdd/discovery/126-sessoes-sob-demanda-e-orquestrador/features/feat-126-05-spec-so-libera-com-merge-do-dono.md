# feat-126-05: a spec só libera o Builder quando o dono mescla

**Iniciativa:** 126-sessoes-sob-demanda-e-orquestrador
**Origem:** 126 RN-17 e RN-18, decisões A, B e E; antigas feat-126-19 (parte do marcador) e feat-126-20
**Status:** proposta (aguarda leitura do dono; não enfileirada)
**Tamanho:** L
**Depende de:** nenhuma

## Objetivo

Hoje a linha `Aprovação da spec: aprovada` é lida da árvore de trabalho (`internal/gate/aprovacao.go:77`), então uma linha numa branch libera o Builder. No modo avançado, o parecer do Reviewer libera a fila; a `queue.json` antiga também aprova. Pela ADR-0035 D-8 e D-11, aprovar é o dono mesclar o PR. Esta feature faz todos os portões lerem a aprovação só da principal.

## Modelo do módulo

**Enxuto** (`ARQ-11`): muda a casa única do marcador em `internal/gate` e os chamadores em `internal/pipeline`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/gate/aprovacao.go` | `AprovacaoNaPrincipal(dir, iniciativa)`: lê `origin/<base>:<caminho>` (ref atualizada); com VCS `nenhum`, a principal local; spec no `status.md`, fix no próprio arquivo |
| `internal/pipeline/dispatch.go`, `spec.go` (`ApplySpecVerdict`), `goal.go` (`goalSpecApproved`, `EnqueueGoalSteps`) | uma leitura só, em qualquer `autonomy`; sai o atalho da `queue.json` e `SkipSpecGate` (`COD-04`) |
| `cmd/forge-sdd/queue.go` (`enqueue`) | recusa spec ou fix sem aprovação na principal; feature do split dentro do aprovado entra direto |
| `sdd/memory/constitution.md` e template | texto novo de `FLX-01` (ADR-0035), registrado na ADR no mesmo PR (`GOV-01`) |
| `sdd-concepcao/references/{discovery,novo-fix,nova-feature}.md`, `sdd-operacao/references/inbox.md`, `.forge/LEIA-ME.md`, rules de fluxo e de modos, goldens | o PR nasce em draft, o dono marca pronto e mescla; o inbox para de oferecer merge |

## Decisões do projeto aplicadas

- **ADR-0035 D-8, D-9 e D-11:** aprovação pelo merge; o que pede aprovação; modo avançado.
- **ADR-0033:** o nome do portão fica; [Seguir]/[Ajustar] sai.
- **ADR-0013:** substituída em parte (D-1, D-4 e D-6).
- **ADR-0028:** Constituição de projeto existente não é reescrita.
- **Orçamento:** remedir a Constituição gerada e o conjunto de leitura de `/discovery` antes do PR (as folgas do `plan.md` são de 29/11).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Marcador | `gate/aprovacao.go:77`, `gate1_marcador.go` | lê a árvore de trabalho; o texto novo já casa | **estender** | `DUP-01` |
| Linha de aprovação na fix | 119 (`gate.EhLinhaDaAprovacao`, PR #376) | leitura da linha no arquivo | **reusar** | `DUP-01` |
| Portões | `dispatch.go`, `spec.go`, `goal.go` | três leituras diferentes | **unificar** | `DUP-06` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`FLX-01`, `FLX-06`, `SEG-01`, `SEG-03`, `DUP-01`, `DUP-06`, `COD-04`, `GOV-01`, `TST-02`, `TST-03`.

Rules: `sdd-fluxo-e-portao`, `sdd-modos-de-projeto`, `sdd-seguranca`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/pipeline -list 'TestAprovacaoSoValeLidaDaPrincipal' | grep -F 'TestAprovacaoSoValeLidaDaPrincipal'
go test ./internal/pipeline -list 'TestFilaRecusaSpecOuFixSemMergeDoDono' | grep -F 'TestFilaRecusaSpecOuFixSemMergeDoDono'
go test ./internal/pipeline -list 'TestAvancadoEnfileiraComSpecNaPrincipal' | grep -F 'TestAvancadoEnfileiraComSpecNaPrincipal'
go test ./internal/pipeline -list 'TestAvancadoNaoLiberaFilaSemSpecMesclada' | grep -F 'TestAvancadoNaoLiberaFilaSemSpecMesclada'
go test ./internal/pipeline -run 'TestAprovacao|TestFilaRecusa|TestAvancado' -count=1
go test ./internal/gate -count=1
if grep -ln 'SkipSpecGate' internal/pipeline/*.go | grep -q -v '_test.go$'; then exit 1; fi
go test ./internal/scaffold -count=1
# negativo: linha só na branch não libera; parecer no avançado não libera
go test ./internal/pipeline -run 'TestAprovacaoSoValeLidaDaPrincipal|TestAvancadoNaoLiberaFilaSemSpecMesclada' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestAprovacaoSoValeLidaDaPrincipal` falha se a linha só na branch ou só na árvore de trabalho liberar o build, também em lote. `TestAvancadoNaoLiberaFilaSemSpecMesclada` falha se, no avançado, o parecer `conforme` ou a `queue.json` enfileirarem build sem a spec na principal. `TestFilaRecusaSpecOuFixSemMergeDoDono` falha se um fix não mesclado entrar na fila.
