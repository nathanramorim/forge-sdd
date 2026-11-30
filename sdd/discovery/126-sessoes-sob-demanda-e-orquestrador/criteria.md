# Critérios: 126 sessões sob demanda e orquestrador

## Restrições (Constitution)
A spec continua aprovada pelo humano antes do código; a forma passa a ser o merge do PR pelo dono, com a exceção explícita do `sem-humano` para a spec inicial e ADR nova, o que muda o texto de `FLX-01` (ADR-0035). `SEG-02` passa a admitir pasta do usuário prevista em ADR ou spec aprovada (ADR-0034). `FLX-02` e a Regra 15 mudam só na esteira fluida (ADR-0035). Todo texto da Constituição é aplicado no PR de implementação, com ADR (`GOV-01`). `ARQ-06` não muda: nenhum subcomando raiz novo; o que é novo entra sob `forge pipeline` e como flag de `up` e `worker`.

## Modelo do módulo
**Completo** (`ARQ-11`), sem pacote novo. Conceito dono: "Pipeline Multi-Sessão" (`internal/pipeline`, `DUP-01`), em arquivos separados por responsabilidade.

| Peça | Onde | Estado que guarda |
|---|---|---|
| Identidade (slug, colisão, nomes) | `internal/pipeline/identidade.go` | registro por usuário `<os.UserConfigDir>/forge-sdd/sessoes/<slug>.json` (caminho da raiz); cópia em `.forge/runtime/sessoes/identidade.json` |
| Presença e abertura | `internal/pipeline/sessoes.go`, `launcher.go`, `tmux.go` | `.forge/runtime/sessoes/<papel>.json` (nome, pid, batimento) e lock `sessao-<papel>` |
| Roteamento e delegações | `roteamento.go` e estado em `.forge/runtime/orquestrador/` (107-01, 107-02) | intenção, papel, tentativas |
| Fila da Discovery | `internal/bus` (tipo `concepcao`, papel `discovery`) | job, perguntas e respostas |
| Condutor | `internal/pipeline/condutor.go` | abre sessões sempre; avança a esteira só com os dois valores; `.forge/runtime/esteira/<iniciativa>.json` (fase, onda, commit da aprovação, parada) |
| Aprovação | `internal/gate/aprovacao.go`, `internal/pipeline` | marcador lido só da principal; nenhum estado próprio |
| Integração | `internal/pipeline/integracao.go` sobre `internal/vcs` | branch e PR final |
| Config | `internal/config` | `sessoes.ocioso_minutos`, `mcp` por papel |
| Modos | `internal/vcs/modos.go` | valor `no-fim` |
| Exceção `sem-humano` | função em `internal/pipeline`; modos por `internal/vcs`; consulta em `cmd/` | nenhum estado próprio |

**Estados da iniciativa:** `spec`, `aguardando_aprovacao`, `construindo`, `integrando`, `pr_final`, `aguardando_merge`, `entregue`; `parada(motivo)` é sobreposta, com motivo em `tentativas`, `escopo` ou `informacao`.

**Contratos:** resultado do job de concepção: `status` (`pronto`, `precisa_do_dono`, `falhou`), `perguntas[]` (texto e opções), `arquivos[]`; JSON com campo desconhecido recusado (`SEG-01`). Os jobs de build e review ganham `precisa_do_dono` no mesmo formato, e o resultado do build e o parecer ganham `ampliacao` (tipo e evidência), validado no `harness`.

**Comandos:** `forge up` (abre orquestrador e condutor; `--todas`; `--dry-run`), `forge worker --role discovery|builder|reviewer --ocioso <duração>`, `forge pipeline pedir`, `forge pipeline responder` (só respostas a perguntas; não aprova nem mescla), `forge pipeline sessoes [--encerrar] [--liberar-nome]`, `forge pipeline observar [--dry-run]`, `forge hook spec-merge` (oculto, consulta do `pr_guard`).

