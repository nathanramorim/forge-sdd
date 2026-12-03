# Plano: 127 futuro do forge-sdd no ciclo de vida AI-native

Plano estratégico: cada item é uma **ADR candidata** ou uma **iniciativa candidata** (nova discovery, com ID próprio quando o dono aprovar). Nada aqui entra na fila do Builder. Ordem de baixo para cima: primeiro a decisão de posicionamento, depois a poda, depois o que muda o produto.

## Onda 1: decidir (sem código)
| # | Item | Tipo | Estágio AI-native | Depende de | Como medir | Rules/IDs |
|---|---|---|---|---|---|---|
| A1 | **ADR-0036 candidata: forge como camada de governança agnóstica de agente.** Define núcleo (Constitution, gate, artefatos, revisor independente, aprovação pelo merge) e o que se delega a executores e plataformas (RN-2, RN-4) | ADR | todos | dono confirma a leitura de "SDCL" | ADR aceita; README e LP citam o novo posicionamento | `GOV-01`, `FLX-05`, `ARQ-04` |
| A2 | **Poda das iniciativas ativas.** Classificar as 45 ativas em continuar, estacionar ou arquivar à luz da A1 (66 a 99 primeiro; 107, 115, 126 reavaliadas contra a execução delegável). A 97 fica fora até os builders terminarem | iniciativa (`/archive` em lote) | n/a | A1 | ativas caem para um número que o dono definir; nenhuma apaga histórico | `FLX-01`, `COD-04` |
| A3 | **Mapa forge ↔ ciclo AI-native e vocabulário.** Página de documentação com a tabela de estágios da discovery e os nomes de mercado (intent, spec, plan) | iniciativa pequena (docs) | Plan, Design | A1 | página publicada; `forge brief` cita o estágio | `COD-05` |

## Onda 2: mudar o produto (cada item vira discovery própria)
| # | Item | Tipo | Estágio AI-native | Depende de | Como medir | Rules/IDs |
|---|---|---|---|---|---|---|
| C1 | **Execução delegável.** Contrato para aceitar runtimes nativos em segundo plano como executores da task, com o mesmo gate e parecer; sessões físicas e tmux viram adaptadores opcionais | ADR + iniciativa | Build | A1, A2 | uma task concluída por executor externo passa no `forge gate` sem passo manual | `ARQ-04`, `ARQ-06`, `FLX-01` |
| C2 | **Fluxo proporcional e orçamento de spec.** Limite de tamanho por tipo (fix, feature, iniciativa) checado pelo gate; resposta à crítica de fluxo único e markdown verboso | iniciativa | Design | A1 | gate reprova spec acima do orçamento; tamanho médio de `criteria.md` cai | `ARQ-11`, `FLX-01` |
| C3 | **Regras "sempre" como hooks.** Inventário das regras da Constitution que hoje dependem do agente obedecer e migração das críticas para checagem determinística (gate ou hook) | iniciativa | Build, Deploy | A1 | percentual de IDs com checagem determinística sobe; lista publicada | `GOV-01`, `FLX-08` |
| C4 | **Evals da configuração do agente, local primeiro.** Rodar `sdd/eval/` quando rules, skills, templates ou CLAUDE.md mudarem, pelo `scripts/ci-local.sh` (selo) ou por comando `forge`. No Actions, só como passo do `ci.yml` existente (`ready_for_review`, uma vez por PR) com filtro por caminhos, ou `schedule`/`workflow_dispatch` com teto diário; nunca `push` nem `synchronize` (RN-6, fix-106-10, ADR-0022) | iniciativa | Test | A1 | `ci-local.sh` reprova mudança de configuração que quebra eval; nenhum workflow com `push`/`synchronize` novo; no máximo 1 run de eval por PR | `TST-01`, `COD-02`, `FLX-01` |
| C5 | **Fechar o ciclo (Maintain).** Sinal de CI, produção ou varredura vira rascunho de `/novo-fix` na fila, sempre aguardando aprovação; integração via módulo externo (109). Lê runs e alertas que já existem (via `gh` ou relatório local); não cria workflow novo nem dispara Actions por sinal (RN-6) | ADR + iniciativa | Maintain | A1, 109 | um alerta de teste gera um fix em rascunho com evidência | `FLX-01`, `SEG-01` |
| C6 | **Interoperar com Spec Kit, OpenSpec e AGENTS.md.** Ler e gerar o formato dos vizinhos, para o forge ser a camada de governança mesmo em projetos que já usam outro scaffold | iniciativa | Design | A1 | importar um projeto Spec Kit gera iniciativa válida no gate | `DUP-01`, `ARQ-04` |

## Paralelismo
- A2 e A3 podem correr juntas depois da A1.
- Na onda 2, C2, C3 e C4 são independentes; C1 depende da poda (A2) para não duplicar a 107, 115 e 126; C5 depende da 109; C6 pode esperar.

## Fora do plano
Preço, release, mudança direta na Constitution (só via ADR), qualquer item da 97.
