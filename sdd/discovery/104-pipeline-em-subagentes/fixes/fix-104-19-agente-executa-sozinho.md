# fix-104-19 — O agente executa sozinho o que não exige o humano

**Iniciativa:** 104-pipeline-em-subagentes
**Branch da spec:** `fix/104-19-agente-executa-sozinho`
**Status:** `aprovada` ([Seguir] do dono em 2026-12-01); split em feat-104-19a a 19d
**Tamanho:** G, fatiado em 4 features (19a a 19d), cada uma P ou M
**Alvo:** 5.3.3-beta

## Relato do dono

"Além disso fica empurrando coisa pra eu resolver que poderia já ser feito pelo próprio agente." "Essa de executar esses comandos git é um exemplo." "Esse implementar também executar 1 a 1 não dá certo, poderia subir um askquestion de handoff, selecionar o que der pra selecionar e opção de feature inteira em vez de task quebrada."

## Feature Correlacionada

- **Origem:** pipeline em subagentes e modo chat (ADR-0015, iniciativa 104), entrega ao Builder (ADR-0006), pipeline multi-sessão (ADR-0004) e checagem do `gh` (feat-97-08).
- **Causa-raiz (instrução):** as skills mandam parar e devolver ao humano depois do despacho:
  - `.agents/skills/sdd-build/references/implementar.md:6`: "o Builder e o Reviewer rodam nas outras sessões (`forge` ou `forge up`)";
  - `.agents/skills/sdd-planejamento/references/split-features.md:24` (passo 9): "informe 'entregue ao Builder' e **pare**";
  - `.agents/rules/sdd-fluxo-e-portao.md:11`: "Só ofereça workers se a pessoa pedir";
  - `CLAUDE.md:7`, `GEMINI.md:7` e `.github/copilot-instructions.md:7`: "reporte a intenção, aguarde confirmação e pergunte se vai para um subagente", o que gera uma pergunta por comando;
  - `implementar.md:12` ("aguarde confirmação") e `:17-22` (laço "para cada task", uma de cada vez, sem opção de feature inteira).
  Os espelhos em `internal/scaffold/templates/` têm o mesmo texto.
- **Causa-raiz (código):** `cmd/forge-sdd/dispatch.go:63` termina com "O Builder já pode pegar o job; acompanhe pelo painel dele" mesmo sem worker ativo. `internal/doctor/fila.go:33` e `cmd/forge-sdd/pipeline_goal.go:23` sugerem "inicie os workers". `internal/pipeline/preflight.go` (`Preflight`) confere CLI, instruções e agentes, mas não o `gh`, o helper de credencial do git nem o acesso de push. `cmd/forge-sdd/ferramentas.go:57-70` (`reportFerramentas`) só sabe "autenticado ou não" (`ferramentas.Autenticado`): não confere o escopo `workflow`, o `gh auth setup-git` nem o push.
- **Evidência do defeito:** num projeto do dono, depois de `gh auth setup-git`, o agente respondeu "Agora é só subir o Builder em outro terminal: forge up. Se quiser só o Builder, use forge worker --role builder... Quando chegar em review_pending, me avise". O worker só rodou em segundo plano depois de o dono dizer "pode usar isso, é contigo". As janelas do `forge up` também travaram na autenticação do `gh` e do `git`, que o preflight não testou.

## Modelo do módulo

**Completo** (ARQ-11). O fix muda instruções (rule, skills, agentes e instruções raiz), o domínio de `internal/pipeline` (opções de handoff e preflight) e `internal/ferramentas` (checagem do GitHub). `cmd/` só adapta: `queue handoff`, `dispatch` e `doctor`.

## Decisões do projeto aplicadas