### Aprovação pelo merge
- O PR da spec, e o de cada fix, nasce em draft. A Conferência 1 é feita pelo agente com o PR em draft. O dono lê, marca pronto e mescla. Agente e Forge não marcam pronto nem mesclam esses PRs, salvo a exceção abaixo.
- **Como o marcador chega à principal** (confirmar no merge): o PR já traz a linha `Aprovação da spec: aprovada (vale com o merge deste PR pelo dono)`, no `status.md` da iniciativa para a spec e no próprio arquivo para o fix (assim dois fixes em lote não disputam a mesma linha). A leitura atual do marcador já aceita esse texto.
- A linha **só vale lida da principal**: com remoto, da ref remota atualizada (`origin/<base>:<caminho>`); com VCS `nenhum`, da branch principal local. Na branch ou na árvore de trabalho ela não libera nada.
- **Lote:** cada merge é independente. A cada passada o condutor atualiza a ref, avalia todas as specs e fixes com a linha na principal e as processa na ordem do ID, respeitando o WIP.
- **VCS `nenhum`:** o dono faz o merge local.
- **Nenhum outro merge de agente:** agente e Forge não mesclam na principal em caso nenhum fora da exceção: spec, fix, código, PR final, release, hotfix e o fluxo em que o Reviewer comenta e libera o PR.
- **O que o `pr_guard` recusa** (confirmar no merge o alcance): `gh pr merge` e `az repos pr update --status completed` com base principal, também sem número de PR; `git push` com destino na principal; `git merge` com a principal em uso, salvo `--ff-only` da própria ref remota. Base que não se consegue ler recusa o merge.
- **Limite:** um agente usando a conta do dono aparece como o dono. O `pr_guard` só vale onde o hook roda, falha aberto se o invólucro quebrar (ADR-0027) e não reconhece outros caminhos (chamada direta à API, outra ferramenta). Recomendação para garantia forte: conta separada para os agentes e revisão obrigatória na principal (proteção de branch).

### Exceção `sem-humano` (spec inicial e ADR nova)
Vale só com todas as condições; faltando uma, o merge é recusado e o dono mescla.

| Condição | Detalhe |
|---|---|
| Desligada por padrão | `Modo de revisão humana` lido da principal é `sem-humano` (o padrão é `com-humano`); confirmar no merge a exigência do campo na principal |
| Aviso aceito | riscos apresentados e aceitos na sessão (`ResolveModoDeRevisao`) e registrados no `status.md` |
| Conferência 1 | parecer `conforme` com `head_sha` igual ao HEAD do PR; nenhum commit depois do parecer (a linha de aprovação já está no PR revisado e o arquivo do parecer fica fora do commit) |
| É a spec inicial | PR da branch `<prefixo>/<id>-<nome>`, base principal; `discovery.md`, `criteria.md` e `plan.md` da iniciativa ainda não existem na principal |
| Só arquivos novos | todo arquivo do diff é **adicionado** (nada modificado, removido ou renomeado), regular e em `sdd/discovery/<id>-<nome>/**` (`.md`, `.mmd`, `.png`, `.json`; sem `fixes/`), `sdd/spec/adr/*.md` (ADR nova) ou `sdd/.metrics/session-*.json` |
| Presa ao parecer | `gh pr merge <n> --merge --match-head-commit <head_sha>`, sem `--admin` nem `--auto` |
| Alcance | marcar pronto e mesclar esse PR; nada mais. Ampliação de escopo, alteração de ADR existente, ADR nova fora do PR inicial, fix, código, release, hotfix e PR final ficam com o dono |

**Uma casa para a regra:** a decisão fica numa função de `internal/pipeline`, que lê o modo só por `internal/vcs`. A mescla automática em Go e o `pr_guard.py` usam essa função; o script não a repete nem lê a Constituição ou o `status.md`: consulta `forge hook spec-merge`, repassando PR e opções do comando. Sem binário, com erro ou resposta ilegível, o merge é recusado.

Com VCS `nenhum` o comportamento atual se mantém: o Forge informa e o dono faz o merge local. A linha do marcador é a automática que já existe, lida da principal.

### Modo avançado (`autonomy: advanced`)
- O parecer do Reviewer sobre a spec passa a ser a Conferência 1: `conforme` grava o parecer e avisa; **não** enfileira Builder nem etapas. `ajustar` e `escalar` continuam como na ADR-0013.
- `Dispatch` (em qualquer modo, inclusive fix) e `EnqueueGoalSteps` só enfileiram build com a aprovação lida da principal. No avançado, sem ela, o `Dispatch` cria só o `spec_review`; com ela, enfileira o build.
- `goalSpecApproved` passa a usar a mesma leitura nos dois modos; saem o parecer do barramento como prova e o atalho da `queue.json`. `GoalOptions.SkipSpecGate` sai (`COD-04`).
- Em `sem-humano`, a fila libera depois que a exceção acima leva a spec à principal.

