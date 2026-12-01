# Discovery: 125 Aprovação da spec e guias para leigos

## Pedido do dono (Nathan, 29/11/2026)
1. O nome "Gate 1" não diz nada para quem chega. Trocar por **Aprovação da spec** em toda a estrutura do Forge.
2. O guia do fluxo publicado nesta sessão ficou bom e vai ser usado: falta a etapa do **draft** (quando o PR vira draft, se é automático e como aprovar pelo chat ou pelo terminal).
3. Criar um **guia de configuração** para leigo, com desenhos: o que tem em cada arquivo de configuração, onde fica, as métricas e o ciclo de lições que alimenta os fixes.
4. Entra na linha 5.3.

## O que existe hoje
- "Gate 1" aparece em cerca de 57 arquivos fora das iniciativas antigas: Constituição (`FLX-01`), `sdd/FLOW.md`, skills, rules, templates do scaffold, golden, `LEIA-ME` do pipeline, ADRs, docs e LP.
- O código lê e grava o marcador `Gate 1: aprovado|ajustar|pendente` no `status.md` (`internal/pipeline/gate1_marcador.go` e `goal.go`). O Builder só fatia com esse marcador.
- O draft já existe e é automático: o `/discovery` abre o PR da spec com `gh pr create --draft`; o `/implementar` abre o PR de cada feature em draft. O `[Seguir]` e o `[Continuar]` são respondidos no chat, e o `pr_guard.py` barra `gh pr ready` e `gh pr merge` sem parecer `conforme`.
- Não há guia para leigo do fluxo nem da configuração. `docs/telemetria.md` cobre métricas em texto corrido.

## Em linguagem simples
Hoje a pessoa lê "Gate 1" e não sabe o que aprovar. Com a troca, ela lê "Aprovação da spec" e entende que está aprovando a especificação antes de qualquer código. Os dois guias explicam com desenhos o caminho dos arquivos e onde mora cada configuração.

## Regras de negócio
- **RN-1:** o nome exibido passa a ser **Aprovação da spec**. O ID `FLX-01` não muda.
- **RN-2:** o marcador novo no `status.md` é `Aprovação da spec: aprovada|ajustar|pendente`. O código continua aceitando `Gate 1: ...` (iniciativas antigas e projetos de usuários), sem regravar o que já existe.
- **RN-3:** a Constituição de projetos de usuários não é reescrita (ADR-0028). O template novo já sai com o nome novo.
- **RN-4:** os guias são HTML autocontidos em `docs/`, com a identidade oficial do Forge SDD (`site/src/styles/global.css`), legíveis no celular.
- **RN-5:** nada de texto de produto com o nome antigo, exceto uma linha no `FLOW.md` e na ADR dizendo que "Gate 1" é o nome anterior.

## Escopo
**Dentro:** troca de nome no repositório e nos templates, marcador novo com leitura do legado, mensagens do CLI, ADR-0033, guia do fluxo com a etapa do draft, guia de configuração.
**Fora:** reescrever Constituição ou `status.md` de projetos existentes; mudar o ID `FLX-01`; renomear "Conferência 1 e 2"; iniciativas arquivadas e já concluídas.

## Escopo acrescentado
O dono aprovou o escopo das features abaixo em 29/11/2026 (confirmado ao orquestrador nesta data).
- **feat-125-06:** um documento só, `docs/guia-forge-sdd.html`, com visões separadas por menu (Início, Esteira, Configuração), as duas portas por persona e o ciclo de vida clicável. Os dois guias continuam existindo separados.
- **feat-125-07:** visão "Equipes e escala" no guia consolidado, que explica para leigo o pipeline de três sessões (`forge-sdd up`).

## Riscos
- **Orçamento de contexto (`P-24`, ADR-0032):** o nome novo tem mais bytes; o conjunto de leitura do `/discovery` tem folga pequena. Medir na feat-125-02.
- **Golden:** o `-update` cria `.gitattributes` no golden; apagar antes do commit (lição da 124).
- **Regex do marcador:** aceitar o nome novo sem abrir brecha para lixo virar aprovação (`gate1_marcador_test.go`).

## Decisões para a Aprovação da spec
- **A1:** valor do marcador novo: `aprovada` (concorda com "Aprovação") aceitando também `aprovado`. Proposta: gravar `aprovada`, ler os dois.
- **A2:** branch da iniciativa: a sessão só pode publicar em `claude/pensive-keller-wh9mmk`. Proposta: usar essa branch para a spec no lugar de `feat/125-...`, exceção registrada aqui.
- **A3:** os guias saem com links cruzados e entram no menu da wiki (`docs/wiki.html`).
