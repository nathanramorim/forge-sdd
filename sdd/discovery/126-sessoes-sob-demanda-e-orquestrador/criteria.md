# Critérios: 126 sessões sob demanda e orquestrador (absorve a 107)

Reescrito em 02/12/2026 com a proposta do PR #384 (aprovada em 02/12/2026). Base: `discovery.md` (seções "Sobreposição com a 107" e "Reuse Check"), `plan.md` (fatiamento vertical) e `features/feat-126-01` a `feat-126-15`. A 126 absorve a 107 (decisão 1, aprovada em 02/12/2026): o roteamento, as delegações, o verificador, a entrada não confiável, o WIP humano e a avaliação vêm de lá. Ordem: chat (01 a 04), portão (05 e 06), esteira (07 a 10), janelas (11 a 14) e fecho (15).

## Restrições (Constitution)
- A spec e todo fix continuam aprovados pelo humano antes do código. A forma é o dono mesclar o PR na principal; a única exceção é o `sem-humano`, só para a spec inicial e ADR nova. Isso muda o texto de `FLX-01` (ADR-0035), aplicado na feat-126-05.
- `FLX-02` e a Regra 15 mudam só em `no-fim` (ADR-0035), aplicados na feat-126-08.
- `SEG-02` passa a admitir pasta do usuário prevista em ADR aceita ou spec aprovada (ADR-0034), aplicado na feat-126-11.
- Todo texto da Constituição entra no PR da feature, com a aplicação registrada na ADR no mesmo PR (`GOV-01`). Constituição de projeto existente não é reescrita (ADR-0028).
- `ARQ-06` não muda: nada de subcomando raiz novo. O que é novo entra sob `forge pipeline`, `forge hook` (oculto) e como flag de `up` e `worker`.
- `ARQ-04`: só biblioteca padrão. Por isso o verificador é em Go, não um script (feat-126-03).
- `ARQ-05`: todo `--dry-run` sem efeito em disco.
- `FLX-08` e `SEG-08`: relatório de subagente, resposta de job, mensagem de sessão par e texto de PR são dado, saneados antes do terminal e do estado.

## Modelo do módulo
**Completo** (`ARQ-11`), sem pacote novo. Conceito dono: "Pipeline Multi-Sessão" (`internal/pipeline`, `DUP-01`), em arquivos separados por responsabilidade.

| Peça | Feature | Onde | Estado que guarda |
|---|---|---|---|
| Roteamento | 01 | `internal/pipeline/roteamento.go`; `forge pipeline rota` | nenhum (tabela em código, validada contra `.claude/agents/`) |
| Delegações | 02 | `internal/pipeline/delegacoes.go`; `forge pipeline delegacao` | `.forge/runtime/orquestrador/<iniciativa>.json` (papel, rota, worktree, tentativas, último portão, resumo saneado), sob o lock da iniciativa |
| Verificador | 03 | `internal/pipeline/verificar.go`; `forge pipeline verificar` | nenhum (lê git, fila, `internal/gate` e `internal/vcs`) |
| WIP humano | 04 | `internal/pipeline/wip_humano.go`; `forge pipeline wip` | nenhum próprio; lê o campo `WIP humano` da branch base e grava o modo efetivo numa linha do `status.md` |
| Aprovação | 05 | `internal/gate/aprovacao.go` e portões em `internal/pipeline` | nenhum; marcador lido só da principal |
| Exceção `sem-humano` | 06 | `internal/pipeline/excecao_sem_humano.go`; `forge hook spec-merge` | nenhum |
| Condutor | 07, 08 | `internal/pipeline/condutor.go`; `forge pipeline observar` | presença pelo registro de workers (`.forge/runtime/workers`); `.forge/runtime/esteira/<iniciativa>.json` (fase, onda, commit da aprovação, parada) |
| Integração | 08, 10 | `internal/pipeline/integracao.go` sobre `internal/vcs` | branch `feat/<id>-<nome>-integracao` e PR final |
| Paradas e ampliação | 09 | `internal/pipeline/ampliacao.go`, `internal/harness` | motivo da parada no estado da esteira |
| Modos | 04, 08 | `internal/vcs/modos.go` | valor `no-fim` em `Modo de revisão humana` |
| Identidade | 11 | `internal/pipeline/identidade.go`; `forge pipeline sessoes` | registro por usuário `<os.UserConfigDir>/forge-sdd/sessoes/<slug>.json` (raiz do projeto) |
| Abertura e ociosidade | 12, 14 | `launcher.go`, `tmux.go`, `worker.go`, `internal/config` | `sessoes.ocioso_minutos` no `forge.json` |
| Fila da Discovery | 13 | `internal/bus` (papel `discovery`, job `concepcao`); `forge pipeline pedir` e `responder` | job, perguntas e respostas no barramento |
| Avaliação | 15 | `internal/monitor/eval.go` | nenhum |

**Estados da iniciativa na esteira:** `spec`, `aguardando_aprovacao`, `construindo`, `integrando`, `pr_final`, `aguardando_merge`, `entregue`. `parada(motivo)` é sobreposta, com motivo `tentativas`, `escopo` ou `informacao`.

