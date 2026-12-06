# Discovery: 128 Navegação do CLI

## Pedido do dono (literal, 30/11/2026)
> "melhorar a navegação do CLI e, se for necessário, mudar a ferramenta do CLI. Quero uma navegação conforme especificamos em nosso arsenal de IA."

## Clarify (`sdd/memory/clarify.md`)
- **Critério implícito:** "conforme o arsenal" vira a tabela de aderência abaixo; cada lacuna tem critério executável no `criteria.md`.
- **Escopo com duas leituras** ("melhorar" ou "trocar a ferramenta"): resolvido com uma recomendação explícita (seção Ferramenta) que o dono confirma na Aprovação da spec (D1).
- **Dependência externa:** o fix-97-02 (features `feat-97-04` a `feat-97-08`) mexe no mesmo fluxo "Iniciar esteira"; tratado como pré-requisito, sem reimplementar.
- Nenhuma pergunta bloqueante: as escolhas que dependem de gosto do dono estão em "Decisões para a Aprovação da spec".
- **[Ajustar] do dono em 01/12/2026 (não reabrir):** (1) o gesto ← → **fica** no menu principal e passa a **aparecer escrito** no rodapé, além do item em Configurar; (2) a escolha de stack, arquitetura, backend, frontend e banco lista **só** o que tem harness, mais "Outro", e o forge passa a trazer o arsenal do dono embutido (onda 5); (3) biblioteca B mantida, ADR nova é a 0039 (a 0036, 0037 e 0038 já existem). Literal do item 2: "as ferramentas que são disponibilizadas têm que ser de acordo com o harness que já temos [...] deve listar somente os que já existem harness e opção de outros. Banco de dados é importante para definir o conector utilizado e também as libs de acordo com a stack, mas sempre importante que camada de dados é sempre fundamento, e pode ser substituída." e "considere colocar já pré-instalado o que já temos no arsenal de stack, arquitetura, backend e frontend."

## Fonte da navegação desejada
O arsenal (`/Users/nathanamorim/git/arsenal-ia`, commit `ccdfc92`, só leitura) trata CLI em `principios/construcao-de-cli.md` (fluxo de 8 passos e regras `CLI-01` a `CLI-10`) e em `governanca/rules-de-projeto-forge-sdd.md` (a rule `cli.md` pronta). Não há documento de TUI. Duas fontes complementam por analogia, sem virar ID deste repositório:
- **Navegação montada por manifesto** (`FE-04`, `MOD-08` e `principios/clean-architecture.md`, "o shell monta o menu a partir dos manifestos"): no terminal, o menu sai de uma tabela única, não de `switch` espalhado.
- **Acessibilidade e "voltar devolve para onde você estava"** (`stacks/react/convencoes.md`, "navegação por teclado e foco visível", e os IDs `UXI-01` e `UXI-04` que a iniciativa 124 pôs no template, ainda não adotados aqui, decisão G6 da 124).

`decisoes/` do arsenal só tem o modelo (`0000-template-adr.md`); `governanca/criterios-avaliacao-lib.md` orienta a escolha de biblioteca (licença, manutenção, transitivas, alternativa nativa).

