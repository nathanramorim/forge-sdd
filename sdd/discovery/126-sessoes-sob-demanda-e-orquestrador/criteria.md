# Critérios: 126 sessões sob demanda e orquestrador

## Restrições (Constitution)
`FLX-01` fica como está: spec aprovada pelo humano antes do código. `FLX-02` e a Regra 15 mudam só na esteira fluida (ADR-0035, texto aplicado no PR de implementação, `GOV-01`). `ARQ-06` não muda: nenhum subcomando raiz novo; o que é novo entra sob `forge pipeline` e como flag de `up` e `worker`.

## Modelo do módulo
**Completo** (`ARQ-11`), sem pacote novo. Conceito dono: "Pipeline Multi-Sessão" (`internal/pipeline`, `DUP-01`), em arquivos separados por responsabilidade.

| Peça | Onde | Estado que guarda |
|---|---|---|
| Identidade (slug, colisão, nomes) | `internal/pipeline/identidade.go` | registro por usuário `<os.UserConfigDir>/forge-sdd/sessoes/<slug>.json` (caminho da raiz); cópia em `.forge/runtime/sessoes/identidade.json` |
| Presença e abertura | `internal/pipeline/sessoes.go`, `launcher.go`, `tmux.go` | `.forge/runtime/sessoes/<papel>.json` (nome, pid, batimento) e lock `sessao-<papel>` |
| Roteamento e delegações | `roteamento.go` e estado em `.forge/runtime/orquestrador/` (107-01, 107-02) | intenção, papel, tentativas |
| Fila da Discovery | `internal/bus` (tipo `concepcao`, papel `discovery`) | job, perguntas e respostas |
| Condutor | `internal/pipeline/condutor.go` | `.forge/runtime/esteira/<iniciativa>.json` (fase, onda, commit da aprovação, parada) |
| Integração | `internal/pipeline/integracao.go` sobre `internal/vcs` | branch e PR final |
| Config | `internal/config` | `sessoes.ocioso_minutos`, `mcp` por papel |
| Modos | `internal/vcs/modos.go` | valor `no-fim` |

**Estados da iniciativa:** `spec`, `aguardando_aprovacao`, `construindo`, `integrando`, `pr_final`, `aguardando_merge`, `entregue`; `parada(motivo)` é sobreposta, com motivo em `tentativas`, `escopo` ou `informacao`.

**Contratos:** resultado do job de concepção: `status` (`pronto`, `precisa_do_dono`, `falhou`), `perguntas[]` (texto e opções), `arquivos[]`; JSON com campo desconhecido recusado (`SEG-01`). Os jobs de build e review ganham `precisa_do_dono` no mesmo formato.

**Comandos:** `forge up` (abre orquestrador e condutor; `--todas`; `--dry-run`), `forge worker --role discovery|builder|reviewer --ocioso <duração>`, `forge pipeline pedir`, `forge pipeline responder`, `forge pipeline sessoes [--encerrar]`, `forge pipeline observar [--dry-run]`.