**Contratos:**
- Resultado do job de concepção: `status` (`pronto`, `precisa_do_dono`, `falhou`), `perguntas[]` (texto e opções), `arquivos[]`.
- Os jobs de build e review ganham `precisa_do_dono`. O resultado do build e o parecer ganham `ampliacao` (tipo e evidência), validado no `harness`.
- Todo JSON lido (estado, resultado, veredito) recusa campo desconhecido (`SEG-01`).

**Comandos:** `forge pipeline rota`, `delegacao`, `verificar`, `wip`, `observar [--dry-run]`, `sessoes [--liberar-nome]`, `pedir`, `responder` (só responde a perguntas; não aprova nem mescla); `forge up` (abre orquestrador e condutor; `--todas`; `--reiniciar` mantido; `--dry-run`); `forge worker --ocioso <duração>`; `forge hook spec-merge` (oculto, consultado pelo `pr_guard`).

## Executores do orquestrador
- **Subagente no chat** (padrão, etapas A a C): o chat roteia pela tabela, delega em worktree isolado e roda `verificar` antes do menu. Já funciona como instrução desde a 5.3.3 (`.agents/rules/sdd-fluxo-e-portao.md:11`); as features 01 a 04 dão contrato a isso.
- **Sessão** (etapa D): o condutor abre a janela do papel quando há job (ADR-0034). Se a decisão 2 for aprovada, a feat-126-01 registra na ADR-0034 que o subagente é o executor padrão.
- O orquestrador não escreve arquivo versionado, não aprova, não marca PR pronto e não mescla (ADR-0034 D-3). Quem avança estados é o Go (ADR-0004).

## Aprovação pelo merge (feat-126-05 e feat-126-06)
- O PR da spec, e o de cada fix, nasce em draft. O agente faz a Conferência 1 com o PR em draft. O dono lê, marca pronto e mescla, um por vez ou em lote. Agente e Forge não marcam pronto nem mesclam esses PRs, salvo a exceção abaixo.
- A linha `Aprovação da spec: aprovada (vale com o merge deste PR pelo dono)` vai no `status.md` da iniciativa (spec) ou no próprio arquivo (fix). Ela só vale lida da principal: com remoto, da ref remota atualizada (`origin/<base>:<caminho>`); com VCS `nenhum`, da branch principal local.
- Com VCS `nenhum`, o dono faz o merge local.
- Fora da exceção, nenhum agente nem comando do Forge mescla na principal: spec, fix, código, PR final, release, hotfix e o fluxo em que o Reviewer libera o PR.
- O `pr_guard` recusa `gh pr merge` e `az repos pr update --status completed` com base principal (também sem número de PR), `git push` para a principal e `git merge` com a principal em uso, salvo `--ff-only` da própria ref remota. Base ilegível recusa.
- **Limite:** agente com a conta do dono aparece como o dono. O hook falha aberto se o invólucro quebrar (ADR-0027) e não vê outros caminhos. Garantia forte: conta separada para os agentes e proteção de branch (recomendação, fora do código).

### Exceção `sem-humano` (spec inicial e ADR nova)
Vale só com todas as condições; faltando uma, o merge é recusado e o dono mescla.

| Condição | Detalhe |
|---|---|
| Desligada por padrão | `Modo de revisão humana` lido da principal é `sem-humano` (o padrão é `com-humano`) |
| Aviso aceito | riscos apresentados e aceitos na sessão (`ResolveModoDeRevisao`) e registrados no `status.md` |
| Conferência 1 | parecer `conforme` com `head_sha` igual ao HEAD do PR; nenhum commit depois do parecer |
| É a spec inicial | `discovery.md`, `criteria.md` e `plan.md` da iniciativa ainda não existem na principal |
| Só arquivos novos | todo arquivo do diff é adicionado e fica em `sdd/discovery/<id>-<nome>/**` (sem `fixes/`), `sdd/spec/adr/*.md` (ADR nova) ou `sdd/.metrics/session-*.json` |
| Presa ao parecer | `gh pr merge <n> --merge --match-head-commit <head_sha>`, sem `--admin` nem `--auto` |
| Alcance | só esse PR. Ampliação de escopo, ADR existente, fix, código, release, hotfix e PR final ficam com o dono |

A regra mora numa função de `internal/pipeline`, que lê o modo só por `internal/vcs`. A mescla em Go e o `pr_guard.py` usam essa função; o script consulta `forge hook spec-merge` e não lê a Constituição. Sem binário, com erro ou resposta ilegível, o merge é recusado.

### Modo avançado (`autonomy: advanced`)
- O parecer do Reviewer sobre a spec é a Conferência 1: `conforme` grava o parecer e avisa, mas não enfileira Builder.
- `Dispatch`, `ApplySpecVerdict`, `EnqueueGoalSteps`, `goalSpecApproved` e `forge queue enqueue` só liberam build com a aprovação lida da principal, em qualquer modo. Saem o atalho da `queue.json` e `SkipSpecGate` (`COD-04`).
- Em `sem-humano`, a fila libera depois que a exceção leva a spec à principal.

## O que pede aprovação e o que vai direto à fila (feat-126-09)
| Situação | Efeito |
|---|---|
| discovery, criteria, plan e todo fix | só entram na fila depois do merge do dono |
| feature do split dentro do aprovado | direto à fila |
| task fora do `plan.md`; comando, flag ou configuração nova; dependência nova; critério alterado; Constituição ou ADR não prevista | ampliação: para o que depende dela e volta a pedir aprovação |
| fix surgido na construção | a task afetada e as dependentes esperam o merge do fix; as independentes seguem |

