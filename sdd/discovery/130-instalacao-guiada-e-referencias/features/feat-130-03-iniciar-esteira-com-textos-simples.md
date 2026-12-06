# feat-130-03: o "Iniciar esteira" com textos simples

**Iniciativa:** 130-instalacao-guiada-e-referencias
**Origem:** 130 jornada "Iniciar esteira", RN-1 (`plan.md`, onda 1)
**Status:** aprovada em 06/12/2026 (spec mesclada em 390ce24)
**Tamanho:** P
**Depende de:** feat-130-01
**Telas do protótipo:** Iniciar esteira (resumo do salvo, checagem, painéis e barra do tmux)

## Objetivo

O "Iniciar esteira" pergunta "Abrir com o salvo (…)?" com nomes internos, a checagem sai em lista técnica e a barra do tmux mistura idiomas. Esta feature troca só o texto exibido: resumo do salvo com "Abrir" e "Mudar algo"; checagem em frases ("O GitHub está conectado", "Falta o tmux: …"); títulos dos painéis Conversa, Construção e Revisão (inclusive os da janela de controle, hoje `forge-builder-ctl` e `forge-reviewer-ctl`); barra do tmux em pt-BR. Nomes de sessão do tmux (`forge-discovery` etc.) e a lógica não mudam.

## Modelo do módulo

**Enxuto** (`ARQ-11`): textos em `internal/pipeline` (títulos, barra, frases da checagem) e em `cmd/forge-sdd/menu.go` (pergunta do salvo); sem pacote novo.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/pipeline/tmux.go` | `titles`, títulos da janela de controle (`select-pane -T` e `printf '\033]0;…'`) e `statusRightHints` em pt-BR |
| `internal/pipeline/preflight.go` (`FormatPreflight`) | cada item vira uma frase; mesma lista de itens e mesmo bloqueio |
| `cmd/forge-sdd/menu.go` (`:434`, `startSessions`, `reconfigure`) | "Abrir" / "Mudar algo" com o resumo do salvo |
| testes de `pipeline` e `cmd/forge-sdd` | testes nomeados abaixo |

## Decisões do projeto aplicadas

- **ADR-0026:** tmux é opção; só os títulos exibidos mudam, os nomes de sessão seguem identificadores.
- **ADR-0005:** os papéis (Discovery, Builder, Reviewer) seguem os mesmos no código, no `forge.json` e nos comandos; só o rótulo exibido muda.
- **Colisão com a 131-03:** as duas mexem em `internal/pipeline/preflight.go` (aqui só `FormatPreflight`; lá um aviso novo e a dica do Node.js). Quem mesclar depois rebaseia e roda `go test ./internal/pipeline` inteiro.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Títulos e barra do tmux | `internal/pipeline/tmux.go:103-186` | `titles` e `statusRightHints` em mistura de idiomas | **estender** | só texto |
| Saída da checagem | `internal/pipeline/preflight.go:286` (`FormatPreflight`) | lista técnica | **estender** | frases, mesma lista |
| Pergunta do salvo | `cmd/forge-sdd/menu.go:434` | "Abrir com o salvo (…)?" | **estender** | textos simples, mesma lógica |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`COD-05`, `TST-03`, `TST-04`.

Rules: `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go test ./internal/pipeline -run '^(TestTitulosDosPaineisSimples|TestNomesDeSessaoNaoMudam|TestBarraDoTmuxEmPortugues)$' -count=1
# negativo: nomes de sessão do tmux continuam os mesmos
go test ./internal/pipeline -list '^TestNomesDeSessaoNaoMudam$' | grep -x TestNomesDeSessaoNaoMudam >/dev/null
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestNomesDeSessaoNaoMudam` falha se qualquer nome de sessão ou janela usado por `tmux attach`, `select-window` ou pelos workers mudar.

## Fica para depois

Menu principal por intenção (128-06, em backlog na 128).
