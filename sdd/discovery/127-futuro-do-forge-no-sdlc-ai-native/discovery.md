# Discovery: 127 o futuro do forge-sdd no ciclo de vida AI-native

## Pedido do dono (30/11/2026, literal)
> "qual o futuro do forge SDD com o novo modelo SDCL na era da IA?"

Discovery **estratégica**: não pede código. A saída é uma tese, cenários e uma sequência de ADRs e iniciativas candidatas para o dono decidir.

## Clarify
Sinal 2 do `sdd/memory/clarify.md` (mais de uma interpretação): o termo "SDCL" não aparece no repositório nem em fonte primária encontrada. Em vez de parar, a discovery apresenta as leituras com evidência e registra a escolha do dono em `A confirmar` (status.md). A tese abaixo vale para as três leituras, porque elas convergem no mesmo modelo.

## O que é o "modelo SDCL" segundo a pesquisa (busca em 30/11/2026)
Nenhuma fonte define "SDCL" como sigla de um modelo de engenharia de software. As buscas por "SDCL", "Software Development Context Lifecycle" e variações devolveram só o SDLC AI-native. Três leituras plausíveis:

| # | Leitura | Evidência | Plausibilidade |
|---|---|---|---|
| L1 | Inversão de letras de **SDLC**, no sentido do **SDLC AI-native** (ciclo de vida reconstruído em volta de agentes) | Playbook da Anthropic de 21/08/2026 [1]; AI-DLC da AWS, aberto e em 2.0 [2]; survey do A-SDLC (arXiv, 29/04/2026) [3]; SDAD (arXiv, 05/05/2026) [4] | Alta: é o "modelo novo" que todas as fontes de 2026 descrevem |
| L2 | Sigla própria para um ciclo **dirigido por spec** (algo como "Spec-Driven ... Lifecycle"), que junta SDD e ciclo de vida | O SDAD propõe exatamente isso: intenção, spec legível por máquina, síntese por agentes, verificação independente e aprovação humana [4] | Média: o conceito existe, a sigla não |
| L3 | Ciclo **contínuo/fechado** (o "C" de contínuo ou de laço), em que a manutenção gera a próxima intenção | O playbook descreve o ciclo como contínuo, não linear: a anomalia em produção vira um novo `intent.md` [1]; guias de 2026 chamam o laço de agentes de "SDLC contínuo" [5] | Média |

**Resumo do modelo (as três leituras convergem):** código deixou de ser o gargalo; o gargalo passou a ser planejar, revisar, testar e implantar com segurança [1]. Cada estágio termina num **artefato versionado** que o próximo lê (`intent.md` → `spec.md` → `plan.md` → diff e testes → PR → incidente) e a cadeia de commits é a trilha de auditoria [1]. Humanos ficam nos **gates** (dono do produto aprova intenção e spec, engenheiro aprova o plano, code owner aprova o PR, release manager aprova produção) e a IA não aprova o próprio código [1]. Políticas que precisam valer sempre ficam em **hooks determinísticos**; skills são controle consultivo [1]. A engenharia passa de "gerar código" para "execução delegada sob supervisão humana" [3], e a disciplina se desloca para o começo: precisão da spec, gates explícitos e proveniência auditável [4].

## Estado do Spec-Driven Development e dos vizinhos (2026)
| Ferramenta | Estado | O que importa para o forge |
|---|---|---|
| GitHub Spec Kit | MIT, 0.11.3 (19/06/2026), ~115 mil estrelas, ~30 agentes [6] | Mesmo ciclo do forge (constitution → specify → plan → tasks) [7], grátis e multi-agente. Concorrente direto do scaffold |
| AWS Kiro | IDE com modo spec; sucessor do Amazon Q Developer; planos de US$ 0 a 200/mês [6] | Spec dentro do IDE; cobra mais créditos no modo spec [6] |
| AWS AI-DLC | Metodologia aberta (MIT-0), regras para Kiro e Cursor, aprovação humana a cada estágio [2] | Mesmo desenho de gates do forge, distribuído como rules |
| OpenSpec | MIT, 1.4.1, ~56 mil estrelas; ciclo propor, aplicar, arquivar [6] | Proposta de mudança mais leve que a iniciativa do forge |
| BMAD-METHOD | MIT, 6.9.0, ~50 mil estrelas; agentes analista, PM e arquiteto [6] | Mais papéis; curva de aprendizado alta [6] |
| Tessl | Comercial; registro de specs em beta aberto; spec como fonte [6][7] | Aposta no "spec-as-source", que a crítica vê com ceticismo [8] |
| Plataformas dos agentes | Claude Code com plan mode, hooks, revisão de PR por IA e configurações gerenciadas [1] | Comoditizam parte do que o forge faz à mão (ver a 121, estacionada por isso) |

