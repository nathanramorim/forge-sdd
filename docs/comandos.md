# Referência de Comandos

O ecossistema **forge-sdd** fornece um conjunto de ferramentas divididas entre **Comandos de Terminal (CLI)** e **Comandos de Chat (Agentes de IA)** para guiar o ciclo de desenvolvimento.

---

## 💻 1. Comandos de Terminal (CLI / NPX)
Executados diretamente no terminal do desenvolvedor, normalmente utilizando o wrapper NPX.

### `forge init [diretório]`
- **O que faz:** Inicializa toda a estrutura de pastas do Forge-SDD (diretórios `sdd/`, `.vscode/`, `.gemini/`, `.github/`, etc.) adaptada para os agentes de IA escolhidos.
- **Como usar:**
  - **Interativo (Recomendado):**
    ```bash
    forge init
    ```
  - **Automático (Não-Interativo via flags):**
    ```bash
    forge init --yes --name "Meu Projeto" --stack "go" --db "postgres" --agent "gemini,claude"
    ```
  - **Simulação (Dry-run):**
    ```bash
    forge init --dry-run
    ```

### `forge update [diretório]`
- **O que faz:** Atualiza as regras estruturais de agentes de um projeto existente ou adiciona novos agentes de IA (ex: adicionar Claude a um projeto que só usava Gemini), preservando estritamente os dados de domínio (features, memory, etc.).
- **Segurança (Preservação de Domínio):** Para evitar perda de dados, o comando atualiza apenas arquivos estruturais e de agentes (como `.gemini/`, `.claude/`, `CLAUDE.md`, `GEMINI.md`, `sdd/.sddrc` e `sdd/.sdd-version`). Todo o domínio do projeto sob a pasta `sdd/` (incluindo suas especificações de features, histórico de releases e arquivos de memória como `progress.md`) é estritamente preservado.
- **Como usar:**
  - **Interativo:**
    ```bash
    forge update
    ```
  - **Automático (Não-Interativo via flags):**
    ```bash
    forge update --yes --upgrade --agent "gemini"
    ```
    - **Flags Disponíveis:**
      - `--yes`: Pula os prompts e executa a ação imediatamente.
      - `--agent <lista,de,agentes>`: Adiciona novos agentes (ex: `claude,gemini,openai`).
      - `--upgrade`: Atualiza a estrutura para a versão mais recente do CLI.
      - `--version <versao>`: Atualiza a estrutura para uma versão específica (ex: `1.6.0`).

### `forge version`
- **O que faz:** Exibe a versão instalada do CLI do forge.
- **Como usar:**
  ```bash
  forge version
  ```

### `forge` (Menu Interativo Unificado)
- **O que faz:** O portal de entrada do desenvolvedor. Abre um menu contextual rápido, elegante e direto ao ponto que exibe o nome do projeto e branch atual, permitindo iniciar as 3 sessões da esteira (Discovery, Builder, Reviewer) com 1 Enter, inspecionar a fila, rodar diagnósticos e configurar agentes sem submenus confusos.
- **Como usar:**
  ```bash
  forge
  ```

### `forge ps [flags]`
- **O que faz:** Monitor transparente de processos em tempo real. Identifica todos os workers, CLIs de IA, painéis tmux e subprocessos (testes, compiladores) atrelados ao projeto. Exibe PID, % de CPU, memória RAM (RSS em MB), contabilidade acumulada de tokens consumidos por painel (`TOKENS (IN/OUT)`), tempo ativo e estado de cada processo.
- **Como usar:**
  ```bash
  forge ps
  forge ps --json             # saída em JSON para automações, incluindo tokens_summary
  forge ps --kill-zombies     # encerra com segurança processos orfãos/presos
  ```

### `forge archive [flags]`
- **O que faz:** Arquiva iniciativas concluídas consolidando seus artefatos em `sdd/archive/discovery/<iniciativa>/`, registra a conclusão em `sdd/memory/progress-log.md` e gera telemetria determinística em `sdd/.metrics/`. É acionado de forma programática pela esteira (auto-archive) quando todas as tarefas da iniciativa forem aprovadas, ou sob demanda via CLI.
- **Como usar:**
  ```bash
  forge archive                                # arquiva a iniciativa ativa da branch atual
  forge archive --initiative <id-da-iniciativa> # arquiva explicitamente uma iniciativa
  forge archive --json                         # resultado estruturado em JSON
  ```

### `forge status [flags]`
- **O que faz:** Exibe o status das iniciativas em `sdd/discovery/` com suas branches, estado, próximo passo e contagem de tarefas.
- **Modo Live (`--live` ou `-l`):** Status executivo tríplice de altíssima velocidade (< 100ms) e baixíssimo consumo de tokens (< 200 tokens). Captura em tempo real o que o agente ativo está fazendo na tela (`tmux capture-pane` ou últimas linhas de `.forge/runtime/logs/`), o checklist de tarefas da esteira (`queue panel`) e os commits recentes no git.
- **Como usar:**
  ```bash
  forge status                # lista iniciativas e estado da fila
  forge status --live         # status executivo tríplice em tempo real
  forge status -l             # shorthand para modo live
  forge status --all-branches # inclui iniciativas de todas as branches locais e remotas
  ```