### O que pede aprovação e o que vai direto à fila
| Situação | Efeito |
|---|---|
| discovery, criteria, plan, todo fix | só entram na fila depois do merge do dono |
| feature do split dentro do aprovado | direto à fila |
| task fora do `plan.md`; comando, flag ou configuração nova; dependência nova; critério alterado; Constituição ou ADR não prevista | ampliação: para o que depende dela e volta a pedir aprovação |
| fix surgido na construção | a task afetada e as dependentes esperam o merge do fix; as independentes seguem |
| correção | retrabalho ou fix, conforme o texto abaixo (confirmar no merge) |

**Retrabalho e fix** (mesmo texto da RN-19 e da D-9): Retrabalho é a correção feita no PR da própria task ainda não integrada (não mesclada na integração nem na principal), para cumprir o critério já aprovado, dentro do teto: parecer `violacao`, checagem local vermelha ou reabertura antes da integração (parada resolvida sem mudar o escopo); segue sem nova aprovação. Task integrada não tem retrabalho: qualquer correção, inclusive por violação no HEAD final ou CI vermelho do PR final, vira fix, que pede aprovação, mesmo reabrindo a task. Correção que amplia o escopo nunca é retrabalho. O fix espera o merge do dono e segura só a task afetada e as dependentes; as independentes seguem.

Detecção: pelo Go, para task fora do plano, manifesto de dependência alterado sem constar em `Dependências novas`, `discovery.md`, `criteria.md`, `plan.md`, Constituição ou ADR no diff do código sem previsão no plano. Comando, flag ou configuração nova depende do julgamento: Builder e Reviewer declaram `ampliacao` (tipo e evidência) no resultado e no parecer, e o Go para.

**Orquestrador:** não aprova, não marca pronto, não mescla e não enfileira spec ou fix que não esteja aprovado na principal; diante de ampliação ou fix, enfileira a redação para a Discovery e avisa o dono com o PR. **Discovery:** escreve só em branch de spec ou de fix, abre o PR em draft, pede a Conferência 1; não marca pronto, não mescla (salvo a exceção `sem-humano`) e não cria job de Builder.

**Integração:** cada PR de task entra por commit de merge (`gh pr merge --merge --match-head-commit <sha>`; local `git merge --no-ff`), sem squash nem rebase. Antes do PR final, o Go confere que o `head_sha` de cada parecer aprovado é ancestral da integração. O método do merge final é escolha do dono.