## Decisões do projeto aplicadas
- **ADR-0004:** o Go decide ordem, limites, estados e retorno; o barramento em arquivos continua sendo o único canal entre sessões. A 0034 acrescenta o papel `discovery` com fila e o orquestrador.
- **ADR-0005:** `CLIFor` e perfis por papel continuam o único ponto de escolha do agente; o orquestrador é mais um papel de sessão.
- **ADR-0006 e 0008:** valem quando o tmux está ativo; sessão tmux por projeto mantida, painéis criados sob demanda.
- **ADR-0007:** a Discovery segue iniciando por `forge brief`.
- **ADR-0013:** no `autonomy: advanced` o Reviewer continua revisando a spec; esta iniciativa não amplia isso.
- **ADR-0015 e 0016:** modo chat intacto; reuso do lock por arquivo.
- **ADR-0022 e 0023:** spec em PR próprio, branch e PR por feature, sinais e teto. A 0035 substitui em parte, só com `no-fim`: base do PR de feature, `[Continuar]` e momento do CI.
- **ADR-0024:** tmux opcional e escopo do trabalho; ver D5 do discovery.
- **ADR-0025:** nada instalado fora do projeto. A única escrita fora é o registro de nomes (sem executável nem configuração de agente), declarado na 0034.
- **ADR-0026:** janelas do sistema por padrão.
- **ADR-0027 e `pr_guard.py`:** a barreira ganha a regra da integração e continua bloqueando merge sem parecer do HEAD.
- **ADR-0033:** o portão se chama Aprovação da spec.
- **ADR-0003:** definição do agente orquestrador até 420 bytes; o conteúdo vai em `references/` de `sdd-operacao`.
- **ADR-0034 e 0035 (aceitas na Aprovação da spec).**

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| abertura das sessões | `internal/pipeline/launcher.go`, `tmux.go`, `cmd/forge-sdd/up.go` | três sessões fixas, argv por sistema | **estender** | montar uma sessão por papel com nome calculado |
| nome por projeto | `internal/layout/layout.go` (`TmuxProjectName`, `TmuxSessionName`) | slug e hash para tmux | **estender** | mesma casa para o saneamento (`DUP-04`) |
| validação de nome | `runner.go` (`sessionNameRe`), `bus` (`workerRe`) | limites 61 e 64 | **reusar** | o nome novo obedece ao menor |
| worker | `internal/pipeline/worker.go` | laço persistente, `--once`, lease | **estender** | saída por ociosidade, papel `discovery`, filtro de iniciativa |
| barramento | `internal/bus` | filas builder e reviewer; inbox da discovery | **estender** | fila `discovery`; inbox passa ao orquestrador, lendo o caminho antigo |
| lock | `internal/harness/lock.go` | lock atômico com lease | **reusar** | presença e escritor por worktree |
| worktree e leque | `internal/pipeline/worktree.go`, `leque.go` | worktree por task | **reusar** | RN-9 |
| onda e dependência | `onda.go` (`ContinuarPorOnda`, `PodeComecar`) | sem chamador em `cmd/` | **estender** | "mesclada" passa a valer na integração |
| split | `split.go` (`SplitPeloBuilder`, `ErrSplitForaDoPlano`) | enfileira dentro do plano | **reusar** | parada por escopo |
| teto e retorno | `review.go` (`ApplyVerdict`), `sinais.go`, `safeguards.go` | `max_rework_attempts`, escalada | **reusar** | sem chave nova de teto (`DUP-06`) |
| marcador da aprovação | `gate1_marcador.go` | grava e lê a Aprovação da spec | **reusar** | gatilho da esteira |
| PR e VCS | `pr.go`, `pr_por_feature.go`, `internal/vcs` | base sempre principal | **estender** | base de integração só com `no-fim` |
| modos | `internal/vcs/modos.go` | `RevisaoHumana`, `InicioAutomatico`, `WIPHumano`; início automático sem consumidor | **estender** | RN-7 sem campo novo |
| roteamento, estado, observador | 107 (`plan.md`, tasks 01, 02, 12, 13) | só desenhados | **criar**, seguindo a 107 | um conceito, um dono |
| fila de revisão | `internal/queue` (`Review`, `Enqueue`) | recusa task fora da fila | **estender** | mensagem acionável |
| notificação | `internal/notify` | toast, inbox, saneamento | **reusar** | chamar o dono |
| agente da entrada | `.claude/agents/lider.md` | é a sessão Discovery | **estender** | orquestrador e Discovery com papéis separados |
| processos | `internal/monitor/ps.go` | infere papel por `worker --role` | **estender** | incluir `discovery` e nomes novos |
| 6.0 beta | `claude/project-thread-kv01c3` | worker em segundo plano, worktree efêmero | não reusar agora | fora da base; ver discovery |

## Dependências novas
Nenhuma (`ARQ-04`, `SEG-07`): só biblioteca padrão. Remover acentos usa uma tabela própria, sem `golang.org/x/text`.