### `forge doctor [diretório]`
- **O que faz:** Diagnostica a saúde e a integridade da metodologia instalada no repositório. Verifica a existência de arquivos estruturais, valida se as pastas e integrações físicas dos agentes de IA estão de acordo com o `.sddrc`, lista as features em andamento e detecta deriva de convenção de nomenclatura (mistura de `feat-NN` sequencial com `feat-xxxx` por hash em `sdd/features/` e `sdd/discovery/`).
- **Como usar:**
  ```bash
  forge doctor
  ```

### `forge autopilot [diretório]`
- **O que faz:** Ativa o modo autopilot criando `sdd/.sdd-auto-pilot`, mas só libera a criação depois que o projeto acumular um número mínimo de ciclos completos (`outcome: approved`) registrados em `sdd/.metrics/` — preservando a função didática da metodologia para quem ainda está aprendendo. Idempotente se o arquivo já existir.
- **Como usar:**
  ```bash
  forge autopilot
  ```
  - **Flags Disponíveis:**
    - `--min-cycles <N>`: Número mínimo de ciclos completos exigidos (default: `3`).
    - `--skip-graduation`: Bypass consciente — ativa o autopilot mesmo sem os ciclos mínimos completos.

### `forge destroy [diretório]`
- **O que faz:** Desinstala e remove completamente toda a estrutura do Forge-SDD e integrações de agentes de IA locais (como a pasta `sdd/`, `.claude/`, `.gemini/`, `CLAUDE.md`, etc.). Requer confirmação interativa de segurança, a menos que a flag `--yes` esteja presente.
- **Como usar:**
  - **Confirmando interativamente:**
    ```bash
    forge destroy
    ```
  - **Remoção Direta:**
    ```bash
    npx @nathanramorim/forge-sdd destroy --yes
    ```
  - **Simulação (Dry-run):**
    ```bash
    npx @nathanramorim/forge-sdd destroy --dry-run
    ```

### `forge <módulo> [argumentos...]` (módulos externos, opcionais)
- **O que faz:** roda um módulo externo que você listou em `Módulos permitidos` na Constituição, instalou (`forge modulo instalar`) e autorizou (`forge modulo aprovar`). A lista vale na Constituição da branch principal, não na da árvore de trabalho. Os argumentos vão ao módulo sem o forge interpretá-los, com o seu terminal e sem prazo. Sem módulo permitido o forge não lê a pasta de usuário, não cria processo e o `--help` fica igual; com módulo pronto, o `--help` ganha a seção "Módulos".
- **Segurança:** o módulo só roda com nome na Constituição da branch base, binário na pasta de usuário, `sha256` igual ao autorizado e contrato compatível. Recebe só `PATH`, `HOME`, `LANG`, `TERM` e `FORGE_*` (`GH_TOKEN` só se declarado; o menu de autorização avisa quando o módulo o receberá). Detalhes na ADR-0038.

### Eventos e `forge modulo contexto --json` (módulos externos)
- **Eventos (contrato v1, só aditivo):** com módulo autorizado, o forge o avisa depois de gravar, em `queue next`, `complete`, `review`, `merged`, `reconcile` (nunca em `--dry-run` nem pulado) e `pipeline pr-opened`. Os eventos ligados hoje são `feature.estado_mudou` (`de`, `para`), `veredito.gravado` (`ponto`, `conforme`, `head_sha`), `pr.aberto` e `pr.mesclado`. `spec.aprovada` e `iniciativa.arquivada` existem na lista fechada, mas ainda não têm ponto de emissão ligado. O módulo só recebe o evento que declara no manifesto (`eventos`).
- **Envelope:** JSON no stdin de `<binário> evento`, com `contrato`, `evento`, `id`, `em` e `dados`. Só campos de formato fechado: nunca caminho, texto livre, spec, parecer, credencial nem ambiente. `conforme` é booleano: `conforme` vira `true`; violação e dúvida saem como `false`.
- **Prazo e disjuntor:** cada evento espera o módulo até 2 s e cada comando do forge gasta no máximo 3 s no total. Depois do primeiro erro, prazo estourado ou orçamento gasto, o resto daquele comando não emite mais. A falha é silenciosa e não muda a saída nem o código do comando; a resposta do módulo é descartada (não há canal de volta).
- **`forge modulo contexto --json`:** foto só de leitura com iniciativas (ativa, backlog ou entregue), estado e PR por feature, `wip_humano`, `modo` e `max_parallel_tasks`. Não grava nada, não segue link simbólico e tem limite de tamanho.

---

## 🤖 2. Comandos de Chat (Agentes de IA / Chatmode)
Digitados na interface de chat do agente de IA configurado no projeto (ex: Gemini, Claude Code, GitHub Copilot Chat). Eles disparam prompts padronizados sob a pasta `.gemini/prompts/` (ou correspondente ao agente configurado).