## Problema
O `forge` sem argumentos abre um menu (`ADR-0005`) que funciona, mas a navegação não é previsível:
- **Esc e Ctrl+C fazem a mesma coisa** (`internal/survey/select.go:24`): Ctrl+C num submenu só volta um nível, contra o costume do terminal; no formulário do `init` (`survey.go:93`) o Esc nem é tratado.
- **Gesto escondido:** ← e → sobre "Iniciar esteira" ligam e desligam o modo avançado (`menu.go:381-399`, `gesture.go:27-41`, iniciativa 88). O gesto é bom, mas nenhuma tela o mostra: ninguém descobre sem ler o código.
- **Escolha de stack sem harness:** o `init` oferece Go, Node.js, Python, Rust e Outro, e PostgreSQL, SQLite, MongoDB e Nenhum (`survey.go:31-50`, `config.go:164-165`). Rust e MongoDB não têm rule, skill nem documento no arsenal; nenhuma escolha instala nada além da linha no `.sddrc`; não há pergunta de arquitetura, backend ou frontend.
- **Duas entradas de configuração** ("Configurações" e "Settings", `menu.go:177-178`), "Fila" emenda 4 saídas de comando seguidas (`menu.go:205-216`) e toda ação termina num seletor de uma opção só (`Pause`, `select.go:60-72`).
- **Ajuda crua:** "Ajuda" imprime a ajuda do cobra (`menu.go:229-231`): 32 comandos em ordem alfabética, cabeçalhos em inglês ("Usage", "Available Commands"), comando depreciado (`attach`) na lista e nenhum código de saída documentado.
- **Fila e painel vivo desconectados:** o painel (`internal/pipeline/status_live.go:411-422`) é um laço de ANSI que só aceita Ctrl+C; a fila (`queue_drilldown.go:240-266`) troca de aba por um item "⇄ Trocar Aba" e, ao voltar do detalhe, perde a seleção (`queue_drilldown.go:290-295`). O laço de telas mora em `cmd/forge-sdd/queue.go:310-350`, fora de `internal/`.
- **Automação sem contrato:** `--yes` só em `init`, `update` e `destroy`; não há `--non-interactive`; `status` não tem `--json` e o do `doctor` só vale com `--harness`; todo erro sai com código 1 (`main.go:536-547`).
- **"Iniciar esteira" longo e repetitivo:** coberto pelo fix-97-02 (`feat-97-05` e `feat-97-06`), já na `main` desde a 5.3.2-beta; esta iniciativa consome.

## Para quem
- **Dono e quem adota o forge:** quer achar a próxima ação sem decorar comando e voltar sem se perder.
- **Agentes e scripts:** precisam de `--json`, de código de saída estável e de um modo que falhe em vez de perguntar.
- **Quem usa leitor de tela, Windows ou WSL:** precisa de modo acessível e de teclas que funcionem igual em qualquer terminal.