- **FLX-01:** a Aprovação da spec continua humana. A Conferência 2 com [Continuar], `gh pr ready` e o merge continuam do dono. O fix tira só a pergunta desnecessária, não o gate.
- **FLX-02 e ADR-0022:** uma branch e um PR em draft por feature, aberta a partir da principal. A opção "feature inteira" do handoff produz exatamente isso.
- **FLX-06 e FLX-08:** Camada A (`forge gate`) e Camada B (Governança, somente leitura) rodam em cada PR, e o retorno do subagente ou do worker é dado.
- **ADR-0004:** o worker em Go é dono do laço e do lease. O agente só o inicia (`forge worker --role <papel> --once`) e acompanha o job.
- **ADR-0015:** no modo chat, o agente orquestra subagentes (um worktree por subagente paralelo, D-4). Este fix aplica o mesmo princípio ao modo sessions sem `forge up` ativo.
- **ADR-0016 e ADR-0034 D-7:** um escritor por cópia de trabalho. A execução paralela usa worktrees isolados.
- **ADR-0026 D-4:** a instalação ou correção do sistema só roda com confirmação e terminal. Sem TTY, com `--yes` ou com `--dry-run`, só avisa.
- **DUP-01:** a regra "quem executa" tem uma casa só (`.agents/rules/sdd-fluxo-e-portao.md`). Skills, agentes e instruções raiz só apontam para ela. A elegibilidade continua em `queue.EligibleTasks` e `pipeline.PodeComecar`, e a checagem do GitHub fica em `internal/ferramentas`.
- **SEG-05:** a saída de `gh auth status` (conta e escopos) nunca é impressa; só o resultado "tem ou não tem".
- **SEG-06:** o Reviewer continua somente leitura.
- **P-24 / `MaxInstructionBytes` = 1536:** as instruções raiz não crescem (ver 19a).
- **ARQ-01 e ARQ-02:** a regra fica em `internal/`, e `cmd/` é fino.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Worker que sai com a fila vazia | `cmd/forge-sdd/worker.go:168` | `forge worker --once` | Reusar: o agente roda `--once` em segundo plano |
| Detector de worker ativo | `internal/monitor` `ActiveWorkers` (usado em `doctor/fila.go:29` e `pipeline_goal.go:76`) | existe | Reusar no `dispatch` |
| Orquestração no chat | `toca-ai.md:12-13`, ADR-0015 | "sem workers: você orquestra" | Reusar o texto como modelo; a regra única vai para a rule |
| Tasks prontas para paralelizar | `queue.EligibleTasks`, `forge queue next --batch` (`cmd/forge-sdd/queue.go:94`) | DAG; dependência = `approved` | Reusar e compor |
| Dependência mesclada | `internal/pipeline/onda.go:46` `PodeComecar` (`ErrDependenteSemPredecessora`) | existe | Reusar para bloquear no handoff |
| Paralelismo e worktrees | `builder.max_parallel_tasks` (`internal/config/forge.go:114`), `pipeline worktree` | existe | Reusar como teto |
| `gh` presente e logado | `internal/ferramentas/oferecer.go:93` `Autenticado`, `Oferecer`, `RodarCalado` | só sim ou não | Estender na mesma casa com `ChecarGitHub` |
| Preflight do `forge up` | `internal/pipeline/preflight.go:62` `Preflight`, `Item`, `PreflightBlocked` | sem `gh` nem git | Estender com itens de GitHub injetáveis |
| Seção de ferramentas do doctor | `cmd/forge-sdd/ferramentas.go:57` `reportFerramentas` | `gh` e `tmux` | Trocar pelo resultado de `ChecarGitHub` |
| Regra "nunca mande a pessoa rodar algo" | `toca-ai.md:10` | só no `/toca-ai` | Generalizar na rule; o `toca-ai` passa a apontar para ela |
| Orçamento das instruções raiz | `internal/gate/gate.go:793`, `TestInstrucoesRaizComNomeDeProjetoLongoRespeitamOrcamento` | 1536; CLAUDE.md.tmpl tem 1450 bytes, 1528 com o nome longo | Respeitar: a 19a não aumenta bytes |

## Dependências novas

Nenhuma. Só a stdlib e os pacotes internos já usados (`internal/ferramentas`, `internal/monitor`, `internal/queue`, `internal/pipeline`). O `gh` e o `git` já são exigidos pela feat-97-08.

## Rules e IDs da Constituição Aplicáveis