### `/status` ou `"qual o progresso?"`
- **Quando usar:** No início de qualquer sessão de trabalho ou para acompanhar o andamento da esteira em tempo real.
- **O que faz:** Executa a verificação tríplice (painel tmux ou logs, fila e commits git) e devolve o status da esteira formatado estritamente no template canônico de baixo consumo de tokens (< 200 tokens). Também pode ser invocado pelo CLI com `forge status --live`.
- **Exemplo de uso:** 
  > `/status`

### `/tutorial` ou `"me ensine o ciclo SDD"`
- **Quando usar:** Na primeira vez que for usar a metodologia, antes de rodar `/discovery` com uma demanda real.
- **O que faz:** Guia um ciclo SDD completo e fictício (discovery → features → PLAN/ACT/CLOSE), isolado em `sdd/discovery/_tutorial/` e `sdd/features/_tutorial/`, sem tocar `sdd/features/index.md`, `sdd/memory/progress.md` ou telemetria.
- **Exemplo de uso:** 
  > `/tutorial`

### `/discovery <ideia>` ou `"fazer discovery de..."`
- **Quando usar:** Quando você tem uma ideia ou demanda vaga e precisa debater arquitetura, especificações técnicas e viabilidade.
- **O que faz:** Inicia uma sessão de descoberta com duas personas virtuais da IA (PM + Engenheiro Sênior) e gera especificações preliminares em `sdd/discovery/`.
- **Exemplo de uso:** 
  > `/discovery Criar um sistema de notificações por e-mail`

### `/nova-feature <nome>` ou `"criar nova feature..."`
- **Quando usar:** Para registrar uma evolução específica ou requisito novo já mapeado e definido.
- **O que faz:** Cria a branch local correspondente e gera o arquivo de especificação inicial em `sdd/features/feat-XX-nome.md`.
- **Exemplo de uso:** 
  > `/nova-feature login-oauth`

### `/split-features`
- **Quando usar:** Se um plano de discovery ou tarefa se tornou complexo demais (geralmente contendo mais de 7 sub-tarefas).
- **O que faz:** Quebra um arquivo de plano em múltiplas features menores e independentes no backlog.
- **Exemplo de uso:** 
  > `/split-features`

### `/proxima-feature` ou `"iniciar próxima tarefa"`
- **Quando usar:** Quando estiver pronto para começar a programar a próxima tarefa pendente.
- **O que faz:** Analisa o backlog, seleciona a próxima feature pendente (`status: todo`), faz o checkout na branch correta e prepara o ambiente para o agente codificar.
- **Exemplo de uso:** 
  > `/proxima-feature`

### `/revisar` ou `"validar feature"`
- **Quando usar:** Antes de abrir um Pull Request ou fazer o merge de uma feature.
- **O que faz:** Executa os testes de integração, verificações de lint e auditoria geral para garantir a conformidade técnica da implementação atual.
- **Exemplo de uso:** 
  > `/revisar`

### `/constitution` ou `"alinhar arquitetura"`
- **Quando usar:** No início do projeto ou após mudanças drásticas de arquitetura/dependências.
- **O que faz:** Faz uma varredura completa do repositório para mapear as dependências e tecnologias usadas, alinhando a constituição (`sdd/memory/constitution.md`) do projeto. Também pergunta (opcionalmente) o idioma de interação e o nível de linguagem desejado — `padrão` (jargão técnico) ou `iniciante` (linguagem simplificada, com exemplos concretos) — persistindo a escolha para todos os comandos seguintes.
- **Exemplo de uso:** 
  > `/constitution`

### `/c4-architecture` ou `"desenhar arquitetura"`
- **Quando usar:** Para documentar visualmente a topologia e fluxos do projeto.
- **O que faz:** Desenha diagramas de sistema de níveis 1 e 2 (Contexto e Container) nos padrões C4 Model utilizando Mermaid.
- **Exemplo de uso:** 
  > `/c4-architecture`

### `/doctor` ou `"check-up do projeto"`
- **Quando usar:** Se notar falhas de carregamento, conflito de MCP ou arquivos corrompidos.
- **O que faz:** Verifica a integridade estrutural e a compatibilidade dos arquivos e pastas do Forge-SDD no repositório. Equivalente em chat do `forge doctor` do CLI, incluindo a detecção de deriva de convenção de nomenclatura.
- **Exemplo de uso:** 
  > `/doctor`

### `/archive` ou `"limpar progresso"`
- **Quando usar:** Quando o arquivo `sdd/memory/progress.md` exceder o limite recomendado de 1 KB.
- **O que faz:** Limpa e move as features finalizadas de `progress.md` para o histórico `progress-log.md`, mantendo o progresso leve.
- **Exemplo de uso:** 
  > `/archive`


### `/upgrade-sdd <versao>` ou `"atualizar sdd para vX"`
- **Quando usar:** Quando uma nova versão do framework forge-sdd for lançada.
- **O que faz:** Inicia a rotina do **Migrator** para atualizar a metodologia no projeto para a versão indicada.
- **Exemplo de uso:** 
  > `/upgrade-sdd 1.6.0`
