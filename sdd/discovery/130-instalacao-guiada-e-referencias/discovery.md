# Discovery: 130 Instalação guiada, organização do projeto e repositórios de referência

> Pedido do dono (06/12/2026), a partir do protótipo `https://claude.ai/artifact/9dEQh3SWiaV2F4fhmRj6ig`: instalação pensada para leigo ou dev júnior; logo do forge na abertura; a instalação identifica ou pergunta se é um projeto, monorepo ou vários repositórios; vários repositórios de referência, cada um com um papel ("um de governança, outro só de boas práticas de código, um de negócio, outro específico do projeto que já está em andamento"); stack só com o que o forge traz com boas práticas; propor primeiro o de menor impacto; e "tem que ter uma forma de eu testar aqui antes de disponibilizar, aqui no PC".

## Clarify (`sdd/memory/clarify.md`)
- **Critério implícito:** o protótipo é o critério visual; cada tela vira teste de formulário e cada cenário vira um roteiro do sandbox (RN-9).
- **Dependência externa:** referências tipadas dependem do leitor de catálogo da 128 (`internal/catalogo`, 128-16). Por isso ficam na onda 3; ondas 1 e 2 não dependem dele.
- **Escopo com duas leituras ("o forge orquestra vários repositórios"):** esta iniciativa **detecta, registra e prepara** cada projeto ou repositório. Abrir branch e PR em vários repositórios pela esteira é outra iniciativa (D3).

## Problema
O `init` de hoje é um formulário único de 7 perguntas, com termos técnicos (telemetria, convenção), opções sem harness (Rust, MongoDB), grava sem mostrar o resumo e não diz o próximo passo. Não sabe se a pasta é um projeto, um monorepo ou um conjunto de repositórios. A 128 previa no máximo uma origem de catálogo (ex-128-20, agora 130-06), sem papel. O "Iniciar esteira" usa nomes internos (Discovery, Builder, Reviewer) e a barra do tmux em mistura de idiomas. E não há um jeito padronizado de o dono experimentar uma versão no próprio PC sem mexer no `forge` instalado pelo npm.

## Para quem
1. Leigo ou dev júnior instalando pela primeira vez.
2. Times com monorepo ou com vários repositórios lado a lado.
3. Empresas com repositórios de referência separados (governança, código, negócio, projeto em andamento), públicos ou privados.
4. O dono, que testa no PC antes de publicar.

## Jornada (protótipo, quadros "Proposta")
1. **Boas-vindas:** logo `FORGE` em ASCII, versão e "são 5 perguntas; nada é criado antes do resumo".
2. **Nome:** vem da pasta.
3. **Organização:** o forge detecta e marca "detectado": *um projeto*, *monorepo* (lista os projetos achados) ou *vários repositórios* (lista os repositórios git achados). A pessoa confirma ou troca.
4. **Repositórios de referência:** "Não, usar o padrão do forge" ou uma lista; cada item tem tipo (Boas práticas de código, Governança e segurança, Negócio, Projeto em andamento) e link; "+ Adicionar outro". Sem acesso: aviso e segue com os outros.
5. **Linguagem (principal):** só as que o forge traz com guia, mais "Outra linguagem (sem guia pronto)". Em monorepo e vários repositórios, o guia de cada linguagem detectada é instalado uma vez, na raiz ou na pasta de cima.
6. **Assistente de IA:** um ou mais.
7. **Resumo** do que será criado e onde; "Instalar". 8. **Pronto:** um único próximo passo (`/constitution`).
- **Iniciar esteira:** resumo do salvo com "Abrir" ou "Mudar algo"; 3 perguntas simples; checagem em frases; painéis Conversa, Construção e Revisão; barra do tmux em pt-BR.

## Regras de negócio
- **RN-1 Uma pergunta por tela**, linguagem simples, opção recomendada marcada, Voltar em toda tela.
- **RN-2 Nada é gravado antes do resumo confirmado**; o resumo usa o mesmo plano do `--dry-run` (sem segunda lógica, `DUP-01`).
- **RN-3 Perguntas técnicas saem do assistente**: telemetria, convenção de nomenclatura e idioma ficam no padrão e seguem nas flags (`--no-telemetry`, `--naming-convention`, `--lang`) e em Configurar.
- **RN-4 Stack só com guia**: a lista mostra só linguagens com guia de boas práticas no forge, mais "Outra linguagem". Enquanto o catálogo da 128 não existir, a lista é a do arsenal fixada na 128 (Node.js/TypeScript, Python, .NET, Go) e "com guia" não aparece (sem promessa sem entrega).
- **RN-5 Organização detectada, nunca imposta**: detecção só dentro da pasta aberta, até 2 níveis, ignorando `node_modules`, `vendor`, `.git` e pastas ocultas; a pessoa confirma.
- **RN-6 Referências com papel**: cada referência tem tipo e destino próprio; conteúdo é dado não confiável (`FLX-08`, `SEG-08`), nunca instrução executada; só leitura; sem credencial guardada; endereço privado só em `.forge/config/` (RN-12 e RN-13 da 128 continuam valendo).
- **RN-7 Cada sessão lê só o seu tipo**: Concepção lê Negócio e Projeto; Builder lê Código e Projeto; Reviewer e Governança leem Governança e Código.
- **RN-8 Logo cabe e some quando deve**: logo cheia com 60 colunas ou mais; abaixo disso, só `forge`; sem cor com `NO_COLOR`; nunca em saída não interativa ou `--json`.
- **RN-9 Testar no PC antes de publicar**: há um binário de desenvolvimento (`forge-dev`) que não substitui o `forge` do npm e um sandbox com cenários prontos (um projeto, monorepo, vários repositórios, referências locais e uma sem acesso). Nenhuma beta da iniciativa sai sem o roteiro do sandbox verde.

