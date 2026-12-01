# feat-104-19c: handoff do /implementar por pergunta

**Iniciativa:** 104-pipeline-em-subagentes
**Origem:** `fix-104-19` (`fixes/fix-104-19-agente-executa-sozinho.md`), seção "Handoff do `/implementar` por pergunta" do Desenho
**Versão alvo:** 5.3.3-beta
**Status:** review
**Tamanho:** M
**Depende de:** feat-104-19b

## Objetivo

O `/implementar` deixa de executar uma task de cada vez com confirmação entre elas. Um comando novo, `forge queue opcoes [--json]` (o nome `queue handoff` da spec já está ocupado; ver "Colisão de nome"), lista as opções executáveis (features inteiras primeiro, depois as tasks soltas) e as bloqueadas com o motivo. A skill troca o laço "para cada task" por uma pergunta de seleção múltipla; o que foi marcado roda em paralelo, um worktree por unidade, até `builder.max_parallel_tasks`. Feature inteira vira uma branch e um PR em draft com todas as tasks dela. A seleção já é a confirmação.

## Modelo do módulo

**Completo** (`ARQ-11`): cria o domínio `pipeline.OpcoesDeHandoff` em `internal/pipeline/handoff.go`, o subcomando `forge queue opcoes` em `cmd/forge-sdd/queue.go` (fino, só flags e saída) e muda a skill `implementar.md` e seu template. A elegibilidade continua em `queue.EligibleTasks` e `pipeline.PodeComecar` (`DUP-01`).

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/pipeline/handoff.go` (novo) | `OpcoesDeHandoff` e tipos |
| `internal/pipeline/handoff_test.go` (novo) | testes de domínio dos critérios |
| `cmd/forge-sdd/queue.go` | subcomando `opcoes` com `--json`, ao lado de `queue next --batch` (`:94`); o `queue handoff` depreciado (`:353`) não muda |
| `cmd/forge-sdd/queue_opcoes_test.go` (novo) | `TestQueueOpcoesJSON` |
| `.agents/skills/sdd-build/references/implementar.md` | seção 1 sem "aguarde confirmação" (`:12`); seção 3 (`:26-31`) vira a pergunta de handoff |
| `internal/scaffold/templates/.agents/skills/sdd-build/references/implementar.md.tmpl` | espelho |
| `internal/scaffold/testdata/golden/**` | golden (`TST-02`) |
| `internal/scaffold/*_test.go` | `TestImplementarSemConfirmacaoEntreTasks` |

### Contrato

```go
// OpcaoHandoff é uma unidade que o agente pode executar de uma vez.
type OpcaoHandoff struct {
    ID     string   // feat-... / fix-... (feature inteira) ou task_id (task solta)
    Titulo string
    Tasks  []string // task_ids cobertos
}

// Bloqueio é uma task ou feature que não pode começar, com o motivo ("espera <id> mesclada").
type Bloqueio struct {
    ID     string
    Motivo string
}

type Handoff struct {
    Features   []OpcaoHandoff `json:"features"`
    Tasks      []OpcaoHandoff `json:"tasks"`
    Bloqueadas []Bloqueio     `json:"bloqueadas"`
}

// OpcoesDeHandoff compõe queue.EligibleTasks com PodeComecar. Feature é executável só se nenhuma
// task dela tem dependência externa não mesclada. A ordem segue a posição na fila.
func OpcoesDeHandoff(q queue.Queue, estados map[string]string) Handoff
```

O Builder pode ajustar nomes e assinatura mantendo a composição (sem reimplementar o DAG).

### Skill

- Rode `forge queue opcoes --json`. Faça uma `AskUserQuestion` com `multiSelect` (ou o equivalente da CLI do agente): features inteiras primeiro, depois tasks soltas. Bloqueadas não são opção, ou aparecem como "(bloqueada: espera X)" sem poder ser marcadas. O Claude limita a 4 opções por pergunta: use até 4 perguntas e pagine por feature.
- O que foi marcado roda em paralelo (subagentes ou workers em segundo plano, conforme a linha **Quem executa** da rule), até `builder.max_parallel_tasks`, um worktree por unidade, sem perguntar entre uma task e outra. Cada PR passa por Camada A e Camada B.

### Colisão de nome (desvio da spec, confirmar com o dono)

A spec `fix-104-19` pede `forge queue handoff`, mas esse subcomando já existe em `cmd/forge-sdd/queue.go:353`, depreciado pela ADR-0021 (transfere artefato entre estações, com `--from`, `--to` e `--id`) e listado em `internal/deprecation/deprecation.go:44`. A ADR-0021 (d) exige ADR própria para remover um item depreciado, e reusar o nome com outro significado quebraria quem ainda usa as flags antigas. Por isso esta feature usa `forge queue opcoes`, sem ADR nova. Se o dono preferir manter `queue handoff`, a alternativa é uma ADR que remove o comando depreciado (e a entrada do catálogo) antes desta feature; aí só os nomes do comando e do teste desta spec mudam.

### Colisão com a fix-104-17

A `fix-104-17` também toca `cmd/forge-sdd/queue.go`; quem mesclar depois rebaseia por merge da `main`, sem force. Quando a 17 estiver mesclada, a ordem segue a prioridade dela.

## Decisões do projeto aplicadas

- `ADR-0021` (d): o `queue handoff` depreciado não é removido nem reaproveitado sem ADR própria.
- `FLX-01`: a seleção do humano é a confirmação; Conferência 2, `gh pr ready` e merge seguem do dono.
- `FLX-02` e `ADR-0022`: uma branch e um PR em draft por feature, a partir da principal; "feature inteira" produz exatamente isso.
- `FLX-06` e `FLX-08`: Camada A e Camada B em cada PR.
- `ADR-0016` e `ADR-0034 D-7`: um escritor por cópia de trabalho; paralelo só em worktrees isolados.
- `ADR-0015 D-4`: um worktree por subagente paralelo.
- `DUP-01`: elegibilidade em `queue.EligibleTasks` e `pipeline.PodeComecar`; `OpcoesDeHandoff` só compõe.
- `ARQ-01`, `ARQ-02` e `ARQ-10`: domínio em `internal/pipeline`; `cmd` só imprime.
- `TST-02`: template alterado atualiza o golden.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Tasks prontas para paralelizar | `queue.EligibleTasks`, `forge queue next --batch` (`cmd/forge-sdd/queue.go:94`) | DAG; dependência = `approved` | reusar | `OpcoesDeHandoff` compõe sobre ele |
| Dependência mesclada | `internal/pipeline/onda.go:46` `PodeComecar` (`ErrDependenteSemPredecessora`) | existe | reusar | Bloqueia no handoff com o motivo |
| Paralelismo e worktrees | `builder.max_parallel_tasks` (`internal/config/forge.go:114`), `forge pipeline worktree add` | existe | reusar | Teto e isolamento do paralelo |
| Agrupamento por feature | `internal/pipeline` | não há opção "feature inteira" | criar | `internal/pipeline/handoff.go` |
| Subcomandos da fila | `cmd/forge-sdd/queue.go` | `next`, `enqueue`, `complete`, `review` | estender | `queue opcoes` fica sob `queue`, sem topo novo (`ARQ-06`) |
| Nome `queue handoff` | `cmd/forge-sdd/queue.go:353`, `internal/deprecation/deprecation.go:44`, ADR-0021 | subcomando depreciado com outro significado | reusar | O catálogo de depreciados fica como está; remover exige ADR própria (ADR-0021 d), então o comando novo usa outro nome |
| Laço da skill | `implementar.md:26-31` e template | "para cada task", uma de cada vez | estender | Vira a pergunta de handoff |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`FLX-01`, `FLX-02`, `FLX-06`, `FLX-08`, `DUP-01`, `DUP-02`, `ARQ-01`, `ARQ-02`, `ARQ-06`, `ARQ-10`, `ARQ-11`, `COD-03`, `COD-05`, `TST-01`, `TST-02`, `TST-03`.

Rules: `sdd-fluxo-e-portao`, `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
grep -F 'forge queue opcoes' .agents/skills/sdd-build/references/implementar.md internal/scaffold/templates/.agents/skills/sdd-build/references/implementar.md.tmpl
grep -F 'feature inteira' .agents/skills/sdd-build/references/implementar.md internal/scaffold/templates/.agents/skills/sdd-build/references/implementar.md.tmpl
go test ./internal/pipeline -list 'TestOpcoesDeHandoffOfereceFeatureInteira' | grep -F 'TestOpcoesDeHandoffOfereceFeatureInteira'
go test ./internal/pipeline -run 'TestOpcoesDeHandoffOfereceFeatureInteira' -count=1
# negativo: task com dependência não mesclada não é oferecida como executável
go test ./internal/pipeline -list 'TestOpcoesDeHandoffNaoOfereceDependenciaNaoMesclada' | grep -F 'TestOpcoesDeHandoffNaoOfereceDependenciaNaoMesclada'
go test ./internal/pipeline -run 'TestOpcoesDeHandoffNaoOfereceDependenciaNaoMesclada' -count=1
go test ./cmd/forge-sdd -list 'TestQueueOpcoesJSON' | grep -F 'TestQueueOpcoesJSON'
go test ./cmd/forge-sdd -run 'TestQueueOpcoesJSON' -count=1
# negativo: a skill não pede confirmação entre uma task e outra
go test ./internal/scaffold -list 'TestImplementarSemConfirmacaoEntreTasks' | grep -F 'TestImplementarSemConfirmacaoEntreTasks'
go test ./internal/scaffold -run 'TestImplementarSemConfirmacaoEntreTasks' -count=1
go test ./internal/scaffold -run 'TestGoldenInit' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** fila com a feature A (tasks a1, a2) e a feature B (b1 depende de a2, ainda não mesclada). `OpcoesDeHandoff` devolve A em `features`, não devolve B nem b1 como executáveis, e lista b1 em `bloqueadas` com motivo `espera a2 mesclada`.
