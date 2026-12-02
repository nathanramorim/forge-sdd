# feat-97-05: prompt de worktrees único e atalho "Abrir com o salvo" no menu

**Iniciativa:** 97-finalizar-implementacoes-pendentes
**Origem:** `fix-97-02` (`fixes/fix-97-02-up-repete-prompts-e-worktrees.md`), itens 4 (linha única no fluxo), 5 e 6 da Correção e a entrada "Limpar worktrees ociosos" do menu (D-a e D-b)
**Versão alvo:** 5.3.2
**Status:** ready
**Tamanho:** M
**Depende de:** feat-97-04

## Objetivo

O "Iniciar esteira" pergunta os worktrees ociosos uma vez, no começo, e depois "Abrir com o salvo?" [Abrir / Reconfigurar]. As janelas filhas (`forge worker`, `forge inbox`) nunca perguntam. O `forge up` pela CLI pergunta uma vez; chamado pelo menu, recebe `--sem-limpeza`. Sem TTY ou com `--dry-run`, não pergunta. As falhas de limpeza viram uma linha só. Depende da `feat-97-04` (`StaleWorktree.Entrada()`, erros enriquecidos e `gc` com a lista nova).

## Modelo do módulo

**Enxuto** (`ARQ-11`): só `cmd/forge-sdd` (`up`, `worker`, `inbox`, `menu`). A regra de "ocioso" continua em `internal/pipeline` (`feat-97-04`); o `cmd` só pergunta e chama (`ARQ-01`). Nenhum pacote novo.

### Arquivos-alvo

| Arquivo | Linhas | Mudança |
|---|---|---|
| `cmd/forge-sdd/up.go` | `:42` (chamada), `:47` (`dry-run`), `:124-133` (flags), `:143-188` (`checkStaleWorktrees`) | chamada movida para depois de `:47` e pulada com `--dry-run` ou `--sem-limpeza` (flag oculta, `MarkHidden`); `checkStaleWorktrees` devolve as falhas e imprime **uma** linha; rótulo por `w.Entrada()` sem travessão longo (`:165-166`); `survey.RunMultiSelect` (`:169`) passa por uma variável injetável (ex.: `staleMultiSelect`) |
| `cmd/forge-sdd/worker.go` | `:38` | remove a chamada (`COD-04`) |
| `cmd/forge-sdd/inbox.go` | `:30-32` | remove o bloco (`COD-04`); `hook` continua usado no resto do comando |
| `cmd/forge-sdd/menu.go` | `:401-454` (`startSessions`), `:256-290` (`diagMenu`) | worktrees no início; "Abrir com o salvo"; `up --sem-limpeza`; entrada "Limpar worktrees ociosos" |
| `cmd/forge-sdd/menu_test.go`, `menu_autonomy_test.go` | `menu_autonomy_test.go:38` (gatilho em "Abrir agora?"), `menu_test.go:139` | ajustar aos dois caminhos (Abrir e Reconfigurar) |
| `cmd/forge-sdd/*_test.go` | novos | testes abaixo |

### Fluxo do "Iniciar esteira" (`startSessions`, D-a)

1. `loadPipeline` e `applyAutonomyGesture` como hoje (`:404-413`).
2. `checkStaleWorktrees(e.dir, e.out)` **uma vez**; pergunta só se houver entrada segura.
3. Com sessões salvas: `Select("Abrir com o salvo (" + summary(cfg) + " · permissões " + cfg.Permissions + modo + " · " + e.terminalLabel(cfg) + ")?", [Abrir, Reconfigurar])`.
   - **Abrir:** pula `chooseAgents` (`:414`), `choosePermissions` (`:419`), a confirmação de avisos (`:431-439`) e "Abrir agora?" (`:444`). Roda `Preflight`; só imprime e para se `PreflightBlocked`.
   - **Reconfigurar:** o fluxo atual, sem mudança.
4. Sem sessões salvas (primeira vez): vai direto para Reconfigurar. "Salvo" = `len(cfg.Sessions) > 0` em `forge.json` (`internal/config/forge.go:138`); se o Builder achar um sinal melhor já existente, registra no PR.
5. `SaveForgeConfig` (persiste o gesto de autonomia) e `e.act("up", "--dir", e.dir, "--sem-limpeza")`.

### Diagnóstico (D-b)

Em `diagMenu` (`:258-265`), opção "Limpar worktrees ociosos" (valor `gc`) que chama `e.act("pipeline", "worktree", "gc", "--dir", e.dir)`, o mesmo `gc` da CLI.

### Resumo de falhas (item 4)

`checkStaleWorktrees` passa a devolver `[]error` (as falhas do `SweepWorktrees`) e, se houver alguma, imprime só: `N worktree(s) não removido(s); detalhe em forge pipeline worktree gc`. Nenhuma linha por erro no fluxo de abertura (`COD-03`: o detalhe fica no `gc`).

