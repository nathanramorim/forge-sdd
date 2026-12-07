# feat-130-09: menu principal em linguagem simples, com "Mais opções" e "Configurar"

**Iniciativa:** 130-instalacao-guiada-e-referencias
**Origem:** decisão do dono em 07/12/2026 (toda a UX do CLI do protótipo antes de seguir); onda 4 do `plan.md`; assume a parte de rótulos e agrupamento da 128-06 (D-2 da 130-08)
**Status:** aprovada pelo dono em 07/12/2026 (vale com o merge do PR #435); falta a Conferência 1
**Tamanho:** M
**Depende de:** feat-130-08
**Telas do protótipo:** menu principal (canvas https://claude.ai/artifact/9dEQh3SWiaV2F4fhmRj6ig)

## Objetivo

Rodando `forge` num projeto recém-instalado, o menu mostra 10 itens técnicos e em mistura de idiomas ("Iniciar esteira (up)", "Painel vivo da esteira (status --live)", "Diagnóstico de saúde e regras (Doctor & Gate)", "Configurações (agentes, terminal, modo ao vivo/headless)", "Settings (chaves ativado/desativado)"…). Esta feature troca o menu principal por poucos itens em linguagem simples, cada um com descrição curta, desenhados com o `Escolha` da 130-08 (cartão, marcador, `recomendado` no próximo passo, rodapé e teclas em pt-BR):

| Item (rótulo) | Descrição curta | Ação (valor de hoje) |
|---|---|---|
| Instalar o forge neste projeto *(só sem instalação; recomendado)* | Prepara a pasta para a esteira. | `valInstall` |
| Alinhar o projeto *(só em rascunho; recomendado)* | Peça ao seu assistente: /constitution. | `constitution` |
| Iniciar esteira *(recomendado quando instalado e alinhado)* | Abre Conversa, Construção e Revisão. | `valUp` |
| Ver como está | Iniciativas, tarefas e o que está andando. | `valStatus` |
| Tarefas e avisos | O que espera por você. | `valQueue` |
| Configurar | Assistentes, permissões e onde abrir. | `valConfig` (une Configurações e Settings) |
| Mais opções | Painel ao vivo, diagnóstico e ajuda. | submenu novo |
| Sair | | `valExit` |

"Mais opções" (submenu, Esc volta): "Painel ao vivo" (`valLive`), "Diagnóstico" (`valDiag`, mesmo submenu de hoje com rótulos simples), "Ajuda e comandos" (`valHelp`). "Configurar" junta o submenu de Configurações e as chaves do antigo Settings (gerenciador de projeto, modelo e esforço por parte, demais chaves), com rótulos sem "pipeline", "headless", "worktree", "live" ou inglês. O item "Settings" some.

Preservado: os **valores** de cada ação e os subcomandos que elas chamam (`TestMenu_AcoesChamamOsMesmosSubcomandos`), o gesto ← → do menu principal (ADR-0013, D2 da 128), `forge` sem TTY imprimindo a ajuda sem perguntar, e todos os comandos e flags do cobra (scripts e CI não mudam).

## Modelo do módulo

**Enxuto** (`ARQ-11`): rótulos, descrições e agrupamento em `cmd/forge-sdd/menu.go` (adaptador, `ARQ-01`); desenho pelo `survey.Escolha` (130-08). Sem pacote novo; o `survey.Navegador` em dados da 128-05 segue na 128.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `cmd/forge-sdd/menu.go` (`runMenu`, `diagMenu`, `configMenu`, `settingsMenu`) | itens novos com `Descricao`/`Recomendado`; submenu `maisOpcoes`; `settingsMenu` vira seção de `configMenu`; rótulos sem termo técnico |
| `cmd/forge-sdd/menu_test.go`, `menu_e2e_test.go`, `menu_autonomy_test.go` | rótulos novos; valores e subcomandos iguais |
| `cmd/forge-sdd/testdata/menu-*.golden` (novo) | goldens do menu em 100 colunas, sem cor e com cor |

## Decisões do projeto aplicadas

- **ADR-0005:** papéis e comandos não mudam; só o rótulo exibido (usa `pipeline.RotuloDoPapel`).
- **ADR-0013 / 128 D2:** gesto ← → do menu principal fica, com a mesma confirmação.
- **130-08:** desenho, teclas e rodapé vêm do `survey`; nada de estilo em `cmd/`.
- **128-06 (backlog):** esta feature assume os rótulos, a junção Configurar/Settings e o agrupamento; ficam na 128 o navegador em dados (128-05), o "próximo passo pelo estado" completo e a pausa de uma tecla.

### Decisões do dono (07/12/2026)

- **D-5 (o que fica à vista e o que vai para "Mais opções"): aprovada pelo dono em 07/12/2026.** **Decidido:** à vista só o que a pessoa leiga usa no dia: Iniciar esteira, Ver como está, Tarefas e avisos, Configurar, Mais opções e Sair (mais Instalar/Alinhar quando for o caso); em "Mais opções": Painel ao vivo, Diagnóstico e Ajuda. Alternativa: Painel ao vivo à vista e "Tarefas e avisos" dentro de "Ver como está".
- **D-6 (cabeçalho): aprovada pelo dono em 07/12/2026.** **Decidido:** "forge · <projeto>" na primeira linha e, abaixo em cinza, o estado em palavras ("pronto para começar", "falta alinhar o projeto", "não instalado") e a branch; some o "(rascunho · branch: …)" técnico.
- **D-7 (chaves do Settings dentro de Configurar): aprovada pelo dono em 07/12/2026.** **Decidido:** uma seção "Avançado" no fim de Configurar com as chaves, cada uma com descrição curta; "Usa gerenciador de projeto" fica lá com padrão "não" (ver 130-10).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Menu principal | `cmd/forge-sdd/menu.go:156` (`runMenu`) | 10 itens técnicos | **estender** | mesmos valores, rótulos novos e submenu |
| Configurações e Settings | `menu.go:541` (`configMenu`), `:729` (`settingsMenu`) | dois submenus para o mesmo assunto | **estender** | viram "Configurar" (`DUP-01`) |
| Diagnóstico | `menu.go:270` (`diagMenu`) | submenu com Doctor/Gate/ps | **reusar** | vai para "Mais opções", rótulos simples |
| Rótulo dos papéis | `internal/pipeline/tmux.go:68` (`RotuloDoPapel`, 130-03) | Conversa/Construção/Revisão | **reusar** | sem nome interno na tela |
| Seletor com descrição | `internal/survey` (`Escolha`, 130-08) | cartão, marcador, etiqueta | **reusar** | sem estilo em `cmd/` |
| Testes do menu por valor | `cmd/forge-sdd/menu_test.go:225` (`TestMenu_AcoesChamamOsMesmosSubcomandos`) | trava ação → subcomando | **reusar** | prova que nada que scripts usam mudou |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `DUP-01`, `COD-04`, `COD-05`, `TST-02`, `TST-03`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
# menu simples: poucos itens, descrição em cada um, sem "Settings" nem inglês nem termo técnico
go test ./cmd/forge-sdd -run '^(TestMenuPrincipalItensSimples|TestMenuPrincipalCadaItemTemDescricao|TestMenuSemSettingsNemIngles|TestMenuRecomendadoPeloEstado|TestMaisOpcoesTemPainelDiagnosticoAjuda|TestConfigurarJuntaAsChaves)$' -count=1
# preservado: ações chamam os mesmos subcomandos, gesto ← → e sem TTY
go test ./cmd/forge-sdd -run '^(TestMenu_AcoesChamamOsMesmosSubcomandos|TestMenu_AcaoEMesmoResultadoDoSubcomando|TestRoot_SemTerminalImprimeAjudaSemPerguntar)$' -count=1
go test ./cmd/forge-sdd -run '^(TestMenu_UpGesto_DireitaLiga|TestMenu_UpGesto_EsquerdaDesliga|TestMenu_Autonomy_SemConfirmacaoNaoGrava)$' -count=1
# goldens do menu em 100 colunas
go test ./cmd/forge-sdd -run '^(TestGoldenMenuPrincipalSemCor|TestGoldenMenuPrincipalComCor)$' -count=1
# negativo: nenhum rótulo do menu e dos submenus contém Settings, pipeline, headless, worktree, live, up, Doctor, Gate (palavra inteira, sem diferenciar maiúsculas)
go test ./cmd/forge-sdd -list '^TestMenuSemSettingsNemIngles$' | grep -x TestMenuSemSettingsNemIngles >/dev/null
# negativo: comandos e flags do cobra iguais aos da principal
go test ./cmd/forge-sdd -list '^TestComandosEFlagsNaoMudam$' | grep -x TestComandosEFlagsNaoMudam >/dev/null
go test ./cmd/forge-sdd -run '^TestComandosEFlagsNaoMudam$' -count=1
go vet ./... && go test ./... -count=1
```

**Testes negativos obrigatórios (`TST-03`):** `TestMenuSemSettingsNemIngles` falha se qualquer rótulo ou descrição do menu principal, de "Mais opções" ou de "Configurar" tiver as palavras proibidas; `TestComandosEFlagsNaoMudam` compara a árvore de comandos e flags do cobra com um golden e falha em qualquer diferença.

**Prova no sandbox (RN-9):** `scripts/forge-dev.sh`; `scripts/sandbox-instalacao.sh um-projeto`; `forge-dev init . --yes` e `forge-dev` dentro do tmux; capturar (`tmux capture-pane -p` e `-p -e`) o menu principal, "Mais opções" e "Configurar" em `$TMPDIR/forge-sandbox/capturas/130-09-<tela>.txt`, também com `NO_COLOR=1`; as capturas vão no corpo do PR.

## Fica para depois

Navegador em dados, próximo passo completo pelo estado e pausa de uma tecla (128-05, 128-06); esteira e painéis (130-10).