## Rules e IDs da Constituição Aplicáveis
| Rule | IDs |
|---|---|
| `sdd-arquitetura` | `ARQ-01`, `ARQ-02`, `ARQ-04`, `ARQ-05`, `ARQ-06`, `ARQ-11` |
| `sdd-seguranca` | `SEG-01`, `SEG-02`, `SEG-03`, `SEG-05`, `SEG-06`, `SEG-08` |
| `sdd-reuso-e-duplicacao` | `DUP-01`, `DUP-02`, `DUP-03`, `DUP-04`, `DUP-06` |
| `sdd-codigo-e-testes` | `COD-01`, `COD-02`, `COD-03`, `COD-04`, `TST-01`, `TST-02`, `TST-03`, `TST-04` |
| `sdd-fluxo-e-portao` | `FLX-01`, `FLX-02`, `FLX-05`, `FLX-06`, `FLX-08`, `GOV-01` |
| `sdd-modos-de-projeto` | `ARQ-06`, `FLX-01`, `FLX-02`, `GOV-04` |

## C4 e sequência

### Contexto
```mermaid
C4Context
  title Contexto da esteira com orquestrador
  Person(dono, "Dono", "Pede, aprova a spec, faz o merge final")
  System(forge, "Forge SDD", "Sessões de agentes e CLI forge")
  System_Ext(cli, "CLI de agente", "claude, gemini, copilot, codex")
  System_Ext(vcs, "VCS", "github ou git local")
  System_Ext(mcp, "Servidores MCP", "ferramentas por papel")
  Rel(dono, forge, "Conversa só com o orquestrador")
  Rel(forge, cli, "Abre sessões sob demanda")
  Rel(forge, vcs, "PRs e branch de integração")
  Rel(cli, mcp, "Carrega os do papel")
  Rel(dono, vcs, "Merge do PR final na main")
```

### Contêineres
```mermaid
C4Container
  title Contêineres de um projeto
  Person(dono, "Dono")
  System_Boundary(p, "Projeto (raiz própria)") {
    Container(orq, "Orquestrador", "CLI interativa", "Roteia, pergunta, mostra paradas")
    Container(cond, "Condutor", "Go, sem modelo", "Avança a esteira e abre sessões")
    Container(disc, "Discovery", "worker", "Spec em worktree próprio")
    Container(bld, "Builder", "worker", "Código em worktree próprio")
    Container(rev, "Reviewer", "worker", "Somente leitura")
    ContainerDb(rt, "Estado", ".forge/runtime", "Filas, presença, esteira, locks")
  }
  System_Ext(reg, "Registro de nomes", "pasta de configuração do usuário")
  System_Ext(vcs, "VCS")
  Rel(dono, orq, "Mensagens")
  Rel(orq, rt, "Pedidos e respostas")
  Rel(cond, rt, "Lê e grava")
  Rel(cond, disc, "Abre")
  Rel(cond, bld, "Abre")
  Rel(cond, rev, "Abre")
  Rel(disc, rt, "Jobs")
  Rel(bld, rt, "Jobs")
  Rel(rev, rt, "Pareceres")
  Rel(cond, vcs, "Integração e PR final")
  Rel(cond, reg, "Reserva o slug")
```

### Sequência da aprovação ao PR final
```mermaid
sequenceDiagram
  actor D as Dono
  participant O as Orquestrador
  participant C as Condutor
  participant B as Builder
  participant R as Reviewer
  participant V as VCS
  D->>O: Seguir (Aprovação da spec)
  O->>V: spec volta à principal
  C->>V: cria a branch de integração
  C->>B: abre a sessão e despacha o split
  loop cada task, na ordem das dependências
    B->>V: PR da task com base na integração
    C->>R: abre a sessão e enfileira a revisão
    R-->>C: parecer com head_sha
    alt conforme e checagem local verde
      C->>V: mescla na integração
    else violação com tentativa
      C->>B: rework
    else teto, escopo ou informação
      C->>O: parada com motivo e opções
      O->>D: menu
    end
  end
  C->>V: traz a principal, abre e libera o PR final
  C->>O: PR pronto
  D->>V: merge na principal
  C->>C: reconcilia, arquiva e encerra sessões ociosas
```