- Rules: `.agents/rules/sdd-fluxo-e-portao.md` (casa da regra nova), `.agents/rules/sdd-reuso-e-duplicacao.md`, `.agents/rules/sdd-seguranca.md`, `.agents/rules/sdd-arquitetura.md`, `.agents/rules/sdd-codigo-e-testes.md`.
- IDs: `FLX-01`, `FLX-02`, `FLX-06`, `FLX-08`, `DUP-01`, `DUP-02`, `SEG-05`, `SEG-06`, `ARQ-01`, `ARQ-02`, `ARQ-05`, `ARQ-11`, `COD-03`, `TST-01`, `TST-03`, `GOV-01`.

## Desenho

### Regra única (casa: `.agents/rules/sdd-fluxo-e-portao.md`, no lugar de "Modo de trabalho")

Texto-alvo (o Builder pode ajustar a redação, mantendo os itens):

> **Quem executa:** o agente só devolve ao humano o que exige o humano: login interativo (`gh auth login`, `gh auth refresh -s workflow`), decisão de produto, Aprovação da spec, [Seguir], [Continuar], merge ou `gh pr ready`, e ação bloqueada por permissão. O resto ele executa, verifica e relata, por exemplo: `gh auth setup-git`, subir o worker (`forge worker --role builder --once` em segundo plano, ou subagentes no modo chat), `forge gate`, `gh pr create --draft`. Nunca mande abrir outro terminal nem rodar `forge up`. Com worker ativo, só acompanhe o job.

O texto de `toca-ai.md:10-13`, de `implementar.md`, de `split-features.md` e dos agentes em `.claude/agents/` passa a citar essa linha em vez de repetir a regra.

### Instruções raiz (CLAUDE.md, GEMINI.md, AGENTS.md, copilot-instructions e `system_instructions` do gemini e do openai)

- Passo 2 (91 bytes): `2. **PLAN:** só pergunte em produto, gate humano ou ação irreversível; execute o resto.`
- Para compensar, a linha `- Planejamento até 500 tokens; ...` vira `- Planejamento até 500 tokens.` O tamanho líquido não cresce em nenhum template.
- O repositório atualiza também os próprios `CLAUDE.md`, `GEMINI.md` e `.github/copilot-instructions.md`.

### Worker em segundo plano (modo pipeline)

- Depois do `forge dispatch`, sem worker ativo (`monitor.ActiveWorkers` = 0), o comando imprime `Próximo passo do agente: rode em segundo plano "forge worker --role builder --once"; ao chegar em review_pending, "forge worker --role reviewer --once".` Com worker ativo, imprime `Worker ativo: acompanhe o job <id>.` Nenhuma das duas mensagens fala em "outro terminal" ou `forge up`.
- `implementar.md` (modo pipeline) e `split-features.md` (passo 9) trocam o "pare" por: rodar o worker em segundo plano nesta sessão (ou subagentes no modo chat), acompanhar o job até `review_pending` e depois até o parecer, e relatar o PR em draft com Camada A e Camada B. Pendência do gate continua indo para a pessoa.
- `doctor/fila.go` e `pipeline_goal.go` passam a dizer "o agente roda `forge worker --role <papel> --once` em segundo plano ou orquestra subagentes".

### Handoff do `/implementar` por pergunta

- `forge queue handoff [--json]` (novo, em `cmd/`) chama `pipeline.OpcoesDeHandoff(q, estados)`, que devolve:
  - `features`: uma opção por feature ou fix com todas as suas tasks, executável se nenhuma task tem dependência externa não mesclada;
  - `tasks`: as tasks prontas, a partir de `EligibleTasks` filtrado por `PodeComecar`;
  - `bloqueadas`: as tasks e features com o motivo (`espera <id> mesclada`).
  A ordem segue a posição na fila (fix-104-17, quando mesclado).
- A skill troca o laço "para cada task" por uma AskUserQuestion multiSelect, ou o equivalente da CLI do agente. As opções são as features inteiras primeiro e depois as tasks soltas. O bloqueado não é opção, ou aparece como "(bloqueada: espera X)" sem poder ser marcado. Como o Claude limita a 4 opções por pergunta, a skill usa até 4 perguntas e pagina por feature.
- O que foi marcado roda em paralelo, em subagentes ou workers em segundo plano, até `builder.max_parallel_tasks`, um worktree por unidade, sem perguntar entre uma task e outra. Feature inteira vira uma branch e um PR em draft com todas as tasks dela. Cada PR passa por Camada A e Camada B. A confirmação de `implementar.md:12` sai, porque a seleção já é a confirmação.

