# feat-97-06: sem tmux, as sessões abrem sem aviso

**Iniciativa:** 97-finalizar-implementacoes-pendentes
**Origem:** `fix-97-02` (`fixes/fix-97-02-up-repete-prompts-e-worktrees.md`), item 7 da Correção (causa-raiz 5, decisão D-c); ajustada pela decisão D-d (adendo de 2026-11-30)
**Versão alvo:** 5.3.2
**Status:** ready
**Tamanho:** S
**Depende de:** nenhuma
**Bloqueia:** feat-97-08 (move o instalador para `internal/ferramentas` depois desta)

## Objetivo

Com o tmux escolhido e ausente, `DecideTerminal` abre em janelas do sistema sem escrever nada, e o `Preflight` não soma aviso (logo o menu não pergunta "Há avisos acima. Abrir mesmo assim?" por causa do tmux).

## Modelo do módulo

**Enxuto** (`ARQ-11`): reduz `internal/pipeline/tmuxinstall.go` e `preflight.go`; ajusta o texto de uma flag em `cmd/forge-sdd/up.go`. Nenhum pacote novo.

### Arquivos-alvo

| Arquivo | Linhas | Mudança |
|---|---|---|
| `internal/pipeline/tmuxinstall.go` | `:113-137` (`DecideTerminal`) | sem escrita em `Out` quando o tmux falta; devolve `Terminal=native`, `Auto=true` |
| `internal/pipeline/preflight.go` | `:130-143` | sai o `LevelWarn` do tmux (e o uso de `InstallPlan` em `:132-136`) |
| `internal/pipeline/tmuxinstall_test.go` | `:92` em diante (`TestTerminalDecisao`, trecho `:130-137`) | troca as afirmações "tmux não encontrado" e "brew install tmux" por saída vazia e `Auto=true`; novo `TestDecideTerminalSemTmuxSilencioso` |
| `internal/pipeline/preflight_test.go` | `:60-80` (`TestPreflight_TmuxEscolhidoEAusenteAvisa`) | substituído por `TestPreflightSemTmuxNaoAvisa` (sem item com "tmux" e `PreflightBlocked=false`) |
| `cmd/forge-sdd/up.go` | `:130` (texto da flag `--terminal`) | tirar "avisa e"; fica "sem tmux, usa janelas" |

### O instalador fica (decisão do dono D-d)

Hoje `InstallPlan` e `InstallCommandLine` só são chamados em `tmuxinstall.go:132-133` e `preflight.go:134-135`, e os dois usos somem aqui. **Mesmo assim, o instalador não sai:** o dono decidiu que o `init`, o `update` e o `doctor` passam a conferir o `gh` e oferecer a instalação reaproveitando essas funções (`DUP-01`). A `feat-97-08`, que depende desta, as move para `internal/ferramentas` e lhes dá os consumidores novos. O Builder:

1. **Mantém** `InstallEnv`, `DefaultInstallEnv`, `InstallPlan`, `InstallCommandLine`, `installer`/`installTable` e os testes deles, sem mudar assinatura (a 97-08 generaliza).
2. **Remove** só o que é exclusivo do fluxo de abertura e fica sem uso: `installEnvFrom` (amarrado a `LaunchEnv`), o campo `TerminalPrompt.Geteuid` e o `Out`, se nada mais escrever; ajusta `up.go:55` (`COD-04`).
3. Registra no PR: "instalador mantido sem consumidor de produção até a feat-97-08 (mesma versão 5.3.2), por decisão do dono".
4. Não mexe em `sdd/spec/concepts.md:29`; a 97-08 atualiza o dono do conceito.

## Decisões do projeto aplicadas

- ADR-0024: o tmux é opção; sem tmux, as janelas do sistema abrem sem aviso nem dica de instalação no fluxo de abertura nem na checagem do menu (D-c).
- `COD-04`: o aviso, o `LevelWarn` e os testes que os afirmam mudam na mesma entrega; `installEnvFrom` e os campos de `TerminalPrompt` sem uso saem. O instalador fica por decisão do dono (D-d), com consumidor declarado na `feat-97-08`.
- `DUP-01`: a decisão de terminal continua só em `DecideTerminal`/`ResolveTerminal`.
- `COD-05`: o texto da flag fica em pt-BR, sem travessão longo.
- `TST-03`: caso negativo explícito (tmux escolhido e ausente não imprime nem avisa).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Decisão de terminal | `internal/pipeline/tmuxinstall.go:116` (`DecideTerminal`) | imprime "tmux não encontrado..." (`:131`) e a dica de instalação (`:132-134`) | estender | Reduzir para silencioso; a escolha native continua |
| Checagem antes de abrir | `internal/pipeline/preflight.go:130-143` | `LevelWarn` "tmux escolhido, mas ausente" | estender | Tirar o item; dispara a pergunta extra no menu (`cmd/forge-sdd/menu.go:431-439`) |
| Plano de instalação | `internal/pipeline/tmuxinstall.go:66` (`InstallPlan`) | só usado pelos dois avisos | reusar | Fica: a `feat-97-08` o move para `internal/ferramentas` e o usa para o `gh` (decisão D-d) |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-11`, `COD-01`, `COD-04`, `COD-05`, `DUP-01`, `DUP-02`, `TST-01`, `TST-03`, `TST-04`, `TST-05`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/pipeline/... -count=1 -run 'TestTerminalDecisao|TestDecideTerminalSemTmuxSilencioso|TestPreflightSemTmuxNaoAvisa'
! grep -n 'tmux não encontrado' internal/pipeline/tmuxinstall.go || exit 1
! grep -n 'tmux escolhido, mas ausente' internal/pipeline/preflight.go || exit 1
# o instalador continua (consumido pela feat-97-08)
grep -q 'func InstallPlan' internal/pipeline/tmuxinstall.go
# negativo: tmux escolhido e ausente não imprime nem avisa
go test -list 'TestDecideTerminalSemTmuxSilencioso|TestPreflightSemTmuxNaoAvisa' ./internal/pipeline | grep -F 'TestDecideTerminalSemTmuxSilencioso' >/dev/null
go test -list 'TestDecideTerminalSemTmuxSilencioso|TestPreflightSemTmuxNaoAvisa' ./internal/pipeline | grep -F 'TestPreflightSemTmuxNaoAvisa' >/dev/null
go test ./internal/pipeline/... -count=1 -run 'TestDecideTerminalSemTmuxSilencioso|TestPreflightSemTmuxNaoAvisa'
go vet ./...
go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestDecideTerminalSemTmuxSilencioso` com `--terminal tmux` (e com `cfg.Terminal=tmux`), `LookPath` sem tmux e `brew` presente: `Out` fica vazio, `Terminal=native`, `Auto=true`, sem erro.