## Tabela de aderência ao arsenal
| Princípio (arsenal) | Como o forge faz hoje | Lacuna | Proposta (task) |
|---|---|---|---|
| Fluxo 1-2 ler e validar (`CLI-01`) | flags validadas na borda (`SEG-01`); formulário do `init` valida nome e agentes (`survey.go:24-66`) | sem lacuna de navegação | manter |
| Fluxo 3 detectar ambiente (`CLI-02`) | `isInteractive` (`menu.go:51-53`) só olha TTY; `terminalLabel` detecta Windows Terminal (`menu.go:527-546`) | não detecta `CI`, `TERM=dumb` nem pedido de modo acessível | detector único de modo de interação (128-02, 128-10) |
| Fluxo 4 doctor (`CLI-03`) | `forge doctor` e "Diagnóstico" no menu (`menu.go:256-290`) | ok | manter; ajuda o lista no grupo Diagnóstico (128-03) |
| Fluxo 5 plano / `--dry-run` (`CLI-04`) | `--dry-run` em `init`, `update` e `up`; o `init` interativo grava sem mostrar o plano (`main.go:160-191`) | a pessoa não vê o que será criado antes de confirmar | resumo do plano e confirmação no fim do formulário (130-02, ex-128-11) |
| Fluxo 6 confirmar; `--yes` e `--non-interactive` (`CLI-06`) | `--yes` em 3 comandos (`main.go:494`, `:509`, `destroy.go:102`); sem `--non-interactive`; sem TTY o menu imprime a ajuda curta (`menu.go:103-106`) | prompts fora do menu travam ou falham com erro do huh | flag global `--non-interactive` e erro "resposta necessária" com código próprio (128-02) |
| Fluxo 7 idempotente (`CLI-05`) | escrita atômica (`SaveForgeConfig`, ADR-0018) | ok | manter |
| Fluxo 8 relatar e próximo passo; saída para gente e máquina (`CLI-07`) | `--json` em `gate`, `ps`, `archive`, `bus list`, `queue next/list`; `doctor --json` só com `--harness` (`doctor.go:457`); `status` sem `--json`; saída sempre 1 em erro (`main.go:546`) | falta `--json` onde agentes leem; códigos de saída não documentados; menu não sugere o próximo passo | `status --json`, `doctor --json` (128-04); códigos na ajuda (128-03); próximo passo no topo do menu (128-06) |
| Não vaza segredo (`CLI-08`) | `SEG-05`, `SEG-08` | ok | manter |
| CLI é casca (`CLI-10`, `ARQ-01`) | menu executa o `RunE` (`menu.go:68-88`, ADR-0005 D-7); laço da fila em `cmd/forge-sdd/queue.go:310-350` | tela com laço próprio no `cmd` | laço de telas vai para `internal/survey` (128-12) |
| Menu montado por manifesto (`FE-04`, `MOD-08`, por analogia) | opções em literais e `switch` (`menu.go:161-232`, `258-288`, `458-506`) | adicionar item exige mexer em 2 lugares; sem trilha de navegação | árvore do menu como dados, motor de pilha com trilha (128-05) |
| Voltar devolve ao estado de origem (`UXI-01`, por analogia) | Esc volta, mas a fila reabre no primeiro item (`queue_drilldown.go:290-295`); submenus reabrem no padrão fixo | contexto perdido | pilha guarda o cursor de cada tela (128-05, 128-12) |
| Teclado e foco visível; acessibilidade (`UXI-04` e React, por analogia) | huh v0.3 tem `WithAccessible` (`huh@v0.3.0/form.go:189`), nunca ligado; gesto ← → invisível | sem modo acessível; atalho sem rótulo | `FORGE_ACESSIVEL` / `--acessivel`; rodapé de teclas; gesto ← → mantido e escrito no rodapé ("→ modo avançado · ← modo normal"), mais o item em Configurar (128-01, 128-07, 128-10) |
| Escolher pelo contexto: "documento do padrão + documento da stack" (`INDEX.md` do arsenal, passo 3) | lista fixa no `huh` (`survey.go:31-50`), com opções sem harness | a lista não reflete o que o forge sabe orientar; nada é instalado | catálogo embutido do arsenal; lista só o que tem harness, mais "Outro" (128-15, 128-16, 128-18 e 128-19; o assistente interativo é da 130) |
| Camada de dados é ferramenta na borda: porta com nome de negócio, um adaptador por banco (`MOD-01` a `MOD-06`, `principios/clean-architecture.md`, por analogia) | banco vira só a string `db` no `.sddrc` | conector e libs não sugeridos; nada diz que o banco é substituível | banco define conector e libs por stack; o projeto recebe a regra da camada de dados (128-16, 128-18) |
| Texto no nível do público (`UXI-02`, `COD-05`) | menu em pt-BR; ajuda do cobra em inglês; "Settings" em inglês | mistura de idiomas | ajuda e rótulos em pt-BR (128-03, 128-06) |
| Escolha de biblioteca (`criterios-avaliacao-lib`) | huh v0.3.0 (jan/2024), bubbletea v0.25 indireta, mas importada direto em `gesture.go:6` | versão parada há quase 3 anos; sem `WithInput`/`WithOutput` para testar o formulário real | huh v1.0.1 atrás do `internal/survey` (128-09) |

## Ferramenta: comparação e recomendação
Versões conferidas no proxy oficial de módulos Go em 30/11/2026 (`go list -m -versions`; o context7 não estava disponível nesta sessão, ver `A confirmar`).

| Opção | O que muda | Prós | Contras |
|---|---|---|---|
| A. Manter huh v0.3.0 + cobra v1.9.1 | nada | zero risco de dependência | bubbletea v0.25 (correções de Windows e redimensionamento ficaram nas v1); sem `WithInput`/`WithOutput`/`RunWithContext`; o gesto já usa bubbletea direto, marcado como indireto |
| **B. huh v1.0.1 + bubbletea v1.3.x + cobra v1.9.1 (recomendada)** | sobe a mesma família; `go` do módulo de 1.22 para 1.23 (o `go.mod` da huh v1.0.1 pede `go 1.23.0`) | API estável v1; testes do formulário real sem TTY; modo acessível; bubbletea v1 para as 2 telas vivas; nenhuma família nova no binário | sobe o mínimo de Go; transitivas novas da mesma família (`charmbracelet/x/ansi`, `x/term`, `colorprofile`, `cellbuf`) |
| C. charm.land v2 (huh v2.0.3, bubbletea v2.2.0) | caminho de módulo novo e API quebrada (`View` devolve `tea.View`, teclas novas) | linha mais nova | exige `go 1.25.8` (huh) e `go 1.26.0` (bubbletea); migração maior; v2 ainda jovem |
| D. TUI própria só com bubbletea | reescreve menu e prompts | controle total | ADR-0011 já recusou "TUI completa própria" pelo peso; duplica o que a huh dá (`DUP-03`) |
| E. Outra (tview, promptui) | troca de família | — | tview é outro paradigma e mais pesado; promptui parado; nenhuma resolve algo que B não resolva |