**Crítica que pesa:** Birgitta Böckeler (Thoughtworks, 15/10/2025) aponta fluxo único para todo tamanho (um bug pequeno virou 4 histórias e 16 critérios), muito markdown verboso para revisar, controle ilusório (o agente ignora instruções mesmo com checklists) e o risco de "spec-as-source" juntar a rigidez do MDD com o não determinismo do LLM [8]. O Radar da Thoughtworks registra SDD como técnica em avaliação [9]. Benchmark de 2026 com 50 tickets mostra Kiro e BMAD em 82% e Spec Kit em 80%, amostra pequena [10].

## Problema
O dono precisa decidir para onde levar o forge-sdd agora que o ciclo de vida AI-native virou padrão publicado por fornecedores (Anthropic, AWS) e que o SDD tem concorrentes gratuitos com dezenas de milhares de usuários. Sem uma tese, o produto segue acumulando iniciativas (45 ativas em `forge status --full`, 35 ADRs) que reimplementam o que as plataformas passam a entregar, e corre o risco de virar "mais um scaffold de prompts".

## Para quem
- **Dono do produto (decisor):** precisa de um posicionamento e de uma lista do que manter, mudar e abandonar.
- **Usuário do forge:** dev ou pequeno time que usa um ou mais agentes (Claude, Gemini, Copilot, Codex), em pt-BR, e quer método e aprovação humana sem montar a governança à mão.
- **Agentes:** consomem a Constitution, as rules e o `forge gate`; ganham ou perdem com cada contrato que muda.

## Jornada (hoje e no modelo AI-native)
| Estágio AI-native [1] | Artefato do modelo | No forge hoje | Situação |
|---|---|---|---|
| Plan | `intent.md` | pedido do dono na `discovery.md`, `forge brief` | coberto |
| Design | `spec.md` | `discovery.md` + `criteria.md` com C4, Constitution por ID | coberto, pesado |
| Build | `plan.md` aprovado, guardrails | `plan.md`, fila, Builder em worktree, rules e skills | coberto |
| Test | autoverificação e evals no CI | critérios executáveis, `forge gate --executar-criterios`, `sdd/eval/` | parcial: falta eval da configuração do agente (local primeiro, ver C4) |
| Deploy | revisão de PR por IA, hooks como gate | Reviewer JSON, Camada B, `pr_guard`, aprovação pelo merge do dono (ADR-0035) | coberto até o merge; deploy fora |
| Maintain | anomalia vira novo intent | `/novo-fix` manual | ausente: o ciclo não fecha |

## Onde o forge se encaixa e onde fica obsoleto
**Se encaixa (vantagem que dura):** o forge já é uma implementação concreta do SDLC AI-native nos estágios Plan a Deploy, com três coisas que o playbook recomenda e os concorrentes gratuitos não entregam juntas: (1) **gate determinístico** (`forge gate`, P-01 a P-26) em vez de só prompt; (2) **Constitution com IDs** citados em spec, task e parecer, que é proveniência auditável [4]; (3) **revisão independente** e aprovação humana pelo merge, agnóstica de agente. Some-se pt-BR e multi-agente.

**Fica obsoleto (se nada mudar):** o scaffold de comandos e templates (Spec Kit faz de graça para 30 agentes); a orquestração própria de sessões, tmux e workers, que compete com os agentes em segundo plano das plataformas; a revisão de PR e o "ship", que a plataforma entrega em planos pagos (a 121 já foi estacionada por isso); e o volume de markdown por iniciativa, que cai na crítica de Böckeler [8].

## Cenários
### Manter (núcleo)
- Constitution por ID, rules e `forge gate` determinístico como contrato.
- Artefatos versionados em git por estágio e trilha de auditoria (ADR-0002).
- Revisor independente de quem construiu (ADR-0004) e aprovação humana pelo merge (ADR-0033, ADR-0035).
- Agnosticismo de agente e pt-BR.

### Mudar
- **Posicionamento:** de "time de IA com método" para **camada de governança do SDLC AI-native, agnóstica de agente** (o forge diz o que pode e prova que foi cumprido; quem executa pode ser qualquer runtime).
- **Fluxo proporcional ao tamanho:** fix, feature e iniciativa com orçamentos de spec diferentes e medidos pelo gate (resposta direta a [8]).
- **Skill vira hook onde a regra é "sempre":** inventariar as regras e mover para checagem determinística o que hoje depende do agente obedecer [1].
- **Fechar o ciclo:** sinal de produção, CI ou varredura vira rascunho de fix/intent na fila (estágio Maintain) [1]. O forge lê sinais que já existem (run do CI já disparado, alerta, relatório); não cria workflow novo para coletar.
- **Evals da configuração do agente, local primeiro:** mudança em rules, skills, CLAUDE.md e templates roda o `sdd/eval/` na máquina, pelo `scripts/ci-local.sh` (que grava o selo) ou por um comando `forge` [1]. No GitHub Actions, no máximo uma vez por PR, no `ready_for_review` do `ci.yml`, ou por agendamento ou disparo manual com teto explícito; nunca por push, commit ou job do pipeline (fix-106-10, ADR-0022).
- **Execução delegável:** o forge orquestra pelo contrato (fila, gate, parecer) e aceita runtimes nativos em segundo plano como executores.
- **Vocabulário:** alinhar nomes ao mercado (intent, spec, plan) na documentação e na LP, mantendo os arquivos.