## Decisões do projeto aplicadas
- **ADR-0004:** o Go decide ordem, limites, estados e retorno; o barramento em arquivos continua sendo o único canal entre sessões. A 0034 acrescenta o papel `discovery` com fila e o orquestrador.
- **106, RN-25 e RN-14:** a RN-25 é substituída no que permitia ao Forge mesclar localmente (o código de hoje só informa, e assim fica); o modo `sem-humano` e o seu aviso seguem valendo, restritos na principal à spec inicial e ADR nova.
- **ADR-0005:** `CLIFor` e perfis por papel continuam o único ponto de escolha do agente; o orquestrador é mais um papel de sessão.
- **ADR-0006 e 0008:** valem quando o tmux está ativo; sessão tmux por projeto mantida, painéis criados sob demanda.
- **ADR-0007:** a Discovery segue iniciando por `forge brief`.
- **ADR-0013:** no `autonomy: advanced` o Reviewer continua revisando a spec, mas o parecer não libera a fila; a 0035 substitui em parte D-1, D-4 e D-6.
- **ADR-0015 e 0016:** modo chat intacto; reuso do lock por arquivo.
- **ADR-0022 e 0023:** spec em PR próprio, branch e PR por feature, sinais e teto. A 0035 substitui em parte quem mescla a spec e o fix (sempre o dono) e, só com `no-fim`, a base do PR de feature, o `[Continuar]` e o momento do CI.
- **ADR-0024:** a 0034 substitui o item 1 (um worker por iniciativa, encerrado ao drenar) por um worker por papel por projeto, só em iniciativas ativas, encerrado por ociosidade (D5). Os itens 2 a 5 seguem como estão.
- **ADR-0025:** nada instalado fora do projeto. A única escrita fora é o registro de nomes (sem executável nem configuração de agente), declarado na 0034, com texto novo de `SEG-02` (confirmar no merge).
- **ADR-0026:** janelas do sistema por padrão.
- **ADR-0027 e `pr_guard.py`:** a barreira passa a recusar todo merge na principal feito por agente fora da exceção `sem-humano` (spec inicial e ADR nova), ganha a regra da integração e continua exigindo parecer do HEAD.
- **ADR-0033:** o portão se chama Aprovação da spec; a resposta [Seguir]/[Ajustar] é substituída pelo merge do dono ou pelo pedido de ajuste, e a resposta automática do `sem-humano` permanece como exceção (ADR-0035).
- **ADR-0003:** definição do agente orquestrador até 420 bytes; o conteúdo vai em `references/` de `sdd-operacao`.
- **ADR-0034 e 0035 (aceitas; valem com o merge deste PR pelo dono).**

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
| marcador da aprovação | `gate/aprovacao.go` (`AprovacaoMarcada`, `LeGate1DoStatus`), `gate1_marcador.go` | lê a árvore de trabalho; o texto proposto já casa com a leitura | **estender** | ler da principal |
| PR e VCS | `pr.go`, `pr_por_feature.go`, `internal/vcs` | base sempre principal | **estender** | base de integração só com `no-fim` |
| modos | `internal/vcs/modos.go` | `RevisaoHumana`, `InicioAutomatico`, `WIPHumano`; início automático sem consumidor | **estender** | RN-7 sem campo novo |
| roteamento, estado, observador | 107 (`plan.md`, tasks 01, 02, 12, 13) | só desenhados | **criar**, seguindo a 107; a 107-13 muda (ver plano) | um conceito, um dono |
| fila de revisão | `internal/queue` (`Review`, `Enqueue`) | recusa task fora da fila | **estender** | mensagem acionável |
| notificação | `internal/notify` | toast, inbox, saneamento | **reusar** | chamar o dono |
| agente da entrada | `.claude/agents/lider.md`, templates `lider.md.tmpl` e `orquestrador.chatmode.md.tmpl` (Copilot e Gemini) | o líder é a sessão Discovery; "orquestrador" já nomeia o adaptador do líder | **estender** | orquestrador e Discovery com papéis separados, sem segundo adaptador |
| mescla na principal | `volta_da_spec.go` (`VoltaSpecParaPrincipal`), `gate1_marcador.go` (`MesclaAutomaticaNoModoSemHumano`), `modo_humano.go` (`ResolveModoDeRevisao`), `queue/pr_ready.go` (`MesclarPR`), `vcs` (`Mescla` sem método nem SHA), `cmd/forge-sdd/hook.go`, `spec_review` no `bus` | há caminhos que mesclam; `spec_review` só no modo avançado | **estender** | recusar a principal fora da exceção; método e SHA em `Mescla`; consulta sob `hook`; `spec_review` na Conferência 1; sai o que ficar sem chamador (`COD-04`) |
| portão sem aprovação humana | `spec.go` (`ApplySpecVerdict`), `dispatch.go`, `goal.go` (`goalSpecApproved`, `SkipSpecGate`) | no avançado o parecer libera a fila; a `queue.json` aprova iniciativa antiga; o `Dispatch` normal não lê o marcador | **estender** | uma leitura só, da principal (RN-17) |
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
  R-->>O: Conferência 1 da spec (PR em draft)
  O->>D: PR pronto para ler
  D->>V: marca ready e mescla o PR da spec
  C->>V: lê a Aprovação da spec na principal
  C->>V: cria a branch de integração
  C->>B: abre a sessão e despacha o split
  loop cada task, na ordem das dependências
    B->>V: PR da task com base na integração
    C->>R: abre a sessão e enfileira a revisão
    R-->>C: parecer com head_sha
    alt conforme e checagem local verde
      C->>V: merge sem squash na integração
    else violação com tentativa
      C->>B: rework
    else teto, escopo ou informação
      C->>O: parada com motivo e opções
      O->>D: menu
    end
  end
  C->>V: traz a principal e abre o PR final em draft
  C->>R: revisão do HEAD final
  R-->>C: parecer com head_sha
  alt conforme e checagem local verde
    C->>V: tira o PR final do draft
    C->>O: PR pronto
    D->>V: merge na principal
  else violação ou CI vermelho
    C->>O: vira fix, que espera o merge do dono
  else dúvida
    C->>O: parada
  end
  C->>C: reconcilia, arquiva e encerra sessões ociosas
