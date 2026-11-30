# feat-97-06: sem tmux, as sessões abrem sem aviso

**Iniciativa:** 97-finalizar-implementacoes-pendentes
**Origem:** `fix-97-02` (`fixes/fix-97-02-up-repete-prompts-e-worktrees.md`), item 7 da Correção (causa-raiz 5, decisão D-c)
**Versão alvo:** 5.3.2
**Status:** ready
**Tamanho:** S
**Depende de:** nenhuma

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
| `sdd/spec/concepts.md` | `:29` | só se `InstallPlan` sair (ver abaixo) |

### Código sem uso depois da mudança (`COD-04`)

Hoje `InstallPlan` e `InstallCommandLine` só são chamados em `tmuxinstall.go:132-133` e `preflight.go:134-135`; os dois somem aqui, e o `doctor` não mostra dica de tmux. Pela spec ("Se ficar sem uso, sai"), o Builder:

1. Confirma com `grep -rn 'InstallPlan\|InstallCommandLine\|installEnvFrom\|DefaultInstallEnv' --include='*.go' cmd internal` que não há outro consumidor de produção.
2. Se não houver, remove `InstallPlan`, `InstallCommandLine`, `installEnvFrom`, `installTable`/`installer`, `InstallEnv`/`DefaultInstallEnv` e os testes deles; tira de `TerminalPrompt` os campos que ficarem sem uso (`Geteuid`, e `Out` se nada mais escrever) e ajusta `up.go:55`; atualiza a linha de `sdd/spec/concepts.md:29`.
3. Se houver consumidor, mantém e registra no PR quem usa.

## Decisões do projeto aplicadas

- ADR-0024: o tmux é opção; sem tmux, as janelas do sistema abrem sem aviso nem dica de instalação no fluxo de abertura nem na checagem do menu (D-c).
- `COD-04`: o aviso, o `LevelWarn` e os testes que os afirmam mudam na mesma entrega; código que ficar sem uso sai.
- `DUP-01`: a decisão de terminal continua só em `DecideTerminal`/`ResolveTerminal`.
- `COD-05`: o texto da flag fica em pt-BR, sem travessão longo.
- `TST-03`: caso negativo explícito (tmux escolhido e ausente não imprime nem avisa).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Decisão de terminal | `internal/pipeline/tmuxinstall.go:116` (`DecideTerminal`) | imprime "tmux não encontrado..." (`:131`) e a dica de instalação (`:132-134`) | estender | Reduzir para silencioso; a escolha native continua |
| Checagem antes de abrir | `internal/pipeline/preflight.go:130-143` | `LevelWarn` "tmux escolhido, mas ausente" | estender | Tirar o item; dispara a pergunta extra no menu (`cmd/forge-sdd/menu.go:431-439`) |
| Plano de instalação | `internal/pipeline/tmuxinstall.go:66` (`InstallPlan`) | só usado pelos dois avisos | reusar | Mantém se houver consumidor; senão sai (`COD-04`) |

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
! grep -n 'tmux não encontrado' internal/pipeline/tmuxinstall.go
! grep -n 'tmux escolhido, mas ausente' internal/pipeline/preflight.go
go vet ./...
go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestDecideTerminalSemTmuxSilencioso` com `--terminal tmux` (e com `cfg.Terminal=tmux`), `LookPath` sem tmux e `brew` presente: `Out` fica vazio, `Terminal=native`, `Auto=true`, sem erro.