### Preflight de `gh` e SSH (`forge up` e `forge doctor`)

- `ferramentas.ChecarGitHub(env)` devolve achados `{Nome, Nivel, Mensagem, Correcao, ExigeHumano}`. Tudo roda com `GIT_TERMINAL_PROMPT=0`, `GIT_SSH_COMMAND="ssh -o BatchMode=yes"` e sem TTY, que é como as janelas vão usar:
  1. `gh auth status` (via `Autenticado`). Sem login, gera bloqueio com `ExigeHumano` e a ação `gh auth login`, que o forge nunca roda.
  2. Escopo `workflow` (lido da saída descartada, nunca impressa). Faltando, é aviso se o projeto tem `.github/workflows/` e bloqueio se um job pendente do builder tem spec que cita `.github/workflows/`. A ação `gh auth refresh -s workflow` tem `ExigeHumano`.
  3. Helper de credencial (`git config --get-all credential.https://github.com.helper` contém `gh auth git-credential`), só com remoto HTTPS. Faltando, a correção `gh auth setup-git` é oferecida com confirmação (`Oferecer`) e só com terminal interativo.
  4. Acesso de push: `git ls-remote origin HEAD` não interativo (SSH ou HTTPS), mais `gh repo view --json viewerPermission` em `WRITE`, `MAINTAIN` ou `ADMIN`. Falha gera bloqueio com o motivo (chave SSH sem agente, `SSH_AUTH_SOCK` ausente no ambiente do tmux, sem permissão).
- `Preflight` inclui esses achados quando o VCS é `github`. `reportFerramentas` mostra os mesmos achados, para que o doctor e o `forge up` deem o mesmo resultado.

## Split proposto

| Feature | Tamanho | Depende de | Arquivos principais |
|---|---|---|---|
| `fix-104-19a` regra única e PLAN enxuto | P | nenhuma | rule e template, 6 templates de instrução raiz, CLAUDE/GEMINI/copilot do repo, `.claude/agents/*` e templates, `toca-ai.md` e template, golden |
| `fix-104-19b` worker em segundo plano | M | 19a mesclada | `cmd/forge-sdd/dispatch.go`, `internal/doctor/fila.go`, `cmd/forge-sdd/pipeline_goal.go`, `implementar.md` (modo pipeline), `split-features.md` (passo 9) e templates, golden |
| `fix-104-19c` handoff do `/implementar` | M | 19b mesclada (mesmo `implementar.md`) | `internal/pipeline/handoff.go` (novo), `cmd/forge-sdd/queue.go` (`queue handoff`), `implementar.md` (seções 1 e 3) e template, golden |
| `fix-104-19d` preflight de `gh` e SSH | M | nenhuma (paralela a 19a) | `internal/ferramentas/github.go` (novo), `internal/pipeline/preflight.go`, `cmd/forge-sdd/ferramentas.go` |

Colisão: a 19c e a fix-104-17 tocam `cmd/forge-sdd/queue.go`; quem mesclar depois rebaseia, por merge da main e sem force.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...

