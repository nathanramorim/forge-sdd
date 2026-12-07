# feat-130-10: primeira vez do "Iniciar esteira" em 3 passos, checagem e painéis que dizem o que esperam

**Iniciativa:** 130-instalacao-guiada-e-referencias
**Origem:** decisão do dono em 07/12/2026 (toda a UX do CLI do protótipo antes de seguir); onda 4 do `plan.md`; completa a 130-03, que só tratou o resumo do salvo, a checagem e a barra
**Status:** aprovada pelo dono em 07/12/2026 (vale com o merge do PR #435); falta a Conferência 1
**Tamanho:** M
**Depende de:** feat-130-08
**Telas do protótipo:** Iniciar esteira (primeira vez e "Mudar algo": passos 1 a 3, checagem, "Abrir agora"), painéis Conversa/Construção/Revisão e barra do tmux (canvas https://claude.ai/artifact/9dEQh3SWiaV2F4fhmRj6ig)

## Objetivo

Num projeto recém-instalado, "Iniciar esteira" pergunta "O pipeline ainda não está ativo neste projeto. Ativar agora (cria .forge/config/forge.json)?", depois "Usa gerenciador de projeto (ClickUp, Jira, Azure DevOps…)?", imprime "criado .forge/config/forge.json…" e um bloco técnico de "Próximos passos" (`forge up --discovery claude --builder codex…`, `/implementar`, `forge inbox`) e só então pergunta "Agente da sessão forge-discovery (conversa e decide)" para cada papel. Os painéis do tmux abrem sem dizer o que esperam da pessoa e a barra é verde. Esta feature, com os componentes da 130-08:

1. **Ativação silenciosa:** na primeira vez pelo menu, `forge.json` e `notifications.json` são criados com os padrões (`config.DefaultForgeConfig()`, `PMMCP.RequireExistingCard = false`), sem pergunta e sem o bloco de "Próximos passos". A pergunta do gerenciador de projeto sai da primeira vez e fica em Configurar (130-09), padrão "não".
2. **3 passos** (primeira vez e "Mudar algo"), cada um com `survey.Progresso(n, 3)`, opção recomendada já marcada e descrição curta:
   - **Passo 1 de 3 — "Qual assistente faz cada parte?"** Ajuda: "A esteira tem 3 partes: Conversa (entende o pedido), Construção (escreve o código) e Revisão (confere antes de ir para você)." Opções: "Claude em tudo" *(recomendado)* — "O mesmo assistente faz as três partes."; "Escolher um por parte" — "Ex.: Claude escreve o código e Gemini revisa." (abre uma escolha por parte, rotulada por `RotuloDoPapel`, com "(não encontrado neste computador)" quando a CLI não está no PATH).
   - **Passo 2 de 3 — "A IA pode agir sozinha?"** Ajuda: "Você pode mudar isso depois em Configurar." Opções: "Pedir minha confirmação" *(recomendado)* — "A IA pergunta antes de rodar comandos ou mudar arquivos." (`PermissionProject`); "Liberado" — "A IA trabalha sozinha. Use só em ambiente isolado." (`PermissionFull`). Com o modo avançado ligado, o passo 2 não aparece (regra de hoje).
   - **Passo 3 de 3 — "Onde abrir as sessões?"** Opções: "Numa janela só, dividida em 3 (tmux)" *(recomendado)* — "Tudo no mesmo terminal. Fica aberto mesmo se você fechar a janela." (`TerminalTmux`); "Em 3 janelas separadas" — "Uma janela do sistema para cada parte." (`TerminalAuto`). Sem tmux, a primeira opção mostra "(precisa instalar o tmux)" e a recomendada passa a ser a segunda; no Windows, só a segunda (regra de hoje de `chooseTerminal`).
3. **"Checando antes de abrir"** com `survey.LinhaChecagem` sobre os mesmos itens de `pipeline.Preflight` e as frases de `FormatPreflight` (130-03): ✓ verde, ! amarelo, ✗ bloqueia como hoje; depois a caixa do resumo (`survey.CaixaResumo`: Conversa, Construção, Revisão, Permissões, Onde abrir) e o rodapé "← Voltar · Mudar algo · **Abrir agora**".
4. **Painéis:** cada painel mostra, ao abrir, o que espera da pessoa. Conversa: "Olá! O que você quer construir? Digite /discovery e descreva a ideia em poucas linhas."; Construção: "Esperando uma tarefa aprovada. Quando a Conversa terminar a spec e você aprovar, eu começo aqui."; Revisão: "Esperando código para revisar. Cada entrega passa por mim antes de chegar para você aprovar." Vale para os dois modos de sessão e para as duas formas de abrir: no tmux e em "Em 3 janelas separadas" (cada janela do sistema mostra a frase do seu papel antes do worker ou da CLI).
5. **Barra do tmux:** fundo no acento e texto escuro, tokens de `internal/paleta` (130-08, D-12: `#bd93f9` com texto `#14111f`), explicando Ctrl+B em português: "Ctrl+B e setas: trocar de painel · Ctrl+B z: ampliar · Ctrl+B d: sair sem fechar · Ctrl+B q: tarefas". Reaproveita as dicas da 130-03 (`statusRightHints`), que ganham o "sair sem fechar".

Não muda: `forge up` e as flags dele (`--discovery`, `--builder`, `--reviewer`, `--sem-limpeza`, `--reiniciar`…), `forge pipeline init` no terminal (mesma pergunta do gerenciador quando interativo e mesma saída, inclusive "Próximos passos"; scripts e CI), nomes de sessão e janela do tmux (`TestNomesDeSessaoNaoMudam`), o caminho "Abrir" com o salvo da 130-03 e o `forge.json` gerado com os padrões (mesmo conteúdo de hoje).

## Modelo do módulo

**Enxuto** (`ARQ-11`): fluxo em `cmd/forge-sdd/menu.go` (adaptador, `ARQ-01`); a ativação vira uma função única usada pelo `forge pipeline init` e pelo menu, com opção de não perguntar e não imprimir (`DUP-01`); textos dos painéis e barra em `internal/pipeline/tmux.go`; desenho pelo `survey` (130-08).

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `cmd/forge-sdd/pipeline.go` (`runPipelineInit`) | extrai `ativarPipeline(dir, opcoes)` (perguntar card, imprimir próximos passos); o comando chama com as opções de hoje |
| `cmd/forge-sdd/menu.go` (`loadPipeline`, `reconfigure`, `chooseAgents`, `choosePermissions`, `chooseTerminal`, `reportBlocked`) | ativação silenciosa; 3 passos com progresso; checagem, resumo e "Abrir agora" |
| `internal/pipeline/launcher.go` (`SessionsFor`, `build`, :176-182) | a linha de cada janela do sistema imprime `MensagemDoPainel(papel)` antes do comando (Unix com `printf`, Windows com `echo`), mesma frase do tmux |
| `internal/pipeline/tmux.go` | `MensagemDoPainel(papel)`; impressa no painel antes da CLI (modo ao vivo) e do worker (modo headless); `status-style`/`status-left` com a paleta; dica "Ctrl+B d: sair sem fechar" |
| `internal/pipeline/preflight.go` | sem mudança de lógica; `FormatPreflight` expõe as frases por item para o `survey.LinhaChecagem` |
| testes de `cmd/forge-sdd` e `internal/pipeline`; goldens em `cmd/forge-sdd/testdata/esteira-*.golden` | testes nomeados abaixo |

## Decisões do projeto aplicadas

- **ADR-0005:** papéis, `forge.json` e comandos iguais; só o rótulo exibido muda.
- **ADR-0013:** "Liberado" é `PermissionFull` com o mesmo aviso; o modo avançado e a confirmação de ambiente isolado não mudam.
- **ADR-0026:** tmux é opção; nomes de sessão seguem identificadores.
- **130-03:** reusa `RotuloDoPapel`, `TituloDoPainel`, `FormatPreflight` e o resumo do salvo.

### Decisões do dono (07/12/2026)

- **D-8 (gerenciador de projeto na primeira vez): aprovada pelo dono em 07/12/2026.** **Decidido:** sai da primeira vez pelo menu (padrão "não", mesmo `forge.json` de hoje sem terminal) e fica em Configurar; `forge pipeline init` direto no terminal continua perguntando, para não mudar o que quem já usa conhece.
- **D-9 (onde aparece o texto do painel): aprovada pelo dono em 07/12/2026.** No modo ao vivo a CLI do assistente ocupa o painel e pode limpar a tela. **Decidido:** imprimir a frase antes de abrir a CLI e repeti-la, curta, na borda do painel ("Conversa · digite /discovery", "Construção · esperando tarefa", "Revisão · esperando código"); nunca injetar texto no assistente.
- **D-10 (tmux e modo de sessão): aprovada pelo dono em 07/12/2026.** O protótipo mostra a Conversa já com o assistente aberto. **Decidido:** o passo 3 segue a regra de hoje de `chooseTerminal` (tmux mantém o modo salvo; janelas separadas desligam o modo ao vivo) e o modo ao vivo continua em Configurar; sem pergunta a mais.
- **D-11 ("Mudar algo" com escolha por parte já salva): aprovada pelo dono em 07/12/2026.** **Decidido:** se o salvo tem assistentes diferentes, o passo 1 abre com "Escolher um por parte" marcado e cada parte com o salvo.

- **D-13 (colisão com a 132-05): aprovada pelo dono em 07/12/2026.** A 130-10 entra antes da 132-05. Quando a 132-05 chegar, ela adapta este fluxo: as mensagens dos 3 painéis passam a valer também para o `--todas`, e o passo 3 "Onde abrir as sessões?" ganha a opção do orquestrador. Esta feature não antecipa nada da 132; a nota correspondente entra na 132 quando ela for dividida em features.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Ativação pelo menu | `cmd/forge-sdd/menu.go:310` (`loadPipeline`) | pergunta e roda `pipeline init` | **estender** | silenciosa, mesma função de gravação |
| Gravação do `forge.json` | `cmd/forge-sdd/pipeline.go:44` (`runPipelineInit`) | `DefaultForgeConfig`, `askCard`, "Próximos passos" | **estender** | `ativarPipeline` com opções; o comando segue igual (`DUP-01`) |
| Agentes, permissões e onde abrir | `menu.go:341` (`chooseAgents`), `:378` (`choosePermissions`), `:609` (`chooseTerminal`) | três perguntas técnicas, uma por papel | **estender** | viram os passos 1, 2 e 3 |
| Checagem em frases | `internal/pipeline/preflight.go:309` (`FormatPreflight`, 130-03) | frases por item | **reusar** | desenho com `LinhaChecagem` |
| Janelas separadas | `internal/pipeline/launcher.go:176-182` (`SessionsFor`, `build`) | título e comando por janela, sem mensagem | **estender** | mesma frase do painel do tmux |
| Rótulos e títulos | `internal/pipeline/tmux.go:68` (`RotuloDoPapel`), `:77` (`TituloDoPainel`) | Conversa/Construção/Revisão | **reusar** | sem nome interno |
| Barra do tmux | `internal/pipeline/tmux.go:142` (`statusRightHints`), `:185` (`status-left` verde `colour48`) | dicas em pt-BR, cor verde | **estender** | tokens da paleta (D-12 da 130-08) e "sair sem fechar" |
| Componentes visuais | `internal/survey` (130-08) | `Escolha`, `Progresso`, `CaixaResumo`, `LinhaChecagem`, `Rodape` | **reusar** | sem estilo em `cmd/` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `DUP-01`, `COD-04`, `COD-05`, `TST-02`, `TST-03`, `TST-04`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
# primeira vez: sem a pergunta de ativação nem a do gerenciador; forge.json igual ao padrão de hoje
go test ./cmd/forge-sdd -run '^(TestPrimeiraVezSemPerguntaDeAtivacao|TestPrimeiraVezSemPerguntaDoGerenciador|TestPrimeiraVezForgeJSONIgualAoPadrao|TestPrimeiraVezSemProximosPassosTecnicos)$' -count=1
# 3 passos com progresso, recomendado marcado e descrição; escolha por parte; tmux ausente e Windows
go test ./cmd/forge-sdd -run '^(TestEsteiraTresPassosComProgresso|TestEsteiraRecomendadoJaMarcado|TestEsteiraEscolherUmPorParte|TestEsteiraPermissoesMapeiamProjectEFull|TestEsteiraSemTmuxRecomendaJanelas|TestEsteiraWindowsSoJanelas|TestMudarAlgoAbreComOSalvo)$' -count=1
# checagem e "Abrir agora"; bloqueio continua sem gravar
go test ./cmd/forge-sdd -run '^(TestChecagemComSimbolosEFrases|TestAbrirAgoraGravaEAbre|TestMenu_BloqueioImpedeAbrirENaoGrava)$' -count=1
# painéis e barra
go test ./internal/pipeline -run '^(TestMensagemDoPainelPorPapel|TestMensagemAntesDaCLIEDoWorker|TestBarraDoTmuxNoAcentoComCtrlBEmPortugues|TestNomesDeSessaoNaoMudam)$' -count=1
# goldens dos 3 passos e da checagem em 100 colunas
go test ./cmd/forge-sdd -run '^(TestGoldenEsteiraSemCor|TestGoldenEsteiraComCor)$' -count=1
# forge pipeline init no terminal sem mudança (scripts e CI)
go test ./cmd/forge-sdd -run '^(TestPipelineInitSaidaIgual|TestPipelineInitInterativoAindaPerguntaCard)$' -count=1
# negativo: forge up com flags e sem TTY não pergunta nem muda o forge.json
go test ./cmd/forge-sdd -list '^TestUpNaoInterativoSemMudanca$' | grep -x TestUpNaoInterativoSemMudanca >/dev/null
go test ./cmd/forge-sdd -run '^TestUpNaoInterativoSemMudanca$' -count=1
go vet ./... && go test ./... -count=1
```

**Testes negativos obrigatórios (`TST-03`):** `TestUpNaoInterativoSemMudanca` falha se `forge up` com flags e sem TTY perguntar algo ou gravar um `forge.json` diferente do de hoje; `TestPipelineInitSaidaIgual` falha se a saída de `forge pipeline init` (sem TTY) mudar; `TestPrimeiraVezForgeJSONIgualAoPadrao` falha se o `forge.json` da ativação silenciosa diferir de `config.DefaultForgeConfig()` serializado.

**Prova no sandbox (RN-9):** `scripts/forge-dev.sh`; `scripts/sandbox-instalacao.sh um-projeto`; `forge-dev init . --yes`; dentro do tmux, `forge-dev` → "Iniciar esteira"; capturar (`tmux capture-pane -p` e `-p -e`) os passos 1, 2 e 3, a escolha por parte, a checagem com o resumo e, depois de "Abrir agora", os três painéis e a barra, em `$TMPDIR/forge-sandbox/capturas/130-10-<tela>.txt`; repetir sem tmux no PATH e com `NO_COLOR=1`; as capturas vão no corpo do PR. Em seguida "Mudar algo" com o salvo e o caminho "Abrir" (130-03) sem mudança.

## Fica para depois

Modo ao vivo como pergunta da primeira vez (D-10); esteira em vários repositórios (130 D3).