```

## Critérios de Aceitação

### Comportamento
1. `forge up --dry-run` mostra só o orquestrador e o condutor; com `--todas`, as quatro sessões e o condutor.
2. Um job enfileirado sem sessão viva gera uma abertura; dois jobs seguidos não geram a segunda.
3. Projeto `Meu Projeto` gera `meu-projeto-builder`; uma segunda pasta com o mesmo nome gera `meu-projeto-<6 hex>-builder`; a primeira não muda.
4. Sem os dois valores (`com-humano` ou `desligado`), o condutor abre sessões para jobs pedidos, não enfileira nem mescla código por conta própria, e o `[Continuar]` por onda continua.
5. Com `no-fim` e `local`, uma iniciativa de duas ondas chega ao PR final sem pergunta, em teste de ponta a ponta com executor e VCS falsos; nenhuma chamada de merge tem a principal como destino (o modo é `no-fim`, não `sem-humano`), e o PR final só sai do draft com parecer do HEAD final.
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
# negativo: sem os dois valores o condutor abre sessão para job pedido e não enfileira nem mescla
go test -list 'TestCondutorAbreSessoesSemAvancarEsteira' ./internal/pipeline/ | grep -F 'TestCondutorAbreSessoesSemAvancarEsteira'
go test -run 'TestCondutorAbreSessoesSemAvancarEsteira' ./internal/pipeline/
# negativo: sem Aprovação da spec ou sem os dois valores da Constituição na branch base, a esteira não avança
go test -list 'TestCondutorExigeAprovacaoEModos' ./internal/pipeline/ | grep -F 'TestCondutorExigeAprovacaoEModos'
go test -run 'TestCondutorExigeAprovacaoEModos' ./internal/pipeline/
# ponta a ponta com executor e VCS falsos
go test -list 'TestEsteiraFluidaDuasOndasAtePRFinal' ./internal/pipeline/ | grep -F 'TestEsteiraFluidaDuasOndasAtePRFinal'
go test -run 'TestEsteiraFluidaDuasOndasAtePRFinal' ./internal/pipeline/
# negativo: a linha de aprovação na branch ou na árvore de trabalho não libera; só a lida da principal, também em lote
go test -list 'TestAprovacaoSoValeLidaDaPrincipal' ./internal/pipeline/ | grep -F 'TestAprovacaoSoValeLidaDaPrincipal'
go test -run 'TestAprovacaoSoValeLidaDaPrincipal' ./internal/pipeline/
# negativo: spec ou fix fora da principal não entra na fila; feature do split dentro do aprovado entra direto
go test -list 'TestFilaRecusaSpecOuFixSemMergeDoDono' ./internal/pipeline/ | grep -F 'TestFilaRecusaSpecOuFixSemMergeDoDono'
go test -run 'TestFilaRecusaSpecOuFixSemMergeDoDono' ./internal/pipeline/
# negativo: cada tipo de ampliação para e volta a pedir aprovação
go test -list 'TestAmpliacaoDeEscopoVoltaAAprovacao' ./internal/pipeline/ | grep -F 'TestAmpliacaoDeEscopoVoltaAAprovacao'
go test -run 'TestAmpliacaoDeEscopoVoltaAAprovacao' ./internal/pipeline/
# negativo: fix pendente segura só a task afetada e as dependentes; as independentes seguem
go test -list 'TestFixEsperaMergeSemPararIndependentes' ./internal/pipeline/ | grep -F 'TestFixEsperaMergeSemPararIndependentes'
go test -run 'TestFixEsperaMergeSemPararIndependentes' ./internal/pipeline/
# negativo: orquestrador e Discovery não aprovam, não marcam pronto nem mesclam fora do sem-humano, e não enfileiram o que não foi aprovado
go test -list 'TestOrquestradorEDiscoveryNaoAprovamNemEnfileiram' ./internal/pipeline/ | grep -F 'TestOrquestradorEDiscoveryNaoAprovamNemEnfileiram'
go test -run 'TestOrquestradorEDiscoveryNaoAprovamNemEnfileiram' ./internal/pipeline/
# negativo: junção na integração com squash ou rebase, ou de HEAD diferente do parecer, é recusada
go test -list 'TestJuncaoNaIntegracaoSemSquash' ./internal/pipeline/ | grep -F 'TestJuncaoNaIntegracaoSemSquash'
go test -run 'TestJuncaoNaIntegracaoSemSquash' ./internal/pipeline/
# negativo: registro órfão não é tomado sozinho; liberação só sob trava e a pasta que volta antes mantém o nome
go test -list 'TestRegistroOrfaoNaoPerdeNome' ./internal/pipeline/ | grep -F 'TestRegistroOrfaoNaoPerdeNome'
go test -run 'TestRegistroOrfaoNaoPerdeNome' ./internal/pipeline/
# negativo: PR final com parecer antigo, violação ou sem parecer do HEAD final não sai do draft
go test -list 'TestPRFinalExigeRevisaoDoHEAD' ./internal/pipeline/ | grep -F 'TestPRFinalExigeRevisaoDoHEAD'
go test -run 'TestPRFinalExigeRevisaoDoHEAD' ./internal/pipeline/
# negativo: fora da exceção sem-humano nenhum comando ou agente mescla na principal: spec, fix, código, release, hotfix e PR liberado pelo Reviewer
go test -list 'TestEsteiraNuncaMesclaNaPrincipal' ./internal/pipeline/ | grep -F 'TestEsteiraNuncaMesclaNaPrincipal'
go test -run 'TestEsteiraNuncaMesclaNaPrincipal' ./internal/pipeline/
# negativo: teto, escopo alterado e informação ausente param e chamam o dono
go test -list 'TestEsteiraParaEmTetoEscopoEInformacao' ./internal/pipeline/ | grep -F 'TestEsteiraParaEmTetoEscopoEInformacao'
go test -run 'TestEsteiraParaEmTetoEscopoEInformacao' ./internal/pipeline/
# negativo: pr_guard bloqueia merge e push de agente na principal (com e sem número de PR, release, hotfix, base ilegível) e merge na integração sem parecer do HEAD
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
# negativo: registro de nomes recusa link simbólico, não sobrescreve registro alheio e a disputa de slug termina com um só dono
go test -list 'TestRegistroDeNomesRecusaLinkEDisputa' ./internal/pipeline/ | grep -F 'TestRegistroDeNomesRecusaLinkEDisputa'
go test -run 'TestRegistroDeNomesRecusaLinkEDisputa' ./internal/pipeline/
# negativo: RN-13, instrução dentro de relatório não vira ação, controle é removido e permissão negada não é refeita por outro papel
go test -list 'TestRelatorioDeSessaoEDadoSaneado' ./internal/pipeline/ | grep -F 'TestRelatorioDeSessaoEDadoSaneado'
go test -run 'TestRelatorioDeSessaoEDadoSaneado' ./internal/pipeline/
# negativo: RN-14, estado corrompido ou com campo desconhecido é recusado na retomada e nada é mesclado duas vezes
go test -list 'TestEsteiraRetomaDoDiscoERecusaEstadoCorrompido' ./internal/pipeline/ | grep -F 'TestEsteiraRetomaDoDiscoERecusaEstadoCorrompido'
go test -run 'TestEsteiraRetomaDoDiscoERecusaEstadoCorrompido' ./internal/pipeline/
# negativo: RN-16, PR de task não conta no WIP e no limite nenhuma iniciativa nova começa
go test -list 'TestWIPHumanoContaSoEsperaDoDono' ./internal/pipeline/ | grep -F 'TestWIPHumanoContaSoEsperaDoDono'
go test -run 'TestWIPHumanoContaSoEsperaDoDono' ./internal/pipeline/
# negativo: feat-126-10, painel existente não é duplicado e sem tmux cai para janelas
go test -list 'TestTmuxSobDemandaSemDuplicar' ./internal/pipeline/ | grep -F 'TestTmuxSobDemandaSemDuplicar'
go test -run 'TestTmuxSobDemandaSemDuplicar' ./internal/pipeline/
# negativo: feat-126-10, ps não atribui ao projeto processo de outra raiz
go test -list 'TestPsNaoAtribuiProcessoDeOutroProjeto' ./internal/monitor/ | grep -F 'TestPsNaoAtribuiProcessoDeOutroProjeto'
go test -run 'TestPsNaoAtribuiProcessoDeOutroProjeto' ./internal/monitor/
# negativo: herdados da 107, roteamento e estado (feat-126-02)
go test -list 'TestRoteamentoCobreTodasAsIntencoes' ./internal/pipeline/ | grep -F 'TestRoteamentoCobreTodasAsIntencoes'
go test -list 'TestRoteamentoIntencaoDesconhecidaEPapelInexistenteFalham' ./internal/pipeline/ | grep -F 'TestRoteamentoIntencaoDesconhecidaEPapelInexistenteFalham'
go test -list 'TestRoteamentoSplitPeloBuilderEDependenteEspera' ./internal/pipeline/ | grep -F 'TestRoteamentoSplitPeloBuilderEDependenteEspera'
go test -list 'TestRoteamentoSpecSoVoltaPeloMergeDoDonoEArquivarDaPrincipal' ./internal/pipeline/ | grep -F 'TestRoteamentoSpecSoVoltaPeloMergeDoDonoEArquivarDaPrincipal'
go test -list 'TestEstadoDeDelegacoesRecusaEntradaInvalida' ./internal/pipeline/ | grep -F 'TestEstadoDeDelegacoesRecusaEntradaInvalida'
go test -run 'TestRoteamentoCobreTodasAsIntencoes|TestRoteamentoIntencaoDesconhecidaEPapelInexistenteFalham|TestRoteamentoSplitPeloBuilderEDependenteEspera|TestRoteamentoSpecSoVoltaPeloMergeDoDonoEArquivarDaPrincipal|TestEstadoDeDelegacoesRecusaEntradaInvalida' ./internal/pipeline/
# negativo: herdados da 107, WIP humano (feat-126-21)
go test -list 'TestWIPHumanoConfiguravelRecusaLimiteInvalido' ./internal/pipeline/ | grep -F 'TestWIPHumanoConfiguravelRecusaLimiteInvalido'
go test -list 'TestWIPHumanoNoLimiteParaEPergunta' ./internal/pipeline/ | grep -F 'TestWIPHumanoNoLimiteParaEPergunta'
go test -list 'TestWIPHumanoExigeAvisoDeRiscosAntesDeDesligar' ./internal/pipeline/ | grep -F 'TestWIPHumanoExigeAvisoDeRiscosAntesDeDesligar'
go test -list 'TestWIPHumanoDistintoDoTetoTecnico' ./internal/pipeline/ | grep -F 'TestWIPHumanoDistintoDoTetoTecnico'
go test -list 'TestWIPHumanoLidoDaBranchBase' ./internal/pipeline/ | grep -F 'TestWIPHumanoLidoDaBranchBase'
go test -list 'TestWIPHumanoContaPorFonteDePendencias' ./internal/pipeline/ | grep -F 'TestWIPHumanoContaPorFonteDePendencias'
go test -list 'TestFonteDePendenciasPadraoPorArquivo' ./internal/pipeline/ | grep -F 'TestFonteDePendenciasPadraoPorArquivo'
go test -run 'TestWIPHumanoConfiguravelRecusaLimiteInvalido|TestWIPHumanoNoLimiteParaEPergunta|TestWIPHumanoExigeAvisoDeRiscosAntesDeDesligar|TestWIPHumanoDistintoDoTetoTecnico|TestWIPHumanoLidoDaBranchBase|TestWIPHumanoContaPorFonteDePendencias|TestFonteDePendenciasPadraoPorArquivo' ./internal/pipeline/
# negativo: herdados da 107, observador (início automático na feat-126-14; sem VCS, intervalo e encerramento na feat-126-09)
go test -list 'TestInicioAutomaticoExigeSpecNaPrincipalWIPETeto' ./internal/pipeline/ | grep -F 'TestInicioAutomaticoExigeSpecNaPrincipalWIPETeto'
go test -list 'TestObservarSemVCSNemModuloNaoChamaCLI' ./internal/pipeline/ | grep -F 'TestObservarSemVCSNemModuloNaoChamaCLI'
go test -list 'TestInicioAutomaticoTetoReusaAttemptEGatilhoNaoVemDeTexto' ./internal/pipeline/ | grep -F 'TestInicioAutomaticoTetoReusaAttemptEGatilhoNaoVemDeTexto'
go test -run 'TestInicioAutomaticoExigeSpecNaPrincipalWIPETeto|TestObservarSemVCSNemModuloNaoChamaCLI|TestInicioAutomaticoTetoReusaAttemptEGatilhoNaoVemDeTexto' ./internal/pipeline/
go test -list 'TestObservarRecusaIntervaloAbaixoDoMinimoENuncaAprova' ./cmd/forge-sdd/ | grep -F 'TestObservarRecusaIntervaloAbaixoDoMinimoENuncaAprova'
go test -list 'TestObservarEncerraLimpoEDryRunNaoEscreve' ./cmd/forge-sdd/ | grep -F 'TestObservarEncerraLimpoEDryRunNaoEscreve'
go test -run 'TestObservarRecusaIntervaloAbaixoDoMinimoENuncaAprova|TestObservarEncerraLimpoEDryRunNaoEscreve' ./cmd/forge-sdd/
# conforme: exceção sem-humano com campo na principal, aviso aceito, Conferência 1 do HEAD e spec inicial com ADR nova mescla uma vez
go test -list 'TestExcecaoSemHumanoMesclaASpec' ./internal/pipeline/ | grep -F 'TestExcecaoSemHumanoMesclaASpec'
go test -run 'TestExcecaoSemHumanoMesclaASpec' ./internal/pipeline/
# negativo: exceção recusada com padrão com-humano, modo só na branch, aviso não aceito ou sem Conferência 1
go test -list 'TestExcecaoSemHumanoDesligadaPorPadraoEExigeAviso' ./internal/pipeline/ | grep -F 'TestExcecaoSemHumanoDesligadaPorPadraoEExigeAviso'
go test -run 'TestExcecaoSemHumanoDesligadaPorPadraoEExigeAviso' ./internal/pipeline/
# negativo: ampliação de escopo, ADR existente alterada, removida ou renomeada e ADR nova fora do PR inicial ficam com o dono
go test -list 'TestExcecaoSemHumanoRecusaAmpliacaoEADRExistente' ./internal/pipeline/ | grep -F 'TestExcecaoSemHumanoRecusaAmpliacaoEADRExistente'
go test -run 'TestExcecaoSemHumanoRecusaAmpliacaoEADRExistente' ./internal/pipeline/
# negativo: commit depois do parecer, merge sem match-head-commit, outro método, admin ou auto são recusados
go test -list 'TestExcecaoSemHumanoPresaAoHeadEMetodo' ./internal/pipeline/ | grep -F 'TestExcecaoSemHumanoPresaAoHeadEMetodo'
go test -run 'TestExcecaoSemHumanoPresaAoHeadEMetodo' ./internal/pipeline/
# conforme: no avançado, com a spec aprovada na principal, o build entra na fila
go test -list 'TestAvancadoEnfileiraComSpecNaPrincipal' ./internal/pipeline/ | grep -F 'TestAvancadoEnfileiraComSpecNaPrincipal'
go test -run 'TestAvancadoEnfileiraComSpecNaPrincipal' ./internal/pipeline/
# negativo: no avançado o parecer conforme não libera a fila, queue.json não aprova e o dispatch sem spec na principal não cria build
go test -list 'TestAvancadoNaoLiberaFilaSemSpecMesclada' ./internal/pipeline/ | grep -F 'TestAvancadoNaoLiberaFilaSemSpecMesclada'
go test -run 'TestAvancadoNaoLiberaFilaSemSpecMesclada' ./internal/pipeline/
# negativo: exceção não alcança fix, código, Constituição, release, hotfix nem PR final
go test -list 'TestExcecaoSemHumanoNaoAlcancaAlemDaSpec' ./internal/pipeline/ | grep -F 'TestExcecaoSemHumanoNaoAlcancaAlemDaSpec'
go test -run 'TestExcecaoSemHumanoNaoAlcancaAlemDaSpec' ./internal/pipeline/
# negativo: o pr_guard consulta a regra em Go, não lê modos e bloqueia quando a consulta nega, falha ou não existe
go test -list 'TestPRGuardSemHumanoSoSpec' ./scripts/ | grep -F 'TestPRGuardSemHumanoSoSpec'
go test -run 'TestPRGuardSemHumanoSoSpec' ./scripts/
# transição dos nomes forge-*
go test -list 'TestTransicaoDosNomesFixos' ./internal/pipeline/ | grep -F 'TestTransicaoDosNomesFixos'
go test -run 'TestTransicaoDosNomesFixos' ./internal/pipeline/
go run ./cmd/forge-sdd gate --spec sdd/discovery/126-sessoes-sob-demanda-e-orquestrador/criteria.md --criterios --mode bloqueio
```