### Abandonar (ou rebaixar a opcional)
- Sessões físicas e tmux como centro do produto (já é opção pela ADR-0026; o próximo passo é deixar de investir nelas).
- Reimplementar o que a plataforma entrega (revisão de PR por IA, ship, approvals) quando o projeto tem acesso a ela; o forge consome o resultado e mantém o gate.
- Iniciativas antigas sem dono ativo (66 a 99 seguem "ativas").

## Regras de negócio
- **RN-1:** nenhum cenário remove a aprovação humana da spec e do merge na principal (`FLX-01`, ADR-0035).
- **RN-2:** o núcleo não pode depender de um agente ou plataforma específica (`ARQ-04`, decisão da 109).
- **RN-3:** toda mudança de contrato vira ADR antes do código (`GOV-01`, `FLX-05`).
- **RN-4:** o que a plataforma já entrega não é reimplementado; o forge integra e confere.
- **RN-5:** cada iniciativa candidata declara qual estágio do ciclo AI-native ela cobre e como mede o resultado.
- **RN-6:** nenhuma candidata cria disparo de GitHub Actions por `push` ou `pull_request: synchronize`; o que roda no CI roda antes no `scripts/ci-local.sh` e sobe no máximo uma vez por PR, no `ready_for_review` (fix-106-10, ADR-0022).

## Escopo
**Dentro:** tese, leituras do termo, comparação com vizinhos, cenários, ADRs e iniciativas candidatas, riscos.
**Fora:** código, mudança em qualquer fila ou iniciativa existente (inclusive a 97), decisão de preço, release, alteração da Constitution (só proposta, via ADR futura).

## Riscos
| Risco | Efeito | Mitigação |
|---|---|---|
| "SDCL" ser outra coisa (sigla interna, curso, artigo não indexado) | Tese responde à pergunta errada | `A confirmar` no status; a tese cobre L1 a L3 |
| Plataformas absorverem o gate (hooks gerenciados, approvals) | O diferencial encolhe | Apostar no que é agnóstico e em pt-BR; integrar em vez de competir |
| Spec Kit ganhar Constitution com checagem | Concorrente grátis cobre o núcleo | Interoperar (ler e gerar o formato dele) em vez de disputar scaffold |
| Peso do próprio forge (45 iniciativas, specs longas) | Afasta o usuário que o produto quer | Poda e orçamento de spec medidos |
| Quota de minutos e requests do GitHub Actions estourar com evals (C4) ou sinais (C5) disparando várias vezes no dia | CI bloqueado ou cobrado; PRs param de passar | Local primeiro com selo do `ci-local.sh` (evita rodada repetida); Actions só no `ready_for_review` ou `workflow_dispatch`/`schedule` com orçamento diário explícito; `concurrency` com `cancel-in-progress`; filtro por caminhos alterados (`paths`); cache de dependências |
| Fontes de mercado de terceiros com números divergentes [6][10] | Decisão sobre dado frágil | Usar só como sinal; preferir fontes primárias [1][2][7] |

## Fontes
1. Anthropic, "The AI-native SDLC playbook", 21/08/2026: https://claude.com/resources/articles/the-ai-native-sdlc-playbook
2. AWS Labs, AI-DLC Workflows (MIT-0): https://github.com/awslabs/aidlc-workflows e https://aws.amazon.com/blogs/devops/open-sourcing-adaptive-workflows-for-ai-driven-development-life-cycle-ai-dlc
3. H. Bhati, "Agentic AI in the Software Development Lifecycle", arXiv 2604.26275, 29/04/2026: https://arxiv.org/abs/2604.26275
4. V. H. Nguyen e T. Nguyen, "SDAD: Spec-Driven Agentic Development for the AI-Native SDLC", arXiv 2608.20341, 05/05/2026: https://arxiv.org/abs/2608.20341
5. Augment Code, "Agent-run development loop": https://www.augmentcode.com/guides/agent-run-development-loop
6. SSOJet, "7 Spec-Driven Development Tools", 24/06/2026: https://ssojet.com/blog/best-spec-driven-development-tools (republicado em https://securityboulevard.com/2026/06/7-spec-driven-development-tools-spec-kit-kiro-openspec-tessl-more/)
7. B. Böckeler, "Understanding Spec-Driven-Development: Kiro, spec-kit, and Tessl", martinfowler.com, 15/10/2025: https://www.martinfowler.com/articles/exploring-gen-ai/sdd-3-tools.html
8. Mesma fonte [7], seções de crítica e conclusão.
9. Thoughtworks Technology Radar, "Spec-driven development": https://www.thoughtworks.com/radar/techniques/spec-driven-development
10. Uvik, "Spec-Driven Development Benchmark 2026": https://uvik.net/blog/spec-driven-development-benchmark/
