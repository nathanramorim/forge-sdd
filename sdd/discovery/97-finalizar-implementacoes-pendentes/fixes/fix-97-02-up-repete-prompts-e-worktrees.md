# fix-97-02: O "Iniciar esteira" repete perguntas, oferece worktrees falsos em toda janela e avisa do tmux ausente

**Branch:** `fix/97-02-up-repete-prompts` (só a spec; a correção vai em uma branch por feature do split)
**Origem:** Iniciativa 97, `feat-97-02` (`feat-96-01`, limpeza de worktrees, PR #103/#213) e o menu da iniciativa 71 (`71-menu-interativo-e-agente-por-sessao`, fluxo "Iniciar esteira")
**Versão alvo:** 5.3.2
**Tamanho:** `M` no total (três features `S`/`M`, ver Split)
**Status:** `spec`

## Descrição de negócio (release notes)

*   **Esteira abre em uma pergunta:** o "Iniciar esteira" pergunta primeiro "Abrir com o salvo?"; a escolha de CLI por sessão e de permissões só aparece em Reconfigurar (`fix-97-02`).
*   **Worktrees ociosos uma vez só:** a pergunta aparece no começo, antes de abrir; as janelas do Builder e do Reviewer não perguntam mais. A lista mostra só worktrees reais, e um worktree inteiro aparece como uma entrada (`fix-97-02`).
*   **Limpeza como comando próprio:** `forge pipeline worktree gc` na CLI e `/limpar-worktrees` no chat (`fix-97-02`).
*   **Sem tmux, sem aviso:** as sessões abrem direto em janelas do sistema (`fix-97-02`).

## Sintoma

Relato do dono (literal): "quando escolho a opção do forge up, ele vai toda esteira pra eu escolher qual CLI usar, depois chega no worktree e repete isso pra todas as janelas, ali deveria dar opção se quer abrir as sessões e quando não tem o tmux? já abre normal... aqui na principal perguntou do worktree e em todas as outras janelas perguntou do worktree, subir no 5.3.2".

1. O menu pergunta a CLI de cada sessão, as permissões, mostra a checagem, pede "Abrir agora?" e só então abre.
2. O multiselect "Worktrees ociosos / Selecione os worktrees seguros que deseja remover" aparece na janela principal **e de novo** em cada janela aberta.
3. A lista oferece `f50d-painel/.agents`, `f50d-painel/.claude`, `f50d-painel/.forge`, `f50d-painel/.gemini`, `f50d-painel/docs`, `f50d-painel/scripts` e `f50d-painel/sdd`, todos com "job não encontrado no barramento (orphan)". Nenhum deles é worktree: são as pastas de topo do worktree `f50d-painel`.
4. A remoção falha nas sete, no `up` **e de novo** em cada janela do worker.
5. Sem tmux, o fluxo imprime "tmux não encontrado..." e o comando de instalação.

## Evidência

Projeto do dono (`whatsapp-for-ia`, binário 5.3.1-beta). A mesma sequência sai no `up` e de novo em cada janela do worker:

```
erro ao limpar worktree: remover f50d-painel/.agents: job "f50d-painel" ou task ".agents" inválido para worktree
  (o mesmo para .claude, .forge e .gemini)
erro ao limpar worktree: remover f50d-painel/docs: remover worktree: layout: git worktree remove --force
  .forge/runtime/worktrees/f50d-painel/docs: exit status 128 (fatal: '...f50d-painel/docs' is not a working tree)
  (o mesmo para scripts e sdd)
```

Depois o `up` imprime os comandos `osascript` das três janelas (`forge-discovery: claude --agent lider`; `forge-builder` e `forge-reviewer`: `forge-sdd worker --role builder|reviewer --cli claude`), e a janela do builder mostra **de novo os mesmos 7 erros** antes de `[forge-builder] agente: claude · permissões: TOTAL`.

- Os nomes com ponto (`.agents`, `.claude`, `.forge`, `.gemini`) caem na validação `wtIDRe` (`^[a-z0-9]...`) de `WorktreePath` (`internal/pipeline/worktree.go:14` e `:19-24`).
- Os demais passam na validação e falham no `git worktree remove --force` (`worktree.go:68`), porque a pasta não é worktree.

## Feature Correlacionada

- **Arquivos de origem:** `internal/pipeline/worktree_gc.go` (`ListStaleWorktrees`, `SweepWorktrees`), `internal/pipeline/worktree.go` (`WorktreePath`, `RemoveWorktree`), `cmd/forge-sdd/up.go` (`checkStaleWorktrees`), introduzidos na `feat-97-02`; `cmd/forge-sdd/menu.go` (`startSessions`), da iniciativa 71; `internal/pipeline/tmuxinstall.go` (`DecideTerminal`) e `internal/pipeline/preflight.go`, da ADR-0024.
- **Causa-raiz 1, prompt repetido em toda janela:** `checkStaleWorktrees` (`cmd/forge-sdd/up.go:145`) é chamado em `forge up` (`up.go:42`), em `forge worker` (`cmd/forge-sdd/worker.go:38`) e em `forge inbox` (`cmd/forge-sdd/inbox.go:30-32`, pulado só com `--hook`). Cada janela que o `up` abre roda `forge worker`, e a janela é um TTY, então `isInteractive()` (`menu.go:51`) deixa passar. Resultado: o prompt e os erros se repetem em cada sessão. A `feat-97-02` pediu isso de propósito ("ao iniciar qualquer sessão": `feat-97-02...md`, Objetivo); o defeito é de desenho.
- **Causa-raiz 2, listagem errada:** `ListStaleWorktrees` (`worktree_gc.go:37-136`) assume `.forge/runtime/worktrees/<job>/<task>` e trata **toda** subpasta de segundo nível como task, sem conferir se ela é worktree. O `f50d-painel` é um worktree de um nível só (o repositório inteiro), provavelmente criado por um agente seguindo `worker-job.md` passo 2 (`.agents/skills/sdd-build/references/worker-job.md:6`), que diz só "um `git worktree` por tarefa em `.forge/runtime/worktrees/`", sem o subcaminho `<job>/<task>`. Daí as pastas de topo viram "tasks orphan". Como orphan vale `Safe=true` (`worktree_gc.go:77-80`), todas são oferecidas. A remoção usa `RemoveWorktree(dir, job, task)` (`worktree.go:51`), que só aceita o par validado e sempre passa `--force`.
- **Causa-raiz 3, erros poluem a abertura:** `checkStaleWorktrees` imprime uma linha por erro (`up.go:183-187`) antes de abrir, e o worker repete tudo.
- **Causa-raiz 4, fluxo do menu longo:** `startSessions` (`cmd/forge-sdd/menu.go:403-454`) sempre chama `chooseAgents` (`:414`), `choosePermissions` (`:419`), a checagem com confirmação de avisos (`:424-439`) e "Abrir agora?" (`:444`); só então chama `up` (`:453`), que pergunta os worktrees.
- **Causa-raiz 5, aviso do tmux ausente:** `DecideTerminal` (`internal/pipeline/tmuxinstall.go:116`) imprime "tmux não encontrado; abrindo em janelas do sistema." (`:130`) e "Para usar o tmux, instale: ..." (`:132-134`). O `Preflight` (`internal/pipeline/preflight.go:129-142`) soma um `LevelWarn` com o mesmo assunto, o que dispara mais uma pergunta no menu ("Há avisos acima. Abrir mesmo assim?", `menu.go:433`).
- **Achado extra (`ARQ-05`):** `up` chama `checkStaleWorktrees` (`up.go:42`) **antes** de ler `--dry-run` (`up.go:47`); um `forge up --dry-run` interativo pode remover worktrees.

## Relação com o fix-106-05

`sdd/discovery/106-pr-draft-revisao-e-ci/fixes/fix-106-05-limpeza-de-worktrees-em-qualquer-origem.md` está **só em spec** (mesclada na `main` pelo PR #221, commit `d334017`). Não há `ListarWorktreesGit` nem `gc --todos` no código. Os dois fixes mexem no mesmo dono (`worktree_gc.go`, `DUP-01`), mas com escopos diferentes:

- **Este fix:** corrige a classificação **dentro** de `.forge/runtime/worktrees` (só worktree real, um nível tratado como uma entrada), tira o prompt das janelas filhas, cria o comando de chat e o atalho do menu.
- **O 106-05:** amplia a fonte para todas as origens (`.claude/worktrees`, `/tmp`, pastas irmãs) com a regra dos três testes.
- **Ordem:** este fix vem primeiro e cria o leitor de `git worktree list --porcelain` restrito à raiz do pipeline. O 106-05 deve **estender** esse leitor (tirar o filtro de raiz), não criar outro. O Builder do 106-05 deve ler esta seção.
- O ponto de disparo no chat que o 106-05 propõe (fim de entrega e `doctor`) continua lá. Este fix entrega só o `/limpar-worktrees`, chamado pelo usuário.

Também há a iniciativa 122 (worktree efêmero por task, 6.0.0-beta, commit `8cff774`), que está **fora da `main`** (`origin/claude/project-thread-*`). Se ela entrar antes, o Builder confere se o layout `<job>/<task>` mudou.

## Modelo do módulo

**Enxuto** (`ARQ-11`): estende `internal/pipeline/worktree_gc.go`, `worktree.go`, `tmuxinstall.go` e `preflight.go`, e ajusta `cmd/forge-sdd` (`up`, `worker`, `inbox`, `menu`, `pipeline worktree gc`). Não cria pacote nem subcomando de topo. A regra (o que é worktree e o que é seguro) fica em `internal/pipeline`. O `cmd` só pergunta e chama (`ARQ-01`). A dependência aponta para dentro (`ARQ-02`).

## Decisões do projeto aplicadas

- `DUP-01`: um dono para "worktree ocioso", que é `worktree_gc.go`. O menu, o `up` e o `gc` chamam a mesma função. O leitor de `git worktree list --porcelain` nasce aqui e é o que o fix-106-05 estende.
- `COD-04`: as chamadas de `checkStaleWorktrees` em `worker.go:38` e `inbox.go:30-32` saem na mesma entrega. O aviso de tmux de `DecideTerminal` e o `LevelWarn` do `Preflight` saem, e os testes que os afirmam mudam junto.
- `ARQ-06`: a CLI dedicada **reaproveita** `forge pipeline worktree gc`, que já existe sob `pipeline`. Um topo novo (`forge worktree`/`forge worktrees`) exigiria emendar `ARQ-06` com `/constitution`. Por isso fica fora (ver "Decisões do dono", D-b).
- `ARQ-05`: `--dry-run` do `up` não pergunta nem remove nada.
- `SEG-01`: a saída do `git` e os nomes de pasta são dados externos. Remoção por caminho só se o caminho, resolvido, estiver dentro de `.forge/runtime/worktrees` **e** constar no `git worktree list --porcelain`. Qualquer falha de consulta vira "não oferecer".
- `COD-03`: os erros de remoção são enriquecidos e resumidos em uma linha no fluxo de abertura. O detalhe fica no `gc`.
- ADR-0024: o tmux é opção. Sem tmux, as janelas do sistema abrem sem aviso nem dica de instalação. A dica continua no `doctor`/configuração, se existir lá; não fica no fluxo de abertura.
- ADR-0005 e iniciativa 71: o menu continua sendo a porta de entrada. Muda só a ordem das perguntas.
- `COD-05`: textos de interface em pt-BR, sem travessão longo.
- Regra do dono (fix-106-07): toda decisão é componente de ask. No chat, a escolha dos worktrees usa AskUserQuestion.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Classificação por job | `internal/pipeline/worktree_gc.go:37` | `ListStaleWorktrees`, varre 2 níveis sem conferir worktree | **estender**: só worktree real; um nível vira uma entrada |
| Remoção | `internal/pipeline/worktree.go:51` (`RemoveWorktree`) e `worktree_gc.go:139` (`SweepWorktrees`) | por par job/task validado, sempre `--force` | **estender** com remoção por caminho conferido; entrada sem job remove **sem** `--force` |
| Lista real de worktrees | `git worktree list --porcelain` via `layout.Git` | não usado hoje | **criar** leitor único (`ListarWorktreesGit`), filtrado à raiz do pipeline; o 106-05 estende |
| Prompt de limpeza | `cmd/forge-sdd/up.go:145` (`checkStaleWorktrees`) | chamado em up, worker e inbox | **reusar** só no menu e no `up` direto; **remover** de worker e inbox |
| CLI dedicada | `cmd/forge-sdd/worker.go:240-292` (`forge pipeline worktree gc`) | lista, `--dry-run`, confirmação única | **estender** com `--remover <entrada>` (repetível, sem TTY) para o chat |
| Seleção múltipla | `internal/survey` (`RunMultiSelect`) | existe | **reusar** |
| Fluxo do menu | `cmd/forge-sdd/menu.go:403` (`startSessions`), `chooseAgents`, `choosePermissions`, `summary`, `terminalLabel` | sempre pergunta tudo | **estender** com "Abrir com o salvo / Reconfigurar" |
| Detecção de TTY | `menu.go:51` (`isInteractive`, injetável) | existe | **reusar**; sem TTY não pergunta |
| Decisão de terminal | `internal/pipeline/tmuxinstall.go:116` (`DecideTerminal`), `preflight.go:129` | avisa e sugere instalar | **reduzir**: silencioso |
| Slash command de operação | `.claude/commands/doctor.md.tmpl`, `.gemini/prompts/doctor.prompt.md.tmpl`, `.github/prompts/doctor.prompt.md.tmpl`, `sdd-operacao/references/doctor.md.tmpl`, tabela do `SKILL.md.tmpl` | padrão de comando que aponta para a referência | **copiar o padrão** para `/limpar-worktrees` |
| Lista de comandos | `CLAUDE.md.tmpl:19`, `GEMINI.md.tmpl`, `AGENTS.md.tmpl`, `copilot-instructions.md.tmpl`, `sdd/README.md.tmpl`, `sdd/HOWTO.md.tmpl` | lista fixa | **estender**, dentro de `maxInstructionBytes` (`internal/scaffold/budget_test.go:101`) |
| Conceitos e skills | `sdd/spec/concepts.md`, `.agents/skills/` | nenhuma skill de limpeza de worktrees | **criar** a referência na `sdd-operacao` |

## Dependências novas (`SEG-07`)

`Nenhuma`.

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-05`, `ARQ-06`, `ARQ-11`, `COD-01`, `COD-03`, `COD-04`, `COD-05`, `DUP-01`, `DUP-02`, `SEG-01`, `TST-01`, `TST-02`, `TST-03`, `TST-04`, `TST-05`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-fluxo-e-portao`.

## Decisões do dono (já tomadas)

- **D-a, fluxo do "Iniciar esteira":**
  1. Pergunta dos worktrees ociosos, **uma vez, no começo**, só se houver entrada segura.
  2. "Abrir com o salvo (discovery X · builder Y · reviewer Z · permissões P · terminal)?" com as opções [Abrir / Reconfigurar].
  3. Abrir pula `chooseAgents`, `choosePermissions` e o "Abrir agora?" final. A checagem roda e só aparece se houver bloqueio.
  4. Reconfigurar segue o fluxo atual.
  5. Sem sessões salvas (primeira vez), vai direto para Reconfigurar.
  6. As janelas filhas **nunca** perguntam.
  7. O `forge up` pela CLI pergunta uma vez; chamado pelo menu, recebe uma flag oculta (`--sem-limpeza`) para não repetir.
  8. Sem TTY ou com `--dry-run`, não pergunta.
- **D-b, limpeza como comando próprio:** na CLI, `forge pipeline worktree gc`, já coberto por `ARQ-06`, sem topo novo, com `--dry-run` para listar e `--remover <entrada>` para remover sem TTY. No chat, `/limpar-worktrees`. No menu, uma entrada "Limpar worktrees ociosos" em Diagnóstico, que chama o mesmo `gc`. Promover para `forge worktrees` fica para uma emenda de `ARQ-06`, se o dono quiser.
- **D-c, sem tmux:** abre direto em janelas do sistema, sem aviso e sem dica de instalação no fluxo, nem na checagem do menu.

## Correção

1. **Leitor único** `ListarWorktreesGit(dir)` (`internal/pipeline/worktree_gc.go`): lê `git worktree list --porcelain` e devolve caminho, branch e `locked`. Erro de `git` devolve erro, e quem chama não oferece nada.
2. **`ListStaleWorktrees` reescrita sobre o leitor:**
   - Considera só os worktrees cujo caminho resolvido esteja sob `layout.Worktrees(dir)`.
   - Caminho `<raiz>/<job>/<task>` mantém a regra por job de hoje.
   - Caminho `<raiz>/<nome>` (um nível) vira **uma** entrada (`JobID=nome`, `TaskID=""`, `Path`), classificada pelo barramento como hoje (orphan, seguro). A remoção dessa entrada é sem `--force`.
   - Pasta que não está no `git worktree list` **nunca** é listada.
   - `locked` nunca é seguro.
3. **Remoção por caminho** `RemoveWorktreePath(dir, path, force bool)` (`worktree.go`):
   - Confere que o caminho está dentro da raiz (mesma lógica de `RemoveWorktree`) e no leitor.
   - Roda `git worktree remove [--force] <path>`.
   - Apaga a branch `forge/<job>-<task>` só quando a entrada é de dois níveis.
   - `SweepWorktrees` usa a remoção por caminho. `RemoveWorktree` (do `pipeline worktree remove`) passa a delegar a ela.
4. **Resumo de erros:** `checkStaleWorktrees` devolve as falhas em vez de imprimir uma por linha. O fluxo de abertura imprime **uma** linha: "N worktree(s) não removido(s); detalhe em `forge pipeline worktree gc`".
5. **Prompt único:**
   - Remover a chamada de `worker.go:38` e de `inbox.go:30-32` (`COD-04`).
   - No `up`, mover a chamada para depois de ler `--dry-run` e pular com `--dry-run` ou `--sem-limpeza` (flag oculta).
   - O menu chama `checkStaleWorktrees` no início de `startSessions` e depois `up --dir <d> --sem-limpeza`.
6. **Atalho "Abrir com o salvo"** em `startSessions` (`menu.go:403`), como em D-a. O texto do resumo reusa `summary(cfg)` e `e.terminalLabel(cfg)`.
7. **Tmux silencioso:**
   - `DecideTerminal` deixa de escrever em `Out` quando o tmux falta e devolve `native` com `Auto=true`.
   - `Preflight` deixa de emitir o `LevelWarn` do tmux.
   - `InstallPlan` continua exportado (usado por quem mostra instalação fora do fluxo). Se ficar sem uso, sai (`COD-04`).
8. **`gc` dedicado:**
   - `forge pipeline worktree gc` usa a lista nova.
   - Ganha `--remover <entrada>` (repetível; entrada é `job/task` ou `nome`), que remove só as escolhidas sem pedir confirmação, para o chat.
   - Mensagens em pt-BR, uma linha por entrada.
9. **`/limpar-worktrees` no chat:**
   - Criar a referência `.agents/skills/sdd-operacao/references/limpar-worktrees.md.tmpl`. O fluxo dela: rodar `forge pipeline worktree gc --dry-run`, oferecer as entradas seguras em AskUserQuestion (multiSelect) e rodar `gc --remover ...` com as marcadas.
   - Criar os comandos `agents/claude/.claude/commands/limpar-worktrees.md.tmpl`, `agents/gemini/.gemini/prompts/limpar-worktrees.prompt.md.tmpl` e `.github/prompts/limpar-worktrees.prompt.md.tmpl`.
   - Acrescentar a linha na tabela do `sdd-operacao/SKILL.md.tmpl` e o comando nas listas (`CLAUDE.md.tmpl`, `GEMINI.md.tmpl`, `AGENTS.md.tmpl`, `copilot-instructions.md.tmpl`, `sdd/README.md.tmpl`, `sdd/HOWTO.md.tmpl`).
   - Espelhar no próprio repositório (`.claude/commands/`, `.agents/skills/sdd-operacao/`, `CLAUDE.md`) e atualizar os goldens de `internal/scaffold/testdata/golden` (`TST-02`).
10. **Prevenção na origem:** em `worker-job.md` (template e cópia), passo 2, trocar a frase por "um worktree por tarefa com `forge pipeline worktree add --id <job> --task <task>`", que cria `<job>/<task>`. Assim o agente não cria worktree de um nível à mão.

**Fora do escopo:** origens fora de `.forge/runtime/worktrees` (é o fix-106-05); apagar branch de worktree de um nível; remover worktree sujo (o `git` recusa sem `--force` e a entrada aparece no resumo); o texto dos comandos `osascript` que o `up` imprime.

## Split proposto

| Feature | Escopo (itens da Correção) | Tamanho | Depende de |
|---|---|---|---|
| `feat-97-04` Listagem real e `gc` dedicado | 1, 2, 3, 4 (parte de domínio), 8, 9, 10 | `M` | nenhuma |
| `feat-97-05` Prompt único e atalho do menu | 4 (linha única no fluxo), 5, 6, entrada "Limpar worktrees ociosos" no menu | `M` | `feat-97-04` (usa o retorno de falhas) |
| `feat-97-06` Tmux silencioso | 7 | `S` | nenhuma (paralela) |

Se a `feat-97-04` passar de `M` na estimativa do Builder, o item 9 (chat e goldens) vira uma feature `S` separada (`feat-97-07`), que depende da 97-04.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
# feat-97-04: só worktree real; um nível é uma entrada; pasta comum nunca é oferecida
go test ./internal/pipeline/... -count=1 -run 'TestListarWorktreesGitLePorcelain|TestListStaleWorktreesUmNivelEhUmaEntrada|TestListStaleWorktreesIgnoraPastaQueNaoEhWorktree|TestListStaleWorktreesTravadoNuncaSeguro'
# feat-97-04: o worktree de um nível sai por git worktree remove no caminho certo; pasta com ponto não gera erro de validação
go test ./internal/pipeline/... -count=1 -run 'TestSweepRemoveWorktreeUmNivelPeloCaminho|TestRemoveWorktreePathRecusaForaDaRaiz|TestSweepUmNivelSujoNaoRemoveSemForce'
# feat-97-04: gc dedicado na CLI e no chat
go test ./cmd/forge-sdd/... -count=1 -run 'TestWorktreeGcRemoverSemTTY|TestWorktreeGcListaUmNivelComoUmaEntrada'
go test ./internal/scaffold/... -count=1 -run 'TestScaffoldGeraLimparWorktrees|TestGoldenInit|TestAdaptadoresEInstrucoesRaizRespeitamOrcamento|TestAdaptadoresApontamParaArquivosQueExistem'
test -f .claude/commands/limpar-worktrees.md && test -f .agents/skills/sdd-operacao/references/limpar-worktrees.md
grep -q '/limpar-worktrees' CLAUDE.md internal/scaffold/templates/agents/claude/CLAUDE.md.tmpl
# feat-97-05: o worker e o inbox não perguntam; o up do menu não repete; dry-run não pergunta
go test ./cmd/forge-sdd/... -count=1 -run 'TestWorkerNaoPerguntaWorktrees|TestInboxNaoPerguntaWorktrees|TestUpSemLimpezaNaoPergunta|TestUpDryRunNaoPerguntaNemRemove'
! grep -n 'checkStaleWorktrees' cmd/forge-sdd/worker.go cmd/forge-sdd/inbox.go
# feat-97-05: "Abrir com o salvo" pula chooseAgents e choosePermissions; Reconfigurar pergunta; sem salvo vai para Reconfigurar
go test ./cmd/forge-sdd/... -count=1 -run 'TestMenuAbrirComSalvoPulaChooseAgents|TestMenuReconfigurarPerguntaAgentesEPermissoes|TestMenuSemSalvoVaiParaReconfigurar|TestMenuPerguntaWorktreesUmaVezAntesDeAbrir'
# feat-97-05: falhas de limpeza viram uma linha só
go test ./cmd/forge-sdd/... -count=1 -run 'TestCheckStaleWorktreesResumeFalhasEmUmaLinha'
# feat-97-06: sem tmux, nada é impresso e abre native; a checagem não avisa
go test ./internal/pipeline/... -count=1 -run 'TestTerminalDecisao|TestDecideTerminalSemTmuxSilencioso|TestPreflightSemTmuxNaoAvisa'
! grep -n 'tmux não encontrado' internal/pipeline/tmuxinstall.go
# todos
go vet ./... && go test ./... -count=1
```

- **Teste negativo obrigatório (`TST-03`):**
  - Num repositório de teste (`t.TempDir()`, `TST-04`) com `.forge/runtime/worktrees/f50d-painel` criado por `git worktree add` (com `.agents/`, `docs/` dentro) e uma pasta comum `.forge/runtime/worktrees/lixo/docs` (sem `.git`): a lista tem **exatamente uma** entrada (`f50d-painel`), e `lixo/docs` não aparece.
  - Depois do sweep, `f50d-painel` some do `git worktree list`, e a saída não contém "inválido para worktree" nem "is not a working tree".
  - O mesmo worktree com arquivo não rastreado **continua em disco**.
  - `TestWorkerNaoPerguntaWorktrees` usa um `isInteractive` falso que devolve `true` e um `RunMultiSelect` falso que falha o teste se for chamado.
- **Prova manual (dono, 5.3.2):** no `whatsapp-for-ia`, "Iniciar esteira" mostra no máximo uma pergunta de worktrees (com `f50d-painel` como uma entrada) e "Abrir com o salvo"; as janelas do Builder e do Reviewer abrem direto em `[forge-builder] agente: ...`, sem prompt nem erros; sem tmux, nenhuma linha sobre tmux.

## Riscos

- **R1, perda de trabalho no worktree de um nível:** ele não tem job e conta como orphan. Mitigação: remoção sem `--force` (o `git` recusa se houver alteração ou arquivo não rastreado) e confirmação no menu ou no AskUserQuestion.
- **R2, colisão com o fix-106-05:** ambos mexem em `worktree_gc.go`. Mitigação: o leitor nasce aqui e o 106-05 o estende (ver "Relação com o fix-106-05").
- **R3, orçamento das instruções:** acrescentar `/limpar-worktrees` em `CLAUDE.md` e afins pode passar de `maxInstructionBytes`. Mitigação: `TestAdaptadoresEInstrucoesRaizRespeitamOrcamento` no critério; se passar, encurtar a linha de comandos.
- **R4, iniciativa 122 fora da `main`:** se ela mudar o layout dos worktrees antes, o Builder ajusta o filtro de caminho.