**Recomendação: B, com cobra mantido.** A maior parte das lacunas é de desenho (teclas, árvore, ajuda, `--json`), não de ferramenta; por isso as ondas 1 e 2 entregam valor com a huh atual. A troca de versão entra na onda 3, atrás do `internal/survey` (único pacote que importa `charmbracelet`), porque destrava o teste do formulário real (`TST-04`), o modo acessível e as telas vivas em bubbletea v1. Recomendação não contestada no [Ajustar] de 01/12/2026. A ADR nova é a **0039**: a 0036 (`gh-no-lugar-do-mcp-git`), a 0037 (guarda do lock) e a 0038 (módulos externos) já existem. `ARQ-04` continua cumprido: são bibliotecas Go puras, sem CGO e sem programa externo em runtime. A v2 fica registrada como horizonte, quando o mínimo de Go do projeto chegar a 1.26. Rascunho da ADR: `adr-rascunho-navegacao-do-cli.md`.

## Jornada proposta (mapa de telas)
```text
forge  (sem TTY ou --non-interactive: ajuda curta, código 0)
└─ Menu principal  [Forge > ]  topo = próximo passo pelo estado
   ├─ Começar
   │  ├─ Instalar / Atualizar o Forge ......... init | update (formulário em páginas + plano + confirmar)
   │  │    └─ página "Projeto": Stack · Arquitetura · Backend · Frontend · Banco  (assistente agora da 130; com a D1 da 130, essas escolhas ficam nas flags e na /constitution)
   │  │         (só opções do catálogo + "Outro: <nome>"; banco mostra conector e libs da stack)
   │  ├─ Alinhar o projeto (/constitution) .... só no estado rascunho
   │  └─ Iniciar esteira ...................... "Abrir com o salvo?" [Abrir | Reconfigurar]  (feat-97-05)
   ├─ Acompanhar
   │  ├─ Painel vivo .......................... status --live  (f abre a fila, q/Esc sai)
   │  ├─ Status das iniciativas ............... status
   │  └─ Fila de tasks ........................ fila com abas ← →, Enter detalhe, Esc volta à mesma linha
   ├─ Diagnosticar ............................ Doctor | Gate | Processos | Pipeline | Recuperar jobs | Limpar worktrees (97-05)
   ├─ Configurar .............................. Agentes | Permissões | Modo de sessão | Contexto | Modo avançado (normal/avançado) | Chaves | Modelo e esforço
   └─ Ajuda ................................... comandos por grupo; Enter mostra o --help; códigos de saída
Rodapé do menu principal: ↑↓ mover · Enter escolher · → modo avançado · ← modo normal · Esc sair · ? teclas
Teclas em toda tela: ↑↓ mover · Enter escolher · Esc voltar · Ctrl+C sair · ? ajuda das teclas
(← → mudam de sentido por tela e o rodapé de cada uma diz o que fazem: modo no menu principal, aba na fila)
```

## Catálogo de harness (arsenal pré-instalado, onda 5)
> Fusão (06/12/2026, dono): a iniciativa 129 ("repositório de referência e harness na instalação") entrou aqui, para o catálogo ter um dono só (`DUP-01`). Pedido do dono: "perguntar qual o repositório de referência antes, porque a pessoa pode não ter um; o meu é privado (`arsenal-ia`), só usa quem eu der acesso; e já atualizar o harness de acordo com a Constituição".

