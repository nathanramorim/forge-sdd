# ADR-0033: Aprovação da spec no lugar de "Gate 1"

- **Data:** 2026-11-29
- **Status:** `aceito` (aprovado pelo dono em 29/11/2026, iniciativa 125)
- **Substituída em parte por:** ADR-0035 (a resposta `[Seguir]`/`[Ajustar]`; o nome do portão permanece); vale com o merge do PR #316.
- **Regras afetadas (IDs da constitution):** `FLX-01` (só o texto; o ID não muda), `FLX-05`, `GOV-01`
- **Autor / Responsável:** Discovery (iniciativa 125), dono do projeto

## Contexto

O portão humano que libera a construção se chamava "Gate 1". O nome não diz o que está sendo aprovado e confunde quem chega ao Forge. O fluxo em si (ADR-0022: PR da spec em draft, `[Seguir]` ou `[Ajustar]`, volta à principal) funciona e não muda.

## Decisão

1. O portão passa a se chamar **Aprovação da spec** em todo texto de produto: Constituição, `FLOW.md`, skills, rules, templates, mensagens do CLI, docs e LP. "Gate 1" fica registrado só como nome anterior.
2. O marcador gravado no `status.md` passa a ser `Aprovação da spec: aprovada|ajustar|pendente`.
3. O código continua lendo o marcador antigo `Gate 1: aprovado|ajustar|pendente` e aceita `aprovado` como sinônimo de `aprovada`. Nada é regravado em iniciativas existentes.
4. A Constituição de projetos de usuários não é reescrita (ADR-0028); o template novo já sai com o nome novo.

## Consequências

- Quem lê a esteira entende o que aprova sem glossário.
- Projetos e iniciativas antigas seguem funcionando sem migração.
- O texto fica alguns bytes maior; o `P-24` confere o orçamento (ADR-0032).