## Decisões do projeto aplicadas

- D-a (dono): pergunta de worktrees uma vez no começo; "Abrir com o salvo" com [Abrir / Reconfigurar]; janelas filhas nunca perguntam; `up` do menu com `--sem-limpeza`; sem TTY ou com `--dry-run`, não pergunta.
- ADR-0005 e iniciativa 71: o menu continua a porta de entrada; muda só a ordem das perguntas.
- `ARQ-05`: `forge up --dry-run` não pergunta nem remove (corrige o achado extra da spec: hoje a limpeza roda antes de ler `--dry-run`).
- `ARQ-01`: o `cmd` não decide o que é seguro; só usa `ListStaleWorktrees`, `SweepWorktrees` e `Entrada()`.
- `COD-04`: as chamadas em `worker.go:38` e `inbox.go:30-32` saem na mesma entrega.
- `COD-03`: erros resumidos em uma linha; o detalhe fica no `gc`.
- `COD-05`: textos em pt-BR, sem travessão longo.
- `DUP-01`: o menu e o `up` chamam a mesma `checkStaleWorktrees`; o Diagnóstico chama o mesmo `gc`.
- `TST-03`/`TST-04`: `isInteractive` e o multiselect falsos; nenhum teste abre janela.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Prompt de limpeza | `cmd/forge-sdd/up.go:145` (`checkStaleWorktrees`) | chamado em up (`:42`), worker (`worker.go:38`) e inbox (`inbox.go:31`) | estender | Fica só no menu e no `up` direto; devolve falhas |
| Fluxo do menu | `cmd/forge-sdd/menu.go:403` (`startSessions`), `chooseAgents` (`:324`), `choosePermissions` (`:361`), `summary` (`:373`), `terminalLabel` (`:527`) | sempre pergunta tudo | estender | Atalho "Abrir com o salvo" reusando `summary` e `terminalLabel` |
| Detecção de TTY | `cmd/forge-sdd/menu.go:51` (`isInteractive`, variável) | existe e é injetável | reusar | Sem TTY não pergunta; os testes trocam a variável |
| Seleção múltipla | `internal/survey` (`RunMultiSelect`) | chamada direta em `up.go:169` | reusar | Atrás de uma variável para o teste falhar se for chamada |
| Menu de diagnóstico | `cmd/forge-sdd/menu.go:256` (`diagMenu`) | Doctor, Gate, ps, pipeline, recover | estender | Nova entrada que chama o `gc` |
| Entrada e erros de worktree | `internal/pipeline/worktree_gc.go` (`feat-97-04`) | `Entrada()` e erros com a entrada | reusar | Rótulo e resumo sem lógica nova no `cmd` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-05`, `ARQ-11`, `COD-01`, `COD-03`, `COD-04`, `COD-05`, `DUP-01`, `DUP-02`, `SEG-01`, `TST-01`, `TST-03`, `TST-04`, `TST-05`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
# o worker e o inbox não perguntam; o up do menu não repete; dry-run não pergunta
go test ./cmd/forge-sdd/... -count=1 -run 'TestWorkerNaoPerguntaWorktrees|TestInboxNaoPerguntaWorktrees|TestUpSemLimpezaNaoPergunta|TestUpDryRunNaoPerguntaNemRemove'
! grep -n 'checkStaleWorktrees' cmd/forge-sdd/worker.go cmd/forge-sdd/inbox.go
# "Abrir com o salvo" pula chooseAgents e choosePermissions; Reconfigurar pergunta; sem salvo vai para Reconfigurar
go test ./cmd/forge-sdd/... -count=1 -run 'TestMenuAbrirComSalvoPulaChooseAgents|TestMenuReconfigurarPerguntaAgentesEPermissoes|TestMenuSemSalvoVaiParaReconfigurar|TestMenuPerguntaWorktreesUmaVezAntesDeAbrir'
# falhas de limpeza viram uma linha só
go test ./cmd/forge-sdd/... -count=1 -run 'TestCheckStaleWorktreesResumeFalhasEmUmaLinha'
go vet ./...
go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestWorkerNaoPerguntaWorktrees` (e o do inbox) usa `isInteractive` falso que devolve `true` e um multiselect falso que chama `t.Fatal` se for chamado, com um worktree seguro presente. `TestUpDryRunNaoPerguntaNemRemove` confere que o worktree continua no `git worktree list`. `TestMenuPerguntaWorktreesUmaVezAntesDeAbrir` confere que o multiselect é chamado uma vez e que o `act` do `up` recebe `--sem-limpeza`.

**Prova manual (dono, 5.3.2):** no `whatsapp-for-ia`, "Iniciar esteira" mostra no máximo uma pergunta de worktrees (com `f50d-painel` como uma entrada) e "Abrir com o salvo"; as janelas do Builder e do Reviewer abrem direto em `[forge-builder] agente: ...`, sem prompt nem erros.