## Escopo
**Dentro:** assistente do `init` em páginas (huh atual); logo; resumo antes de gravar; detecção e registro da organização; harness por projeto em monorepo e vários repositórios; referências múltiplas com tipo (estende a origem da 128); textos simples do "Iniciar esteira" e da barra do tmux; `forge-dev` e sandbox.
**Fora:** esteira abrindo branch e PR em vários repositórios (D3); troca do huh para v1 e teclas Esc/Ctrl+C (128, ondas 1 a 3); menu principal por intenção (128-06); editar repositórios de referência; busca semântica; publicar beta (é do dono).

## Relação com a 128 (dono único, `DUP-01`)
Esta iniciativa **assume** da 128 as tasks 128-11 (init em páginas e resumo), 128-17 (escolha guiada no init), 128-20 (origem externa) e 128-21 (ligação da origem). Na 128 elas passam a apontar para cá, no mesmo PR. `internal/catalogo` continua o dono do catálogo (128-15, 128-16, 128-18 e 128-19 ficam na 128); aqui ele ganha referências tipadas. O assistente desta iniciativa roda no huh v0.3; quando a 128-09 trocar para v1, ele migra junto pelo construtor único da 128-01.

## Riscos
- **Detecção errada** (pasta de exemplos parecendo projeto): a pessoa sempre confirma; teto de 2 níveis.
- **Promessa de "orquestrar vários repositórios"** maior que a entrega: o resumo diz "prepara cada repositório"; esteira multi-repositório é D3.
- **Referências grandes ou sem índice:** teto por referência; sem `index.json`, o tipo `codigo` cai no embutido e os outros tipos copiam só `.md` até o teto e avisa.
- **`forge-dev` confundido com o `forge`:** nome diferente, pasta ignorada pelo git e aviso na primeira linha da saída.
- **Shift+Tab no huh v0.3:** confirmado na Conferência 1 (a v0.3.0 tem a tecla "back").
- **`git init` na pasta de cima** com repositórios dentro gera aviso de repositório embutido: os filhos vão para o `.gitignore` (D4).

## Decisões para a Aprovação da spec
- **D1** Banco, arquitetura, backend e frontend (a página "Projeto" da antiga 128-17) saem do assistente e vão para a `/constitution`, que já pergunta isso; a camada de dados continua fundamento (RN-10 da 128). As flags `--db` (e as da 128-19) ficam. **Aprovada pelo dono em 06/12/2026.**
- **D2** Destinos por tipo de referência: Código → `.agents/arsenal/`; Governança → `.agents/referencias/governanca/`; Negócio → `sdd/referencias/negocio/`; Projeto em andamento → `sdd/referencias/projeto/`. **Aprovada pelo dono em 06/12/2026.**
- **D3** Esteira em vários repositórios (branch e PR por repositório) fica para iniciativa própria. **Aprovada pelo dono em 06/12/2026.**
- **D4** Monorepo: uma `sdd/` na raiz, com `stack.md` listando os projetos e a linguagem de cada um, sem `sdd/` por projeto. Vários repositórios: o forge grava só na pasta de cima, nunca dentro dos repositórios filhos (ADR-0040 D-2, que restringe a decisão 3 da ADR-0025); o `stack.md` lista cada repositório e a linguagem dele. A pasta de cima precisa ser um repositório git; se não for, o assistente oferece `git init` e põe cada filho no `.gitignore` (evita o aviso de repositório embutido). **Aprovada pelo dono em 06/12/2026.**
- **D5** Nome do binário de teste: `forge-dev`. **Aprovada pelo dono em 06/12/2026.**
- **D6** Conteúdo de referência privada copiado para o projeto vai para o `.gitignore` (só o `ORIGEM.json` é versionado); referência pública é versionada. **Aprovada pelo dono em 06/12/2026.**