### Testes herdados da 107
| Teste da 107 | Aqui |
|---|---|
| Roteamento (cobre intenções, intenção desconhecida, split e dependente) e estado de delegações | valem; "predecessora mesclada" passa a ser na integração quando `no-fim` |
| `TestRoteamentoSpecSoMesclaAposSeguirEArquivarDaPrincipal` | substituído por `TestRoteamentoSpecSoVoltaPeloMergeDoDonoEArquivarDaPrincipal` |
| WIP humano (sete testes, incluindo a fonte de pendências) | valem; em `no-fim` a fonte padrão não conta task `review_pending` e conta PR de spec ou fix aguardando merge |
| `TestObservarRecusaComInicioAutomaticoDesligado` | substituído por `TestCondutorAbreSessoesSemAvancarEsteira` |
| `TestObservarRecusaIntervaloAbaixoDoMinimoENaoAprovaSemMenu` | substituído por `TestObservarRecusaIntervaloAbaixoDoMinimoENuncaAprova` |
| Demais do observador (spec na principal, WIP e teto; sem VCS; encerramento e dry-run; contador de tentativas) | valem |
| `TestTetoDeReentregasEscala` (task da 107 não assumida) | coberto aqui por `TestEsteiraParaEmTetoEscopoEInformacao` |

### Verificação manual (não automatizável aqui)
Abertura real das janelas em macOS, Linux, WSL e Windows; painéis tmux sob demanda; esteira com CLI de agente real em um projeto de teste; notificação com o orquestrador ocioso.