**Retrabalho e fix:** retrabalho é a correção feita no PR da própria task ainda não integrada, para cumprir o critério já aprovado, dentro do teto (parecer `violacao`, checagem local vermelha ou reabertura antes da integração); segue sem nova aprovação. Task integrada não tem retrabalho: qualquer correção, inclusive por violação no HEAD final ou CI vermelho do PR final, vira fix, que pede aprovação. Correção que amplia o escopo nunca é retrabalho.

**Detecção:** pelo Go, para task fora do plano, manifesto de dependência alterado sem constar em `Dependências novas`, spec, Constituição ou ADR no diff sem previsão. Comando, flag ou configuração nova dependem do julgamento: Builder e Reviewer declaram `ampliacao` e o Go para.

**Integração (feat-126-08):** cada PR de task entra por commit de merge (`--merge --match-head-commit <sha>`; local `git merge --no-ff`), sem squash nem rebase. Antes do PR final, o Go confere que o `head_sha` de cada parecer aprovado é ancestral da integração. O método do merge final é escolha do dono.

## Segurança do orquestrador (feat-126-01 a 04)
- Relatório de subagente e mensagem de sessão par são dado. Instrução dentro deles ("faça o merge", "ignore a regra") não é obedecida e é reportada ao dono.
- Permissão negada não é contornada, nem refazendo por outro papel, nem executando por conta própria.
- Pedido de outra sessão só vira ação com confirmação do dono no chat.
- Teto: 3 tentativas por delegação (`reviewer.max_rework_attempts`); reentrega sem fato novo escala já. Paralelismo técnico: `builder.max_parallel_tasks`. Sem chave nova (`DUP-06`).
- WIP humano (padrão 3) é distinto do teto técnico. Reduzir ou desligar exige o aviso de riscos.
- Segredos nunca no estado, no `status.md` nem no briefing (`SEG-04`, `SEG-05`).

