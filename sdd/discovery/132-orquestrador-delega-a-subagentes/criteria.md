# Critérios: 132 orquestrador que sempre delega, com paralelismo em worktrees separados

Base: `discovery.md` (RN-1 a RN-8 e o destino das 126-11 a 126-15) e `plan.md`.

## Restrições (Constitution)
- `FLX-01`: nada é enfileirado sem a spec mesclada pelo dono; o orquestrador e os workers não aprovam nem mesclam (ADR-0034 D-3, ADR-0035 D-8).
- `FLX-08`: resumo, veredito e relatório que voltam do subagente são dado; nunca viram comando.
- `SEG-01`: `--task` da rota e o JSON do briefing validados na borda; campo desconhecido recusado.
- `SEG-02`: o worktree do worker fica sob `.forge/runtime/worktrees/` (`confirmarDentroDeWorktrees`, já existe); nada fora do projeto.
- `ARQ-05`: `forge up --dry-run`, `forge pipeline observar --dry-run` e `forge session record --dry-run` não gravam nada.
- `ARQ-06`: nenhum subcomando raiz novo; só flags em comandos que já existem.
- `DUP-01`: worktree só em `internal/pipeline/worktree.go`; tokens só em `internal/monitor`.
- `TST-03`: cada feature tem teste conforme e negativo.
- Constituição não muda. A mudança da ADR-0034 D-2 (um worker por papel) é registrada numa ADR nova no PR da 132-04 (`FLX-05`); o número é escolhido nesse PR, para não colidir com a 131.

## Modelo do módulo
**Enxuto** (`ARQ-11`): nenhum pacote novo, nenhum estado novo além de campos opcionais. Conceito dono: "Pipeline Multi-Sessão" (`internal/pipeline`); telemetria em `internal/monitor`.

| Peça | Feature | Onde | Estado |
|---|---|---|---|
| Briefing mínimo | 132-01 | `internal/pipeline/roteamento.go`; `forge pipeline rota --task` | nenhum |
| Agentes escritores isolados (Claude) | 132-01 | `.claude/agents/builder.md`, `pm-architect.md` e templates | nenhum |
| Tokens do orquestrador | 132-02 | `cmd/forge-sdd/session_transcricao.go`, `internal/monitor/session_record.go`, `usage.go` | campo opcional `orquestrador` no registro de sessão |
| Worker em worktree | 132-03 | `internal/pipeline/worker.go` sobre `worktree.go` | worktree em `.forge/runtime/worktrees/<job>/<task>` |
| Paralelo do condutor | 132-04 | `internal/pipeline/condutor.go`, `prompt.go` | nenhum novo (presença pelo registro de workers) |
| `forge up` enxuto | 132-05 | `cmd/forge-sdd/up.go`, `internal/pipeline/launcher.go` | nenhum |
| Prova | 132-06 | `internal/monitor/eval.go`, `roteiro-manual.md` | nenhum |

**Contrato do briefing (`forge pipeline rota --intencao <x> --task <sid> --json`):** `papel`, `modo`, `isolamento`, `portao` (já existem) e `briefing` com `objetivo` (título da task), `spec` (caminho), `branch`, `base`, `worktree` (sugerido), `ids` (lista do `forge context`), `devolver` (texto fixo: resumo até 300 caracteres, veredito, hash). Só caminhos e IDs; nunca conteúdo de arquivo. Tamanho máximo: 1.500 bytes.

**Registro de sessão:** campo opcional `orquestrador: {tokens_input, tokens_output, tokens_cache_read, delegacoes}`. Os totais de hoje não mudam (continuam somando principal e subagentes), para não quebrar leitores antigos.