## Critérios de Aceitação

### Comportamento
1. `forge up --dry-run` mostra só o orquestrador e o condutor; com `--todas`, os quatro.
2. Um job enfileirado sem sessão viva gera uma abertura; dois jobs seguidos não geram a segunda.
3. Projeto `Meu Projeto` gera `meu-projeto-builder`; uma segunda pasta com o mesmo nome gera `meu-projeto-<6 hex>-builder`; a primeira não muda.
4. Com `com-humano` ou `desligado`, o fluxo atual não muda.
5. Com `no-fim` e `local`, uma iniciativa de duas ondas chega ao PR final sem pergunta, em teste de ponta a ponta com executor e VCS falsos; nenhuma chamada de merge tem a principal como destino.
6. Transição: job em `processing` com lease de `forge-builder` conta como sessão viva do papel e é recuperado quando o lease vence; `--name forge-builder` continua aceito; o inbox antigo continua lido.

## Critérios de Aceitação Executáveis
Os nomes de teste são o contrato que as features criam. Antes da implementação a checagem estática passa e a execução falha de propósito nas linhas `go test -list`.
```bash
set -o pipefail
go build ./... && go vet ./... && go test ./...
# nomes por projeto
go test -list 'TestNomesPorProjetoRespeitamLimite' ./internal/pipeline/ | grep -F 'TestNomesPorProjetoRespeitamLimite'
go test -run 'TestNomesPorProjetoRespeitamLimite' ./internal/pipeline/
# negativo: colisão só ganha sufixo na segunda pasta, e registro ilegível força sufixo em vez de repetir nome
go test -list 'TestNomesColisaoSoComSufixoEFalhaSegura' ./internal/pipeline/ | grep -F 'TestNomesColisaoSoComSufixoEFalhaSegura'
go test -run 'TestNomesColisaoSoComSufixoEFalhaSegura' ./internal/pipeline/
# negativo: orquestrador recusa destino, registro ou job de outra raiz de projeto
go test -list 'TestOrquestradorNaoAlcancaOutroProjeto' ./internal/pipeline/ | grep -F 'TestOrquestradorNaoAlcancaOutroProjeto'
go test -run 'TestOrquestradorNaoAlcancaOutroProjeto' ./internal/pipeline/
# negativo: segunda sessão do mesmo papel não abre; dry-run não grava nem abre
go test -list 'TestSessaoSobDemandaSemDuplicarEDryRunNaoGrava' ./internal/pipeline/ | grep -F 'TestSessaoSobDemandaSemDuplicarEDryRunNaoGrava'
go test -run 'TestSessaoSobDemandaSemDuplicarEDryRunNaoGrava' ./internal/pipeline/
# up abre só o orquestrador e o condutor
go test -list 'TestUpAbreSoOrquestrador' ./cmd/forge-sdd/ | grep -F 'TestUpAbreSoOrquestrador'
go test -run 'TestUpAbreSoOrquestrador' ./cmd/forge-sdd/
# negativo: worker ocioso encerra e não encerra com job em andamento
go test -list 'TestWorkerEncerraOciosoSemCortarJob' ./internal/pipeline/ | grep -F 'TestWorkerEncerraOciosoSemCortarJob'
go test -run 'TestWorkerEncerraOciosoSemCortarJob' ./internal/pipeline/
# negativo: job de iniciativa inativa fica na fila e não é reivindicado
go test -list 'TestWorkerIgnoraIniciativaInativa' ./internal/pipeline/ | grep -F 'TestWorkerIgnoraIniciativaInativa'
go test -run 'TestWorkerIgnoraIniciativaInativa' ./internal/pipeline/
# negativo: resultado de concepção com campo desconhecido é recusado; pergunta vira parada de informação
go test -list 'TestConcepcaoPerguntaVoltaAoDonoERecusaContratoInvalido' ./internal/pipeline/ | grep -F 'TestConcepcaoPerguntaVoltaAoDonoERecusaContratoInvalido'
go test -run 'TestConcepcaoPerguntaVoltaAoDonoERecusaContratoInvalido' ./internal/pipeline/
# negativo: dois escritores no mesmo worktree: o segundo é recusado
go test -list 'TestUmEscritorPorWorktree' ./internal/pipeline/ | grep -F 'TestUmEscritorPorWorktree'
go test -run 'TestUmEscritorPorWorktree' ./internal/pipeline/
# negativo: sem Aprovação da spec ou sem os dois valores da Constituição na branch base, o condutor não inicia
go test -list 'TestCondutorExigeAprovacaoEModos' ./internal/pipeline/ | grep -F 'TestCondutorExigeAprovacaoEModos'
go test -run 'TestCondutorExigeAprovacaoEModos' ./internal/pipeline/
# ponta a ponta com executor e VCS falsos
go test -list 'TestEsteiraFluidaDuasOndasAtePRFinal' ./internal/pipeline/ | grep -F 'TestEsteiraFluidaDuasOndasAtePRFinal'
go test -run 'TestEsteiraFluidaDuasOndasAtePRFinal' ./internal/pipeline/
# negativo: nenhum caminho mescla código na principal
go test -list 'TestEsteiraNuncaMesclaNaPrincipal' ./internal/pipeline/ | grep -F 'TestEsteiraNuncaMesclaNaPrincipal'
go test -run 'TestEsteiraNuncaMesclaNaPrincipal' ./internal/pipeline/
# negativo: teto, escopo alterado e informação ausente param e chamam o dono
go test -list 'TestEsteiraParaEmTetoEscopoEInformacao' ./internal/pipeline/ | grep -F 'TestEsteiraParaEmTetoEscopoEInformacao'
go test -run 'TestEsteiraParaEmTetoEscopoEInformacao' ./internal/pipeline/
# negativo: pr_guard bloqueia merge na integração sem parecer do HEAD e merge do PR final por agente em no-fim
go test -list 'TestPRGuardIntegracao' ./scripts/ | grep -F 'TestPRGuardIntegracao'
go test -run 'TestPRGuardIntegracao' ./scripts/
# negativo: valor desconhecido de revisão humana é recusado e no-fim não aprova a spec
go test -list 'TestModoNoFimNaoAprovaSpec' ./internal/vcs/ | grep -F 'TestModoNoFimNaoAprovaSpec'
go test -run 'TestModoNoFimNaoAprovaSpec' ./internal/vcs/
# negativo: sem branch principal ou sem remoto com VCS github, para antes de criar branch
go test -list 'TestPreflightSemPrincipalOuRemoto' ./internal/pipeline/ | grep -F 'TestPreflightSemPrincipalOuRemoto'
go test -run 'TestPreflightSemPrincipalOuRemoto' ./internal/pipeline/
# negativo: parecer de task fora da fila é recusado com a instrução de como enfileirar
go test -list 'TestReviewForaDaFilaOrienta' ./internal/queue/ | grep -F 'TestReviewForaDaFilaOrienta'
go test -run 'TestReviewForaDaFilaOrienta' ./internal/queue/
# negativo: MCP de conexão única em dois papéis é recusado; sem configuração o argv não muda
go test -list 'TestMCPPorPapel' ./internal/config/ | grep -F 'TestMCPPorPapel'
go test -run 'TestMCPPorPapel' ./internal/config/
# transição dos nomes forge-*
go test -list 'TestTransicaoDosNomesFixos' ./internal/pipeline/ | grep -F 'TestTransicaoDosNomesFixos'
go test -run 'TestTransicaoDosNomesFixos' ./internal/pipeline/
go run ./cmd/forge-sdd gate --spec sdd/discovery/126-sessoes-sob-demanda-e-orquestrador/criteria.md --criterios --mode bloqueio
```

### Verificação manual (não automatizável aqui)
Abertura real das janelas em macOS, Linux, WSL e Windows; painéis tmux sob demanda; esteira com CLI de agente real em um projeto de teste; notificação com o orquestrador ocioso.