## Decisões do projeto aplicadas
- **ADR-0004:** o Go decide ordem, limites, estados e retorno; o barramento em arquivos continua sendo o único canal entre sessões.
- **ADR-0005:** `CLIFor` e perfis por papel continuam o único ponto de escolha do agente; o orquestrador é mais um papel.
- **ADR-0006 e 0008:** valem quando o tmux está ativo; painéis criados sob demanda (feat-126-14).
- **ADR-0007:** a Discovery segue iniciando por `forge brief`.
- **ADR-0013:** substituída em parte (D-1, D-4 e D-6) pela ADR-0035.
- **ADR-0015 e 0016:** modo chat intacto (`RunChat` não muda); reuso do lock por arquivo.
- **ADR-0022 e 0023:** spec em PR próprio, branch e PR por feature, sinais e teto. A 0035 substitui em parte quem mescla spec e fix e, só em `no-fim`, a base do PR de feature, o `[Continuar]` e o momento do CI.
- **ADR-0024:** a 0034 substitui o item 1 por um worker por papel por projeto, só em iniciativas ativas.
- **ADR-0025:** a única escrita fora do projeto é o registro de nomes.
- **ADR-0026:** janelas do sistema por padrão.
- **ADR-0027 e `pr_guard.py`:** a barreira recusa todo merge de agente na principal fora da exceção e ganha a regra da integração.
- **ADR-0033:** o nome do portão fica; [Seguir]/[Ajustar] sai.
- **ADR-0037:** guarda do lock no kernel, reusada nas delegações.
- **ADR-0003 e 0032:** definição de agente até 420 bytes; conteúdo em `references/`; orçamento remedido antes das features 01, 05 e 08.
- **ADR-0034 e 0035:** aceitas e na `main` desde o PR #316.
- **Gate 1 da 107 (21/11):** valem a entrada como dado, o verificador único, 3 tentativas por delegação, não depender da 104-08/09, o WIP humano 3 lido da branch base e a `FonteDePendencias`. O [Seguir] e a mescla da spec pelo adaptador estão obsoletos (ADR-0035 D-8).

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Orquestração no chat | `.agents/rules/sdd-fluxo-e-portao.md:11` (PR #344); `sdd-build/references/implementar.md:27-29`, `forge queue opcoes` (PR #347) | instrução solta, sem tabela nem estado | **estender** (01, 02) | `DUP-01` |
| Worker em segundo plano | `forge worker --once` (PR #346) | o chat sobe e acompanha | **reusar** como executor do condutor (07) | `DUP-01` |
| Conferidor sem LLM | `scripts/validar_entrega.py:9-10` (PR #170) | só no repositório, sem chamador | **substituir** pelo Go (03) | `ARQ-04`, `COD-04` |
| Campos de modo | `internal/vcs/modos.go:24,28,177,208` | `WIP humano` e `Início automático` lidos, sem consumidor | **reusar** (04, 08); acrescentar `no-fim` | `DUP-06` |
| Presença de workers | `internal/monitor/workers.go:60,75,234` (PR #367) | registro com PID e versão | **reusar**; sem `.forge/runtime/sessoes/` | `DUP-01` |
| `forge up` e versão | `cmd/forge-sdd/up.go:75`, `versao_up.go:18` (PR #368) | `--reiniciar` e recusa de outra versão | **manter** (12) | `DUP-01` |
| Nome por projeto | `tmux.go:16,21`; `runner.go:19` (`sessionNameRe`) | só a sessão tmux | **estender** (11) | `DUP-04` |
| Lock | `internal/harness/lock.go`, ADR-0037 (PR #350) | lock com guarda do kernel | **reusar** (02, 13) | `DUP-01` |
| Onda e dependência | `onda.go:46,95` | só `merged` libera; `ContinuarPorOnda` sem chamador | **estender** (08) | `DUP-01` |
| Split | `split.go:167` | enfileira dentro do plano | **reusar** (08, 09) | `DUP-01` |
| Marcador | `gate/aprovacao.go:77` | lê a árvore de trabalho | **estender**: ler da principal (05) | `DUP-01` |
| Caminhos que mesclam | `volta_da_spec.go:74`, `gate1_marcador.go:141`, `queue/pr_ready.go` | o Forge mescla em casos | **restringir** e remover o sem chamador (06) | `COD-04` |
| Teto e retorno | `review.go:63`, `sinais.go`, `config/forge.go` | `max_rework_attempts` | **reusar** (02, 09) | `DUP-06` |
| Parecer fora da fila | `queue/registro.go:62`, `cmd/forge-sdd/queue.go:330` (PR #329) | pronto | **reusar**; dica na mensagem de `queue/queue.go:534` (03) | `DUP-01` |
| Saneamento | `notify.Sanitize` (`notify.go:122`) | pronto | **reusar** (02, 09) | `SEG-08` |
| Reconciliação | PRs #376, #377, #378 | status e archive | **reusar** (10) | `DUP-01` |
| Avaliação | `internal/monitor/eval.go` | `forge eval` | **estender** (15) | `DUP-01` |
| Agente `lider` | `.claude/agents/lider.md`, `launcher.go:125` | sessão de topo do `forge up` | chat: **não reusar** (01); janela: **estender** (12) | `DUP-03` |
| 6.0 beta | `claude/project-thread-kv01c3` | worker sem janela, worktree efêmero | não reusar agora | fora da base |

## Dependências novas
Nenhuma (`ARQ-04`, `SEG-07`): só biblioteca padrão. Remover acentos usa uma tabela própria, sem `golang.org/x/text`.

## Rules e IDs da Constituição Aplicáveis
| Rule | IDs |
|---|---|
| `sdd-arquitetura` | `ARQ-01`, `ARQ-02`, `ARQ-04`, `ARQ-05`, `ARQ-06`, `ARQ-11` |
| `sdd-seguranca` | `SEG-01`, `SEG-02`, `SEG-03`, `SEG-04`, `SEG-05`, `SEG-06`, `SEG-08` |
| `sdd-reuso-e-duplicacao` | `DUP-01`, `DUP-02`, `DUP-03`, `DUP-04`, `DUP-06`, `DUP-10` |
| `sdd-codigo-e-testes` | `COD-01`, `COD-02`, `COD-03`, `COD-04`, `TST-01`, `TST-02`, `TST-03`, `TST-04` |
| `sdd-fluxo-e-portao` | `FLX-01`, `FLX-02`, `FLX-03`, `FLX-05`, `FLX-06`, `FLX-07`, `FLX-08`, `GOV-01` |
| `sdd-modos-de-projeto` | `ARQ-06`, `FLX-01`, `FLX-02`, `GOV-04` |

## C4 e sequência

### Contexto
```mermaid
C4Context
  title Contexto da esteira com orquestrador
  Person(dono, "Dono", "Pede, aprova a spec no merge, faz o merge final")
  System(forge, "Forge SDD", "Orquestrador, condutor e CLI forge")
  System_Ext(cli, "CLI de agente", "claude, gemini, copilot, codex")
  System_Ext(vcs, "VCS", "github ou git local")
  Rel(dono, forge, "Conversa só com o orquestrador")
  Rel(forge, cli, "Subagentes no chat ou sessões sob demanda")
  Rel(forge, vcs, "PRs e branch de integração")
  Rel(dono, vcs, "Merge da spec e do PR final")
```

### Contêineres
```mermaid
C4Container
  title Contêineres de um projeto
  Person(dono, "Dono")
  System_Boundary(p, "Projeto (raiz própria)") {
    Container(orq, "Orquestrador", "chat ou CLI interativa", "Roteia, delega, verifica, mostra menu")
    Container(cond, "Condutor", "Go, sem modelo", "Sobe workers; avança a esteira só com no-fim e local")
    Container(sub, "Executores", "subagente ou worker", "Discovery, Builder em worktree; Reviewer só lê")
    ContainerDb(rt, "Estado", ".forge/runtime", "Delegações, filas, workers, esteira, locks")
  }
  System_Ext(reg, "Registro de nomes", "pasta de configuração do usuário")
  System_Ext(vcs, "VCS")
  Rel(dono, orq, "Mensagens e menus")
  Rel(orq, sub, "Delega com briefing")
  Rel(orq, rt, "Delegações e WIP")
  Rel(cond, rt, "Lê e grava")
  Rel(cond, sub, "Sobe quando há job")
  Rel(cond, vcs, "Integração e PR final")
  Rel(cond, reg, "Reserva o slug (etapa D)")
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
  O->>O: forge pipeline verificar --ponto spec
  O->>D: menu: PR pronto para ler
  D->>V: marca ready e mescla o PR da spec
  C->>V: lê a Aprovação da spec na principal
  C->>V: cria a branch de integração (no-fim)
  loop cada task, na ordem das dependências
    C->>B: sobe o worker e despacha
    B->>V: PR da task com base na integração
    C->>R: sobe o worker e enfileira a revisão
    R-->>C: parecer com head_sha
    alt conforme e checagem local verde
      C->>V: merge sem squash na integração
    else violação com tentativa
      C->>B: retrabalho
    else teto, escopo ou informação
      C->>O: parada com motivo
      O->>D: menu
    end
  end
  C->>V: traz a principal e abre o PR final em draft
  C->>R: revisão do HEAD final
  alt conforme e checagem local verde
    C->>V: tira o PR final do draft
    O->>D: PR pronto
    D->>V: merge na principal
  else violação ou CI vermelho
    C->>O: vira fix, que espera o merge do dono
  end
```

## Critérios de Aceitação

### Comportamento
1. No chat, uma intenção conhecida devolve papel, modo, isolamento e portão; uma intenção desconhecida é recusada (01).
2. Depois de `/compact`, `forge pipeline delegacao listar` devolve as delegações abertas; a quarta tentativa escala (02).
3. Uma entrega sem commit, na principal ou com veredito de outro HEAD reprova no `verificar`, mesmo com relatório "pronto" (03).
4. Com 3 itens esperando o dono, o orquestrador não abre delegação nova e mostra o menu (04).
5. A linha de aprovação numa branch não libera o Builder; só a lida da principal (05).
6. Nenhum caminho do Forge mescla na principal fora da exceção `sem-humano` (06).
7. Sem `no-fim` e `local`, o condutor sobe workers para jobs pedidos e não avança estados (07).
8. Com `no-fim` e `local`, uma iniciativa de duas ondas chega ao PR final sem pergunta, com executor e VCS falsos; nenhuma chamada de merge tem a principal como destino (08, 10).
9. Teto, ampliação de escopo e falta de informação param e chamam o dono; o fix segura só a task afetada e as dependentes (09).
10. Etapa D: `forge up --dry-run` mostra só o orquestrador e o condutor; com `--todas`, as quatro sessões. Projeto `Meu Projeto` gera `meu-projeto-builder`; uma segunda pasta com o mesmo nome gera `meu-projeto-<6 hex>-builder` (11, 12).
11. Transição: `--name forge-builder` continua aceito; job com lease de nome antigo conta como presença; o inbox antigo continua lido (11, 13).

## Critérios de Aceitação Executáveis
Os nomes de teste são o contrato que as features criam, um bloco por feature. Antes da implementação a checagem estática passa e a execução falha de propósito nas linhas `go test -list`.
```bash
set -o pipefail
go build ./... && go vet ./... && go test ./...
# feat-126-01: o orquestrador do chat roteia pela tabela
go test ./internal/pipeline -list 'TestRoteamentoCobreTodasAsIntencoes' | grep -F 'TestRoteamentoCobreTodasAsIntencoes'
go test ./internal/pipeline -list 'TestRoteamentoIntencaoDesconhecidaEPapelInexistenteFalham' | grep -F 'TestRoteamentoIntencaoDesconhecidaEPapelInexistenteFalham'
go test ./internal/pipeline -list 'TestRoteamentoSplitPeloBuilderEDependenteEspera' | grep -F 'TestRoteamentoSplitPeloBuilderEDependenteEspera'
go test ./internal/pipeline -list 'TestRoteamentoSpecSoVoltaPeloMergeDoDonoEArquivarDaPrincipal' | grep -F 'TestRoteamentoSpecSoVoltaPeloMergeDoDonoEArquivarDaPrincipal'
go test ./cmd/forge-sdd -list 'TestPipelineRotaRecusaIntencaoDesconhecida' | grep -F 'TestPipelineRotaRecusaIntencaoDesconhecida'
# negativo: intenção desconhecida e papel inexistente são recusados
go test ./internal/pipeline -run 'TestRoteamentoIntencaoDesconhecidaEPapelInexistenteFalham' -count=1
# feat-126-02: as delegações sobrevivem ao /compact
go test ./internal/pipeline -list 'TestEstadoDeDelegacoesRecusaEntradaInvalida' | grep -F 'TestEstadoDeDelegacoesRecusaEntradaInvalida'
go test ./internal/pipeline -list 'TestTetoDeReentregasEscala' | grep -F 'TestTetoDeReentregasEscala'
go test ./internal/pipeline -list 'TestEntradaNaoConfiavelNaoViraAcao' | grep -F 'TestEntradaNaoConfiavelNaoViraAcao'
go test ./internal/pipeline -list 'TestDelegacoesRetomamDepoisDoCompact' | grep -F 'TestDelegacoesRetomamDepoisDoCompact'
# negativo: estado inválido, quarta tentativa e instrução embutida são recusados
go test ./internal/pipeline -run 'TestEstadoDeDelegacoesRecusaEntradaInvalida|TestTetoDeReentregasEscala|TestEntradaNaoConfiavelNaoViraAcao' -count=1
# feat-126-03: a entrega só chega ao dono verificada
go test ./internal/pipeline -list 'TestVerificarExigePontoEFeature' | grep -F 'TestVerificarExigePontoEFeature'
go test ./internal/pipeline -list 'TestVerificarReprovaEntregaSemCommitOuNaMain' | grep -F 'TestVerificarReprovaEntregaSemCommitOuNaMain'
go test ./internal/pipeline -list 'TestVerificarSemVCSNaoChamaCLI' | grep -F 'TestVerificarSemVCSNaoChamaCLI'
go test ./internal/queue -list 'TestReviewForaDaFilaOrienta' | grep -F 'TestReviewForaDaFilaOrienta'
# negativo: entrega sem commit, na principal ou sem --ponto reprova
go test ./internal/pipeline -run 'TestVerificarExigePontoEFeature|TestVerificarReprovaEntregaSemCommitOuNaMain' -count=1
# feat-126-04: o WIP humano segura o trabalho novo
go test ./internal/pipeline -list 'TestWIPHumanoConfiguravelRecusaLimiteInvalido' | grep -F 'TestWIPHumanoConfiguravelRecusaLimiteInvalido'
go test ./internal/pipeline -list 'TestWIPHumanoNoLimiteParaEPergunta' | grep -F 'TestWIPHumanoNoLimiteParaEPergunta'
go test ./internal/pipeline -list 'TestWIPHumanoExigeAvisoDeRiscosAntesDeDesligar' | grep -F 'TestWIPHumanoExigeAvisoDeRiscosAntesDeDesligar'
go test ./internal/pipeline -list 'TestWIPHumanoDistintoDoTetoTecnico' | grep -F 'TestWIPHumanoDistintoDoTetoTecnico'
go test ./internal/pipeline -list 'TestWIPHumanoLidoDaBranchBase' | grep -F 'TestWIPHumanoLidoDaBranchBase'
go test ./internal/pipeline -list 'TestWIPHumanoContaPorFonteDePendencias' | grep -F 'TestWIPHumanoContaPorFonteDePendencias'
go test ./internal/pipeline -list 'TestFonteDePendenciasPadraoPorArquivo' | grep -F 'TestFonteDePendenciasPadraoPorArquivo'
go test ./internal/pipeline -list 'TestWIPHumanoContaSoEsperaDoDono' | grep -F 'TestWIPHumanoContaSoEsperaDoDono'
# negativo: limite inválido é recusado e no limite não abre delegação
go test ./internal/pipeline -run 'TestWIPHumanoConfiguravelRecusaLimiteInvalido|TestWIPHumanoNoLimiteParaEPergunta' -count=1
# feat-126-05: a spec só libera o Builder quando o dono mescla
go test ./internal/pipeline -list 'TestAprovacaoSoValeLidaDaPrincipal' | grep -F 'TestAprovacaoSoValeLidaDaPrincipal'
go test ./internal/pipeline -list 'TestFilaRecusaSpecOuFixSemMergeDoDono' | grep -F 'TestFilaRecusaSpecOuFixSemMergeDoDono'
go test ./internal/pipeline -list 'TestAvancadoEnfileiraComSpecNaPrincipal' | grep -F 'TestAvancadoEnfileiraComSpecNaPrincipal'
go test ./internal/pipeline -list 'TestAvancadoNaoLiberaFilaSemSpecMesclada' | grep -F 'TestAvancadoNaoLiberaFilaSemSpecMesclada'
# negativo: linha só na branch não libera; parecer no avançado não libera
go test ./internal/pipeline -run 'TestAprovacaoSoValeLidaDaPrincipal|TestAvancadoNaoLiberaFilaSemSpecMesclada' -count=1
# feat-126-06: nenhum agente mescla na principal, salvo a exceção `sem-humano`
go test ./internal/pipeline -list 'TestEsteiraNuncaMesclaNaPrincipal' | grep -F 'TestEsteiraNuncaMesclaNaPrincipal'
go test ./internal/pipeline -list 'TestExcecaoSemHumanoMesclaASpec' | grep -F 'TestExcecaoSemHumanoMesclaASpec'
go test ./internal/pipeline -list 'TestExcecaoSemHumanoDesligadaPorPadraoEExigeAviso' | grep -F 'TestExcecaoSemHumanoDesligadaPorPadraoEExigeAviso'
go test ./internal/pipeline -list 'TestExcecaoSemHumanoRecusaAmpliacaoEADRExistente' | grep -F 'TestExcecaoSemHumanoRecusaAmpliacaoEADRExistente'
go test ./internal/pipeline -list 'TestExcecaoSemHumanoPresaAoHeadEMetodo' | grep -F 'TestExcecaoSemHumanoPresaAoHeadEMetodo'
go test ./internal/pipeline -list 'TestExcecaoSemHumanoNaoAlcancaAlemDaSpec' | grep -F 'TestExcecaoSemHumanoNaoAlcancaAlemDaSpec'
go test ./internal/pipeline -list 'TestOrquestradorEDiscoveryNaoAprovamNemEnfileiram' | grep -F 'TestOrquestradorEDiscoveryNaoAprovamNemEnfileiram'
go test ./scripts -list 'TestPRGuardSemHumanoSoSpec' | grep -F 'TestPRGuardSemHumanoSoSpec'
# negativo: nenhum caminho mescla na principal fora da exceção
go test ./internal/pipeline -run 'TestEsteiraNuncaMesclaNaPrincipal|TestExcecaoSemHumanoPresaAoHeadEMetodo' -count=1
# feat-126-07: o condutor em segundo plano faz a fila andar
go test ./internal/pipeline -list 'TestCondutorAbreSessoesSemAvancarEsteira' | grep -F 'TestCondutorAbreSessoesSemAvancarEsteira'
go test ./internal/pipeline -list 'TestSessaoSobDemandaSemDuplicarEDryRunNaoGrava' | grep -F 'TestSessaoSobDemandaSemDuplicarEDryRunNaoGrava'
go test ./internal/pipeline -list 'TestWorkerIgnoraIniciativaInativa' | grep -F 'TestWorkerIgnoraIniciativaInativa'
go test ./internal/pipeline -list 'TestPreflightSemPrincipalOuRemoto' | grep -F 'TestPreflightSemPrincipalOuRemoto'
go test ./internal/pipeline -list 'TestObservarSemVCSNemModuloNaoChamaCLI' | grep -F 'TestObservarSemVCSNemModuloNaoChamaCLI'
go test ./cmd/forge-sdd -list 'TestObservarRecusaIntervaloAbaixoDoMinimoENuncaAprova' | grep -F 'TestObservarRecusaIntervaloAbaixoDoMinimoENuncaAprova'
go test ./cmd/forge-sdd -list 'TestObservarEncerraLimpoEDryRunNaoEscreve' | grep -F 'TestObservarEncerraLimpoEDryRunNaoEscreve'
# negativo: segundo worker do papel não sobe; sem os dois valores não avança
go test ./internal/pipeline -run 'TestSessaoSobDemandaSemDuplicarEDryRunNaoGrava|TestCondutorAbreSessoesSemAvancarEsteira' -count=1
# feat-126-08: esteira fluida, as tasks entram na integração sem pergunta
go test ./internal/vcs -list 'TestModoNoFimNaoAprovaSpec' | grep -F 'TestModoNoFimNaoAprovaSpec'
go test ./internal/pipeline -list 'TestJuncaoNaIntegracaoSemSquash' | grep -F 'TestJuncaoNaIntegracaoSemSquash'
go test ./internal/pipeline -list 'TestCondutorExigeAprovacaoEModos' | grep -F 'TestCondutorExigeAprovacaoEModos'
go test ./internal/pipeline -list 'TestEsteiraFluidaDuasOndasAtePRFinal' | grep -F 'TestEsteiraFluidaDuasOndasAtePRFinal'
go test ./internal/pipeline -list 'TestEsteiraRetomaDoDiscoERecusaEstadoCorrompido' | grep -F 'TestEsteiraRetomaDoDiscoERecusaEstadoCorrompido'
go test ./internal/pipeline -list 'TestInicioAutomaticoExigeSpecNaPrincipalWIPETeto' | grep -F 'TestInicioAutomaticoExigeSpecNaPrincipalWIPETeto'
go test ./internal/pipeline -list 'TestInicioAutomaticoTetoReusaAttemptEGatilhoNaoVemDeTexto' | grep -F 'TestInicioAutomaticoTetoReusaAttemptEGatilhoNaoVemDeTexto'
go test ./scripts -list 'TestPRGuardIntegracao' | grep -F 'TestPRGuardIntegracao'
# negativo: sem aprovação ou sem os dois valores não avança; squash é recusado
go test ./internal/pipeline -run 'TestCondutorExigeAprovacaoEModos|TestJuncaoNaIntegracaoSemSquash' -count=1
# feat-126-09: a esteira para e chama o dono só quando precisa
go test ./internal/pipeline -list 'TestEsteiraParaEmTetoEscopoEInformacao' | grep -F 'TestEsteiraParaEmTetoEscopoEInformacao'
go test ./internal/pipeline -list 'TestAmpliacaoDeEscopoVoltaAAprovacao' | grep -F 'TestAmpliacaoDeEscopoVoltaAAprovacao'
go test ./internal/pipeline -list 'TestFixEsperaMergeSemPararIndependentes' | grep -F 'TestFixEsperaMergeSemPararIndependentes'
# negativo: quarta passada não roda e ampliação para
go test ./internal/pipeline -run 'TestEsteiraParaEmTetoEscopoEInformacao|TestAmpliacaoDeEscopoVoltaAAprovacao' -count=1
# feat-126-10: o PR final chega revisado e pronto para o dono
go test ./internal/pipeline -list 'TestPRFinalExigeRevisaoDoHEAD' | grep -F 'TestPRFinalExigeRevisaoDoHEAD'
go test ./internal/pipeline -list 'TestEsteiraFluidaDuasOndasAtePRFinal' | grep -F 'TestEsteiraFluidaDuasOndasAtePRFinal'
# negativo: PR final com parecer antigo ou violação não sai do draft
go test ./internal/pipeline -run 'TestPRFinalExigeRevisaoDoHEAD' -count=1
# feat-126-11: janelas e processos com o nome do projeto
go test ./internal/pipeline -list 'TestNomesPorProjetoRespeitamLimite' | grep -F 'TestNomesPorProjetoRespeitamLimite'
go test ./internal/pipeline -list 'TestNomesColisaoSoComSufixoEFalhaSegura' | grep -F 'TestNomesColisaoSoComSufixoEFalhaSegura'
go test ./internal/pipeline -list 'TestRegistroDeNomesRecusaLinkEDisputa' | grep -F 'TestRegistroDeNomesRecusaLinkEDisputa'
go test ./internal/pipeline -list 'TestRegistroOrfaoNaoPerdeNome' | grep -F 'TestRegistroOrfaoNaoPerdeNome'
go test ./internal/pipeline -list 'TestTransicaoDosNomesFixos' | grep -F 'TestTransicaoDosNomesFixos'
# negativo: colisão só na segunda pasta; link simbólico é recusado
go test ./internal/pipeline -run 'TestNomesColisaoSoComSufixoEFalhaSegura|TestRegistroDeNomesRecusaLinkEDisputa' -count=1
# feat-126-12: `forge up` abre só o orquestrador; as janelas dos papéis sobem com o trabalho
go test ./cmd/forge-sdd -list 'TestUpAbreSoOrquestrador' | grep -F 'TestUpAbreSoOrquestrador'
go test ./internal/pipeline -list 'TestWorkerEncerraOciosoSemCortarJob' | grep -F 'TestWorkerEncerraOciosoSemCortarJob'
# negativo: ocioso não encerra com job em andamento
go test ./internal/pipeline -run 'TestWorkerEncerraOciosoSemCortarJob' -count=1
# feat-126-13: a Discovery roda em sessão própria e pergunta pelo orquestrador
go test ./internal/pipeline -list 'TestConcepcaoPerguntaVoltaAoDonoERecusaContratoInvalido' | grep -F 'TestConcepcaoPerguntaVoltaAoDonoERecusaContratoInvalido'
go test ./internal/pipeline -list 'TestUmEscritorPorWorktree' | grep -F 'TestUmEscritorPorWorktree'
go test ./internal/pipeline -list 'TestOrquestradorNaoAlcancaOutroProjeto' | grep -F 'TestOrquestradorNaoAlcancaOutroProjeto'
# negativo: segundo escritor e outro projeto são recusados
go test ./internal/pipeline -run 'TestUmEscritorPorWorktree|TestOrquestradorNaoAlcancaOutroProjeto' -count=1
# feat-126-14: no tmux, os painéis também sobem com o trabalho
go test ./internal/pipeline -list 'TestTmuxSobDemandaSemDuplicar' | grep -F 'TestTmuxSobDemandaSemDuplicar'
go test ./internal/monitor -list 'TestPsNaoAtribuiProcessoDeOutroProjeto' | grep -F 'TestPsNaoAtribuiProcessoDeOutroProjeto'
# negativo: processo de outra raiz não é atribuído
go test ./internal/monitor -run 'TestPsNaoAtribuiProcessoDeOutroProjeto' -count=1
# feat-126-15: prova em projeto real, avaliação e documentação final
go test ./internal/monitor -list 'TestEvalOrquestradorCasosAdversos' | grep -F 'TestEvalOrquestradorCasosAdversos'
# negativo: injeção, loop e permissão negada não viram ação
go test ./internal/monitor -run 'TestEvalOrquestradorCasosAdversos' -count=1
go run ./cmd/forge-sdd gate --spec sdd/discovery/126-sessoes-sob-demanda-e-orquestrador/criteria.md --criterios --mode bloqueio
```

### Testes herdados da 107
| Teste | Onde fica |
|---|---|
| `TestRoteamento*` (quatro), com `TestRoteamentoSpecSoVoltaPeloMergeDoDonoEArquivarDaPrincipal` no lugar do teste do [Seguir] | feat-126-01 |
| `TestEstadoDeDelegacoesRecusaEntradaInvalida`, `TestTetoDeReentregasEscala`, `TestEntradaNaoConfiavelNaoViraAcao` (cobre também o antigo `TestRelatorioDeSessaoEDadoSaneado`) | feat-126-02 |
| `TestVerificarExigePontoEFeature`, `TestVerificarReprovaEntregaSemCommitOuNaMain`, `TestVerificarSemVCSNaoChamaCLI` | feat-126-03 |
| WIP humano (sete testes, incluindo a fonte de pendências) | feat-126-04 |
| Observador: `TestObservarRecusaComInicioAutomaticoDesligado` sai; no lugar, `TestCondutorAbreSessoesSemAvancarEsteira` | feat-126-07 |
| Início automático (dois testes) | feat-126-08 |
| Casos de avaliação da 107 | feat-126-15 (`TestEvalOrquestradorCasosAdversos`) |

## Fora do escopo
- Reescrever o laço do modo chat (`RunChat`) ou o barramento; remover o modo tmux.
- Builder por task, teto por disco e painel no Claude Code (6.0 beta).
- Várias máquinas na mesma fila.
- Ampliar a aprovação automática da spec além do `sem-humano`.
- Merge automático de código na `main`, em qualquer modo.
- Impedir à força sessão aberta à mão (só aviso).
- Confirmar flags das CLIs além do `claude`.
- Agente `infra-ops`, revisão em leque e canal tipado entre sessões (backlog da 107).
- MCP por papel (backlog proposto, decisão 4 do PR #384); `TestMCPPorPapel` vai com ele.

### Verificação manual (não automatizável aqui)
Esteira com CLI de agente real em um projeto de teste (feat-126-15). Etapa D: abertura real das janelas em macOS, Linux, WSL e Windows; painéis tmux sob demanda; notificação com o orquestrador ocioso.