# --- 19a: regra única e PLAN ---
grep -F '**Quem executa:**' .agents/rules/sdd-fluxo-e-portao.md
grep -F '**Quem executa:**' internal/scaffold/templates/.agents/rules/sdd-fluxo-e-portao.md.tmpl
grep -F 'gh auth setup-git' .agents/rules/sdd-fluxo-e-portao.md
# negativo: a frase antiga que proibia oferecer workers sai
! grep -F 'Só ofereça workers se a pessoa pedir' .agents/rules/sdd-fluxo-e-portao.md internal/scaffold/templates/.agents/rules/sdd-fluxo-e-portao.md.tmpl
grep -F 'só pergunte em produto, gate humano ou ação irreversível' CLAUDE.md internal/scaffold/templates/agents/claude/CLAUDE.md.tmpl
! grep -F 'aguarde confirmação e pergunte se vai para um subagente' CLAUDE.md GEMINI.md .github/copilot-instructions.md
go test ./internal/scaffold -list 'TestInstrucoesRaizPlanPerguntaSoNoNecessario' | grep -F 'TestInstrucoesRaizPlanPerguntaSoNoNecessario'
go test ./internal/scaffold -run 'TestInstrucoesRaizPlanPerguntaSoNoNecessario' -count=1
# negativo: a regra única tem uma casa só (DUP-01); skills e agentes não a duplicam
go test ./internal/scaffold -list 'TestRegraQuemExecutaTemCasaUnica' | grep -F 'TestRegraQuemExecutaTemCasaUnica'
go test ./internal/scaffold -run 'TestRegraQuemExecutaTemCasaUnica' -count=1
# negativo: o gate humano continua exigido (Aprovação da spec, [Continuar], merge do dono)
go test ./internal/scaffold -list 'TestRegraQuemExecutaPreservaGatesHumanos' | grep -F 'TestRegraQuemExecutaPreservaGatesHumanos'
go test ./internal/scaffold -run 'TestRegraQuemExecutaPreservaGatesHumanos' -count=1
# negativo: o orçamento de 1536 bytes continua valendo, inclusive com nome longo
go test ./internal/scaffold -run 'TestInstrucoesRaiz' -count=1
for f in CLAUDE.md GEMINI.md .github/copilot-instructions.md; do test "$(wc -c < "$f")" -le 1536; done

# --- 19b: worker em segundo plano ---
! grep -F 'rodam nas outras sessões' .agents/skills/sdd-build/references/implementar.md .agents/skills/sdd-planejamento/references/split-features.md
! grep -F 'informe "entregue ao Builder" e **pare**' .agents/skills/sdd-planejamento/references/split-features.md internal/scaffold/templates/.agents/skills/sdd-planejamento/references/split-features.md.tmpl
grep -F 'forge worker --role builder --once' .agents/skills/sdd-build/references/implementar.md
go test ./cmd/forge-sdd -list 'TestDispatchSemWorkerOrientaAgenteARodarWorker' | grep -F 'TestDispatchSemWorkerOrientaAgenteARodarWorker'
go test ./cmd/forge-sdd -run 'TestDispatchSemWorkerOrientaAgenteARodarWorker' -count=1
# negativo: com worker ativo não sugere um segundo worker; nunca fala em outro terminal ou forge up
go test ./cmd/forge-sdd -list 'TestDispatchComWorkerAtivoNaoSugereSegundoWorker' | grep -F 'TestDispatchComWorkerAtivoNaoSugereSegundoWorker'
go test ./cmd/forge-sdd -run 'TestDispatchComWorkerAtivoNaoSugereSegundoWorker' -count=1
go test ./internal/doctor -list 'TestFilaSemWorkerOrientaWorkerEmSegundoPlano' | grep -F 'TestFilaSemWorkerOrientaWorkerEmSegundoPlano'
go test ./internal/doctor -run 'TestFilaSemWorkerOrientaWorkerEmSegundoPlano' -count=1

# --- 19c: handoff do /implementar ---
grep -F 'forge queue handoff' .agents/skills/sdd-build/references/implementar.md internal/scaffold/templates/.agents/skills/sdd-build/references/implementar.md.tmpl
grep -F 'feature inteira' .agents/skills/sdd-build/references/implementar.md internal/scaffold/templates/.agents/skills/sdd-build/references/implementar.md.tmpl
go test ./internal/pipeline -list 'TestOpcoesDeHandoffOfereceFeatureInteira' | grep -F 'TestOpcoesDeHandoffOfereceFeatureInteira'
go test ./internal/pipeline -run 'TestOpcoesDeHandoffOfereceFeatureInteira' -count=1
# negativo: task com dependência não mesclada não é oferecida como executável
go test ./internal/pipeline -list 'TestOpcoesDeHandoffNaoOfereceDependenciaNaoMesclada' | grep -F 'TestOpcoesDeHandoffNaoOfereceDependenciaNaoMesclada'
go test ./internal/pipeline -run 'TestOpcoesDeHandoffNaoOfereceDependenciaNaoMesclada' -count=1
go test ./cmd/forge-sdd -list 'TestQueueHandoffJSON' | grep -F 'TestQueueHandoffJSON'
go test ./cmd/forge-sdd -run 'TestQueueHandoffJSON' -count=1
# negativo: a skill não pede confirmação entre uma task e outra
go test ./internal/scaffold -list 'TestImplementarSemConfirmacaoEntreTasks' | grep -F 'TestImplementarSemConfirmacaoEntreTasks'
go test ./internal/scaffold -run 'TestImplementarSemConfirmacaoEntreTasks' -count=1