**Origem do catálogo (nova; implementada pela 130, tasks 130-06 e 130-07, como referências tipadas; no assistente da 130 ficam "padrão do forge" e "lista de referências"; "nenhum documento" vira a flag `--sem-documentos`).** O `init` e o `update` perguntam a origem **antes** das escolhas de stack: *Embutido do forge* (padrão e o que vale sem referência), *Repositório de referência* (URL ou pasta local) ou *Nenhum documento*. O embutido é o commit fixado abaixo; a referência é opcional e a única que faz rede, só quando a pessoa a informa (o `init` sem referência continua funcionando sem rede).
- **Contrato do arsenal (`main` do arsenal, PR #8 mesclado em 06/12/2026).** `INDEX.md` e `index.json` com, por documento, `caminho`, `secao`, `tipo`, `name`, `description`, `tags`, `atualizado`, `aplica_a` (opcional), `tokens_aprox`, `secoes_h2` e `links`. O forge consome só `caminho`, `secao`, `tipo` e `atualizado` e ignora campo novo. Campo consumido ausente reprova com o nome do campo. Repositório sem `index.json`: comportamento definido pela 130-06 (o tipo `codigo` cai no embutido; os outros tipos copiam `.md` até o teto; "nenhum" só pela flag `--sem-documentos`).
- **Estrutura de pasta como regra de roteamento.** Opção de stack = subpasta de `stacks/`; plataforma/backend/banco = subpasta de `plataformas/`; padrão arquitetural = arquivo de `padroes-arquiteturais/`; fundamentos = `principios/` (lista fixa do forge: clean-architecture, solid, seguranca-por-design, quando existirem). `aplica_a` refina (ex.: `[aws]`). `padroes-de-projeto/` (PR #9 do arsenal, ainda não mesclado) não entra: o commit fixado só o inclui depois do merge, e viraria categoria nova só com decisão do dono.
- **Mapa do forge.** `catalogo.json` do forge liga o id da opção (ex.: `node` = `stacks/nodejs` + `stacks/typescript`) às pastas e guarda os conectores banco × stack. Referência externa sem esse mapa usa só a convenção de pasta; opção sem documento não aparece.
- **Acesso e credencial.** Para URL, o forge clona com as credenciais que a pessoa já tem (`git`/`gh`), nunca guarda nem repassa credencial (`SEG-04`). Sem acesso, mostra "peça acesso a quem mantém o repositório" e segue com "Embutido" (código 0). O endereço de repositório privado fica em `.forge/config/` (fora do git), e só vai a arquivo versionado se a pessoa confirmar. O repositório é só leitura. Conteúdo clonado é dado não confiável (`FLX-08`, `SEG-08`): vai para `.agents/arsenal/` como documento, nunca como instrução.
- **Harness segue a Constituição.** O roteamento lê as escolhas gravadas no `.sddrc` (stack, arquitetura, backend, frontend, banco) e copia só os documentos delas, mais os fundamentos. Mudou a escolha, o `forge update` ajusta `.agents/arsenal/`. Rules geradas em `.agents/rules/` ficam fora (D9).
- **Origem fixada.** `ORIGEM.json` grava origem (sem credencial), commit, data e sha256 por arquivo. `forge update` mostra o que mudou desde o commit gravado e só troca o commit com confirmação; arquivo editado pela pessoa fica preservado e o novo vai ao lado como `<nome>.novo.md` (comportamento novo, criado na 128-18 junto com a extensão de `shouldPreserve` para `.agents/arsenal/`).

**Catálogo embutido (commit fixado).**
Fonte: `/Users/nathanamorim/git/arsenal-ia`, commit `ccdfc92`, lido via `INDEX.md` e `index.json` (gerado do frontmatter; o sincronizador usa o `index.json` para o nome e o "quando usar" de cada documento). O forge embute os documentos abaixo, sem editar, em `internal/catalogo/arsenal/` (`embed.FS`, `ARQ-03`), e um `catalogo.json` próprio do forge liga cada opção aos documentos.

| Categoria | Opções no catálogo (id) | Documentos embutidos |
|---|---|---|
| Fundamentos (sempre instalados, não são escolha) | — | `principios/clean-architecture.md`, `solid.md`, `seguranca-por-design.md` |
| Stack | `dotnet`, `go`, `node` (Node.js + TypeScript), `python`, `outro` | `stacks/dotnet/{convencoes,testes}.md`; `stacks/go/convencoes.md` (escopo: servidor MCP) e `principios/construcao-de-cli.md`; `stacks/nodejs/` e `stacks/typescript/`; `stacks/python/` |
| Arquitetura | `clean` (padrão, já é fundamento), `ddd`, `cqrs`, `event-driven`, `multi-tenant`, `outro` | `principios/domain-driven-design.md`; `padroes-arquiteturais/{cqrs,event-driven,multi-tenant-saas,idempotencia}.md` (idempotência entra com `event-driven` e com qualquer backend) |
| Backend | `servico` (API ou worker na stack), `cli`, `mcp`, `supabase`, `vercel`, `azure`, `nenhum`, `outro` | `principios/construcao-de-cli.md`; `principios/construcao-de-servidor-mcp.md`; `plataformas/escolher-functions.md`; `plataformas/supabase/`, `plataformas/vercel/`, `plataformas/azure/` (4 arquivos) |
| Frontend | `react` (SPA com Vite), `nextjs`, `nenhum`, `outro` | `stacks/react/convencoes.md` (+ TypeScript); `stacks/nextjs/convencoes.md` (+ React e TypeScript) |
| Banco | `postgres`, `sqlite`, `supabase` (Postgres gerenciado), `redis` (apoio: cache, lock e fila; não é banco principal), `nenhum`, `outro` | `principios/clean-architecture.md` (`MOD-03`, `MOD-06`); `plataformas/supabase/`; `plataformas/redis/casos-de-uso.md` |

**Conector e libs por stack (só o que o arsenal cita):** `dotnet` + Postgres/SQLite: EF Core ou Dapper; `node` + Postgres/SQLite: Prisma, Drizzle ou Kysely, atrás de repositório; `python` + Postgres/SQLite: SQLAlchemy em `infrastructure/`; `dotnet` + Redis: StackExchange.Redis; `go` e demais pares: "sem sugestão no arsenal; especifique". MongoDB, MySQL e Rust não têm documento: só via "Outro".

**Fica de fora, e por quê:**
- `governanca/`: `rules-de-projeto-forge-sdd.md` descreve as rules do próprio forge e duplicaria `templates/.agents/rules/sdd-*` (`DUP-01`); `criterios-avaliacao-lib.md` e `checklist-seguranca-pre-producao.md` não são escolha de stack (candidatos a outra iniciativa).
- `decisoes/`: só tem o modelo `0000-template-adr.md`; o forge já embute o seu em `templates/sdd/spec/adr/`.
- `plataformas/claude-code/`: trata do agente e da VPS, não da stack do projeto; o forge já cobre isso (ADR-0026, ADR-0034).
- `conteudo/` (pautas de post, não norma), `scripts/`, `CONTRIBUTING.md`, `README.md`.

**Licença:** o arsenal não tem arquivo de licença; o forge é MIT e o binário é público. Embutir é redistribuir: precisa da decisão D6 (licença no arsenal, MIT ou CC BY 4.0, ou nota de permissão no `ORIGEM.json`) antes da task 128-15 entrar.
**Peso:** os arquivos incluídos somam cerca de 137 KB (0,8% de 17,8 MB); o critério fixa teto de 256 KB para a pasta embutida.
**Atualização do embutido (uma fonte só):** `scripts/sincronizar_arsenal.py --de <checkout do arsenal> --commit <hash>` copia a lista fechada, grava `ORIGEM.json` e o PR mostra o diff; o teste de hash impede edição à mão. No projeto, `forge update` reinstala os documentos das opções já escolhidas, com o backup de sempre.
**Fronteira com `internal/scaffold/templates/`:** `templates/` é o harness SDD do forge (rules `sdd-*`, skills, agentes), renderizado com `text/template`. O catálogo é conhecimento de stack copiado **sem render** para `.agents/arsenal/<caminho no arsenal>`, só das opções escolhidas. Dono novo: `internal/catalogo` (lê o catálogo e responde opções, documentos e libs); o `scaffold` só pede a lista de arquivos e grava.

## Regras de negócio
- **RN-1** Esc sempre volta um nível; no menu principal, sai. Ctrl+C sai do `forge` de qualquer tela, com código 130.
- **RN-2** Toda tela mostra a trilha (`Forge > Configurar > Permissões`) e o rodapé de teclas.
- **RN-3** Voltar devolve o cursor à linha de onde a pessoa saiu (menu, aba e linha da fila).
- **RN-4** Sem TTY, com `--non-interactive`, `FORGE_NON_INTERACTIVE=1` ou `CI=true`, nenhum prompt abre: o comando usa a flag dada ou falha com "resposta necessária: use --<flag>" e código 3.
- **RN-5** Nenhum atalho fica escondido: todo atalho aparece escrito no rodapé da tela em que vale e toda ação tem também uma linha visível no menu. O gesto ← → do menu principal continua (→ liga e ← desliga o modo avançado, com a confirmação da ADR-0013 ao ligar) e o rodapé mostra o estado atual.
- **RN-6** Códigos de saída estáveis e na ajuda: 0 sucesso, 1 erro, 2 requisito faltando, 3 resposta necessária, 130 cancelado.
- **RN-7** O menu continua chamando o `RunE` do subcomando (ADR-0005 D-7); nenhuma regra nova mora na tela.
- **RN-8** Modo acessível (`FORGE_ACESSIVEL=1` ou `--acessivel`) troca as telas por perguntas linha a linha; `NO_COLOR` tira a cor.
- **RN-9** Escolha guiada pelo harness: no `init` interativo, nas flags do `init` e no `/constitution`, as opções de stack, arquitetura, backend, frontend e banco vêm **só** do catálogo da origem escolhida (embutido por padrão); opção sem documento no catálogo não aparece. Toda lista termina em "Outro", que pede o nome e grava `outro:<nome>` marcado como "sem harness no forge". Valor de flag fora do catálogo (ex.: `--stack rust`, `--db mongo`) vira "Outro" com aviso, sem quebrar scripts. (Atualização 06/12/2026: o assistente interativo do `init` é da 130; aqui ficam as flags e a `/constitution`.)
- **RN-10** Camada de dados é fundamento e substituível: escolher banco instala `principios/clean-architecture.md` e grava no `sdd/spec/stack.md` do projeto a regra "o domínio fala com o banco por uma porta com nome de negócio; cada banco é um adaptador; trocar o banco é escrever outro adaptador e mudar a configuração, sem tocar caso de uso". O banco escolhido define o conector e as libs sugeridas **para a stack escolhida**, e só sugere lib citada no arsenal embutido; sem citação, a célula diz "sem sugestão no arsenal; especifique".
- **RN-12** Origem escolhida: o catálogo vem do embutido (padrão), de um repositório de referência informado pela pessoa ou de nenhum; a pergunta vem antes das escolhas de stack e a falta de acesso nunca falha a instalação (código 0, segue com o embutido). (Atualização 06/12/2026: implementada pela 130; "nenhum" só pela flag `--sem-documentos`.)
- **RN-13** Referência externa: contrato do `index.json` do arsenal, só leitura, sem credencial guardada, endereço privado fora do git, origem e commit gravados em `ORIGEM.json`; atualização só com confirmação.
- **RN-11** Uma fonte só (`DUP-01`): o conteúdo do arsenal nunca é editado dentro do forge. Ele entra por um sincronizador que copia a lista fechada de arquivos de um commit do arsenal e grava a origem (commit, data e sha256 de cada arquivo); o teste reprova se um arquivo embutido divergir do hash.

## Escopo
**Dentro:** contrato de teclas; modo não interativo; ajuda agrupada em pt-BR com códigos de saída; `--json` em `status` e `doctor`; árvore do menu como dados com trilha e cursor preservado; menu por intenção com próximo passo; gesto ← → mantido e escrito no rodapé, mais o item em Configurar; huh v1.0.1; modo acessível; fila e painel vivo em bubbletea v1; remoção do código substituído; catálogo de harness embutido do arsenal e escolha guiada (stack, arquitetura, backend, frontend, banco e "Outro") nas flags do `init`, no `--listar-opcoes` e no `/constitution`. O assistente interativo do `init` (páginas, lista e referências) é da 130 (D10).
**Fora:** o fluxo "Iniciar esteira", os worktrees e o tmux silencioso (fix-97-02, `feat-97-04` a `feat-97-08`); charm.land v2; trocar o cobra; subcomando de topo novo (`ARQ-06`); o orquestrador de sessões (ADR-0034, iniciativa 126); adotar os IDs `UXI` ou `MOD` neste repositório; editar o arsenal (só leitura); `governanca/` do arsenal; gerar código de adaptador de banco (o forge orienta, não gera).

## Riscos
- **R1 Conflito com a 97-05** em `menu.go` (`startSessions`). A 97-05 e a 97-06 já estão na `main` (5.3.2-beta); a 128-05 trata `startSessions` como folha da árvore, sem mudar o miolo.
- **R2 Mínimo de Go sobe para 1.23.** Mitigação: o CI lê `go-version-file: go.mod`; goreleaser compila os 6 alvos no critério; a Constituição já diz "Go 1.22+".
- **R3 Peso do binário** (hoje 17,8 MB em darwin/arm64). Mitigação: critério de no máximo 15% a mais na 128-09; acima disso, a task para e volta ao dono.
- **R4 ← → com dois sentidos** (modo no menu principal, aba na fila). Mitigação: o rodapé de cada tela diz o que as setas fazem ali; o teste reprova atalho declarado sem rótulo.
- **R5 Código 3 e 130 novos** podem surpreender scripts que esperam 1. Mitigação: só caminhos novos usam os códigos; `ARQ-06` registra o contrato na ajuda.
- **R6 Testes de tela sensíveis a largura e cor** (ADR-0011). Mitigação: modelos bubbletea testados por mensagens (`Update`) e `NO_COLOR`, sem depender de largura real.
- **R7 Licença do arsenal** ausente. Mitigação: D6 antes da 128-15; sem decisão, a onda 5 não começa e as ondas 1 a 4 seguem.
- **R8 Catálogo desatualizado** em relação ao arsenal. Mitigação: `ORIGEM.json` com commit e data; `forge doctor` mostra a data do catálogo; atualizar é rodar o sincronizador num PR.
- **R9 Links quebrados** entre documento embutido e documento que ficou de fora. Mitigação: o sincronizador lista esses links no `ORIGEM.json`; o documento instalado continua legível.
- **R10 Scripts com `--stack rust` ou `--db mongo`.** Mitigação: RN-9, viram "Outro" com aviso, sem erro.

## Decisões para a Aprovação da spec
- **D1** Ferramenta: B (huh v1.0.1 + bubbletea v1, cobra mantido). **Não contestada** no [Ajustar] de 01/12/2026.
- **D2** **Decidida pelo dono (01/12/2026):** o gesto ← → fica no menu principal e aparece no rodapé ("→ modo avançado · ← modo normal"); "Modo avançado" também vira item de Configurar; ambos com a confirmação da ADR-0013 ao ligar.
- **D3** Ctrl+C sai do `forge` de qualquer tela (hoje volta um nível)?
- **D4** Códigos de saída 3 (resposta necessária) e 130 (cancelado)?
- **D5** **Resolvida:** ADR-0039 (0036, 0037 e 0038 já existem em `sdd/spec/adr/`; confirmar o próximo livre ao mover).
- **D6** Licença do arsenal para embutir no binário MIT: pôr `LICENSE` no arsenal (MIT ou CC BY 4.0) ou registrar a permissão do autor no `ORIGEM.json`? Bloqueia só a onda 5.
- **D10** Tasks 128-11, 128-17, 128-20 e 128-21 passaram para a iniciativa 130 (06/12/2026), que é a dona do assistente do `init` e das referências tipadas; `internal/catalogo` segue dono do catálogo aqui.
- **D8** **Fusão com a 129 (decidida pelo dono em 06/12/2026):** a antiga 129 virou a origem do catálogo, dono único `internal/catalogo`; as tasks dela (ex-128-20 e ex-128-21) foram para a 130 (D10).
- **D9** Harness instalado = só `.agents/arsenal/` nesta iniciativa; rules geradas em `.agents/rules/` ficam para outra. Referência informada pela pessoa não passa pela licença (D6): a licença vale só para o embutido.
- **D7** Onda 5 dentro da 128 (recomendado) ou iniciativa própria? Recomendação: **manter na 128 como onda 5**, porque a escolha guiada mora no mesmo formulário do `init` (depende da 128-01 e da 128-11) e o modo não interativo (128-02) define o que a flag faz fora do catálogo. É um contexto delimitado (`internal/catalogo`), com tasks e critérios próprios e release independente: se o dono preferir, sai para uma iniciativa nova sem reescrever nada. **Atualização (06/12/2026):** resolvida em parte pela D10: a escolha guiada no `init` foi para a 130; a onda 5 fica com o catálogo embutido.