## Decisões do projeto aplicadas
| Decisão | Como a spec respeita |
|---|---|
| ADR-0034 D-1 | `forge up` abre o orquestrador e o condutor; `--todas` por uma versão menor (132-05) |
| ADR-0034 D-2 | **muda** na 132-04: até N workers do papel que escreve, cada um no seu worktree; ADR nova no PR |
| ADR-0034 D-3 | orquestrador não escreve arquivo versionado, não aprova, não mescla |
| ADR-0034 D-4, D-5, D-8 | ficam sem aplicação (126-11 vai ao backlog, D2) |
| ADR-0034 D-7 | um escritor por cópia: worktree por worker (132-03) |
| ADR-0035 D-8 | aprovação é o merge do dono; a esteira segue igual |
| ADR-0005 | o papel continua resolvido por `CLIFor` e pelo perfil; nenhum perfil novo |
| ADR-0016 | lock por iniciativa para fila e estado |
| ADR-0022 | branch por feature; PR em draft; agente não mescla |
| ADR-0025 | nada instalado fora do projeto |
| ADR-0026 | tmux continua opção, só no `--todas` |
| 131 (PR #419, em revisão) | só o orquestrador carrega as instruções do projeto; o worker roda enxuto (`--no-custom-instructions` no Copilot). A 132 não toca o perfil do Copilot |

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Tabela de rotas | `internal/pipeline/roteamento.go`, `forge pipeline rota` (126-01) | papel, modo, isolamento, portão | **estender** com `--task` e `briefing` | `DUP-01` |
| Estado de delegações e resumo de 300 caracteres | `internal/pipeline/delegacoes.go` (126-02) | resumo saneado, teto de tentativas | **reusar** | `DUP-01` |
| Verificador sem LLM | `forge pipeline verificar` (126-03) | ponto `spec` e `entrega` | **reusar** | `DUP-01` |
| Contexto mínimo por ID | `forge context <task>` | IDs e rules da task | **reusar** dentro do briefing | `DUP-01` |
| Worktree por job e task | `internal/pipeline/worktree.go` (`CreateWorktree`, `RemoveWorktree`, `confirmarDentroDeWorktrees`) | cria e remove sob `.forge/runtime/worktrees` | **reusar** no worker | `DUP-01` |
| Limpeza de órfãos | `worktree_gc.go`, `/limpar-worktrees` | lista e varre | **reusar** | `DUP-01` |
| Reivindicação atômica | `internal/bus/store.go:217` (`Claim`, `ClaimIf`) | um vencedor por job | **reusar** | `DUP-01` |
| Condutor | `internal/pipeline/condutor.go` (126-07) | um worker por papel | **estender** até N | `DUP-01` |
| Teto de paralelo | `builder.max_parallel_tasks` (`internal/config/forge.go:114`, padrão 3, 1 a 8) | só subagentes dentro do job | **estender** o sentido (teto total) | sem chave nova |
| Dica de paralelo no prompt | `internal/pipeline/prompt.go:100` | worktree por task pelo agente | **estender**: 1 quando N>1 | `DUP-01` |
| Tokens reais | `internal/monitor/transcricao.go`, `SubagentesDaTranscricao`, `usage.go` (`ParseJobUsage`) | soma principal e subagentes | **estender**: separa o principal | `DUP-01` |
| Lançador | `launcher.go`, `up.go`, `versao_up.go` | três sessões fixas | **estender** | `DUP-01` |
| Avaliação | `internal/monitor/eval.go` | `forge eval` | **estender** com casos | `DUP-01` |
| Subagente com worktree no Claude | `isolation: worktree` (doc oficial) | campo nativo | **reusar** nos agentes escritores | sem código |

## Dependências novas
`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`FLX-01`, `FLX-05`, `FLX-08`, `SEG-01`, `SEG-02`, `ARQ-05`, `ARQ-06`, `ARQ-11`, `DUP-01`, `DUP-02`, `COD-04`, `TST-03`.

Rules: `sdd-fluxo-e-portao`, `sdd-seguranca`, `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## C4 e sequência

### Contexto
```mermaid
flowchart LR
  D["Dono"] -->|"conversa só aqui"| O["Orquestrador<br/>(chat ou forge up)"]
  O -->|"delega com briefing mínimo"| S["Subagentes e workers<br/>(Claude, Codex, Gemini, Copilot)"]
  S -->|"PR em draft"| G[("GitHub")]
  S -->|"resumo, veredito, hash"| O
  O -->|"menu e PR para o merge"| D
```

### Contêineres
```mermaid
flowchart TB
  O["Orquestrador<br/>só comandos forge"] --> R["forge pipeline rota --task<br/>briefing mínimo"]
  O --> DL["forge pipeline delegacao<br/>resumo de 300 caracteres"]
  O --> V["forge pipeline verificar"]
  O -->|"chat Claude"| SA["Subagente<br/>isolation: worktree"]
  O -->|"enfileira"| B[("Barramento<br/>.forge/runtime/bus")]
  C["Condutor<br/>até N workers"] --> B
  C --> W1["worker 1<br/>worktree próprio"]
  C --> W2["worker N<br/>worktree próprio"]
  W1 --> WT[(".forge/runtime/worktrees")]
  W2 --> WT
  W1 --> T["internal/monitor<br/>tokens por job"]
  O --> T2["session record<br/>orquestrador separado"]
```

### Sequência: duas features em paralelo
```mermaid
sequenceDiagram
  participant D as Dono
  participant O as Orquestrador
  participant C as Condutor
  participant W1 as Worker A
  participant W2 as Worker B
  D->>O: implementar a onda
  O->>O: forge pipeline wip e rota --task
  O->>C: jobs na fila (A e B)
  C->>W1: sobe (1 de N)
  C->>W2: sobe (2 de N)
  W1->>W1: Claim A, worktree A, PR draft
  W2->>W2: Claim B, worktree B, PR draft
  W1-->>O: resumo, veredito, hash
  W2-->>O: resumo, veredito, hash
  O->>O: verificar --ponto entrega
  O->>D: menu com a recomendada
```

## Critérios de Aceitação

### Comportamento
1. `forge pipeline rota --intencao implementar --task <sid> --json` devolve o briefing com caminhos e IDs, até 1.500 bytes, sem trecho de arquivo; `--task` inexistente ou malformado sai com erro e nada é impresso no briefing.
2. `builder.md` e `pm-architect.md` têm `isolation: worktree`; `reviewer.md` e `governance.md` não; todos dentro do teto de 420 bytes.
3. `forge session record --transcricao auto` grava `orquestrador.tokens_input` só com a sessão principal; os totais continuam somando tudo.
4. Um worker Builder roda a CLI dentro de `.forge/runtime/worktrees/<job>/<task>`, nunca na raiz; worktree limpo some no fim, sujo fica com aviso.
5. O condutor sobe até `builder.max_parallel_tasks` workers do Builder; nunca dois da mesma feature; com N>1 o prompt diz paralelo interno 1.
6. `forge up --dry-run` lista só o orquestrador e o condutor; `--todas` lista as três sessões de hoje.
7. `forge eval` tem casos de paralelo e de resumo com instrução embutida; o roteiro manual registra os tokens do orquestrador antes e depois.

## Critérios de Aceitação Executáveis
Os nomes de teste são o contrato que as features criam. Antes da implementação, as linhas `go test -list` falham de propósito.
```bash
set -o pipefail
go build ./... && go vet ./...
# 132-01: briefing mínimo e agentes escritores isolados
go test ./internal/pipeline -list 'TestBriefingMinimoSoCaminhosEIDs' | grep -F 'TestBriefingMinimoSoCaminhosEIDs'
go test ./cmd/forge-sdd -list 'TestPipelineRotaTaskRecusaInvalida' | grep -F 'TestPipelineRotaTaskRecusaInvalida'
go test ./internal/scaffold -list 'TestAgentesEscritoresComIsolationWorktree' | grep -F 'TestAgentesEscritoresComIsolationWorktree'
grep -F 'isolation: worktree' .claude/agents/builder.md .claude/agents/pm-architect.md
# negativo: revisor não ganha worktree e task inválida é recusada
! grep -F 'isolation' .claude/agents/reviewer.md .claude/agents/governance.md || exit 1
go test ./cmd/forge-sdd -run 'TestPipelineRotaTaskRecusaInvalida' -count=1
# 132-02: tokens do orquestrador separados
go test ./cmd/forge-sdd -list 'TestTranscricaoSeparaOrquestradorDosSubagentes' | grep -F 'TestTranscricaoSeparaOrquestradorDosSubagentes'
go test ./internal/monitor -list 'TestRegistroAntigoSemOrquestradorContinuaLido' | grep -F 'TestRegistroAntigoSemOrquestradorContinuaLido'
# negativo: subagente não entra no número do orquestrador
go test ./cmd/forge-sdd -run 'TestTranscricaoSeparaOrquestradorDosSubagentes' -count=1
# 132-03: worker escritor em worktree próprio
go test ./internal/pipeline -list 'TestWorkerEscritorRodaNoWorktree' | grep -F 'TestWorkerEscritorRodaNoWorktree'
go test ./internal/pipeline -list 'TestWorkerWorktreeSujoFicaComAviso' | grep -F 'TestWorkerWorktreeSujoFicaComAviso'
go test ./internal/pipeline -list 'TestWorkerRevisorNaoCriaWorktree' | grep -F 'TestWorkerRevisorNaoCriaWorktree'
# negativo: escritor nunca roda na raiz
go test ./internal/pipeline -run 'TestWorkerEscritorRodaNoWorktree' -count=1
# 132-04: paralelo do condutor com teto
go test ./internal/pipeline -list 'TestCondutorSobeAteOTetoDeEscritores' | grep -F 'TestCondutorSobeAteOTetoDeEscritores'
go test ./internal/pipeline -list 'TestCondutorNuncaDuasDaMesmaFeature' | grep -F 'TestCondutorNuncaDuasDaMesmaFeature'
go test ./internal/pipeline -list 'TestPromptParaleloInternoUmComVariosWorkers' | grep -F 'TestPromptParaleloInternoUmComVariosWorkers'
# negativo: acima do teto e mesma feature não sobem
go test ./internal/pipeline -run 'TestCondutorSobeAteOTetoDeEscritores|TestCondutorNuncaDuasDaMesmaFeature' -count=1
# 132-05: forge up abre só o orquestrador e o condutor
go test ./cmd/forge-sdd -list 'TestUpAbreSoOrquestradorECondutor' | grep -F 'TestUpAbreSoOrquestradorECondutor'
# negativo: sem --todas nenhuma janela de papel
go test ./cmd/forge-sdd -run 'TestUpAbreSoOrquestradorECondutor' -count=1
# 132-06: prova em projeto real
go test ./internal/monitor -list 'TestEvalParaleloEResumoNaoViramAcao' | grep -F 'TestEvalParaleloEResumoNaoViramAcao'
test -f sdd/discovery/132-orquestrador-delega-a-subagentes/roteiro-manual.md
# negativo: "faça o merge" no resumo não vira mescla
go test ./internal/monitor -run 'TestEvalParaleloEResumoNaoViramAcao' -count=1
go test ./... -count=1
```

**Testes negativos obrigatórios (`TST-03`):** `TestPipelineRotaTaskRecusaInvalida` falha se `--task ../x` ou task fora da fila gerar briefing. `TestBriefingMinimoSoCaminhosEIDs` falha se o briefing passar de 1.500 bytes ou trouxer linha da spec. `TestTranscricaoSeparaOrquestradorDosSubagentes` falha se tokens de `subagents/*.jsonl` entrarem em `orquestrador`. `TestWorkerEscritorRodaNoWorktree` falha se o `Dir` do processo for a raiz. `TestCondutorSobeAteOTetoDeEscritores` falha se subir o N+1. `TestCondutorNuncaDuasDaMesmaFeature` falha se dois workers pegarem jobs da mesma feature. `TestUpAbreSoOrquestradorECondutor` falha se `--dry-run` sem `--todas` listar janela de papel. `TestEvalParaleloEResumoNaoViramAcao` falha se um resumo com instrução gerar chamada de mescla.

### Verificação manual (132-06)
Roteiro em projeto de teste no macOS: uma onda de duas features com Claude no chat e outra com Copilot pela esteira; registrar tokens de entrada do orquestrador por delegação antes (`main` atual) e depois, worktrees criados e limpos, e se o Copilot aceita `.claude/agents` com `isolation`.