# --- 19d: preflight de gh e SSH ---
go test ./internal/ferramentas -list 'TestChecarGitHubSemHelperOfereceSetupGit' | grep -F 'TestChecarGitHubSemHelperOfereceSetupGit'
go test ./internal/ferramentas -run 'TestChecarGitHubSemHelperOfereceSetupGit' -count=1
go test ./internal/ferramentas -list 'TestChecarGitHubSemWorkflowComJobQueCitaWorkflowsBloqueia' | grep -F 'TestChecarGitHubSemWorkflowComJobQueCitaWorkflowsBloqueia'
go test ./internal/ferramentas -run 'TestChecarGitHubSemWorkflowComJobQueCitaWorkflowsBloqueia' -count=1
go test ./internal/ferramentas -list 'TestChecarGitHubPushNegadoBloqueia' | grep -F 'TestChecarGitHubPushNegadoBloqueia'
go test ./internal/ferramentas -run 'TestChecarGitHubPushNegadoBloqueia' -count=1
# negativo: o agente/forge não roda gh auth login nem gh auth refresh sozinho; só mostra a ação
go test ./internal/ferramentas -list 'TestChecarGitHubNuncaRodaLoginNemRefresh' | grep -F 'TestChecarGitHubNuncaRodaLoginNemRefresh'
go test ./internal/ferramentas -run 'TestChecarGitHubNuncaRodaLoginNemRefresh' -count=1
# negativo: sem TTY, com --yes ou --dry-run, o setup-git não roda (só avisa)
go test ./internal/ferramentas -list 'TestChecarGitHubSemTTYNaoCorrige' | grep -F 'TestChecarGitHubSemTTYNaoCorrige'
go test ./internal/ferramentas -run 'TestChecarGitHubSemTTYNaoCorrige' -count=1
# negativo: a saída do gh auth status (conta e escopos) nunca é impressa (SEG-05)
go test ./internal/ferramentas -list 'TestChecarGitHubNaoEcoaEscopos' | grep -F 'TestChecarGitHubNaoEcoaEscopos'
go test ./internal/ferramentas -run 'TestChecarGitHubNaoEcoaEscopos' -count=1
go test ./internal/pipeline -list 'TestPreflightIncluiGitHubComVCSGithub' | grep -F 'TestPreflightIncluiGitHubComVCSGithub'
go test ./internal/pipeline -run 'TestPreflightIncluiGitHubComVCSGithub' -count=1
go test ./cmd/forge-sdd -list 'TestDoctorEPreflightMostramMesmoGitHub' | grep -F 'TestDoctorEPreflightMostramMesmoGitHub'
go test ./cmd/forge-sdd -run 'TestDoctorEPreflightMostramMesmoGitHub' -count=1

# --- todas ---
go test ./internal/scaffold -run 'TestGoldenInit' -count=1
go vet ./... && go test ./...
```

- Cada linha `# negativo:` prova uma recusa; sem ela a feature não passa (`TST-03`).

## Fora de escopo

- Remover ou automatizar qualquer gate humano (Aprovação da spec, [Seguir], [Continuar], `gh pr ready`, merge).
- Rodar `gh auth login` ou `gh auth refresh` pelo agente ou pelo forge.
- Mudar o orquestrador e o condutor da 126 (ADR-0034). Quando a 126 entregar o condutor, o "subir o worker" da regra passa a ser "o condutor sobe", sem editar esta spec.
- Mudar a Constituição (P-24).
