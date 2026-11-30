# ADR-0035: Esteira fluida com branch de integração e merge no fim

- **Data:** 2026-11-29
- **Status:** `aceito` (aprovado pelo dono em 29/11/2026, Aprovação da spec da iniciativa 126)
- **Regras afetadas (IDs da constitution):** `FLX-02` e Regra 15 (texto muda no PR de implementação), `FLX-01` (não muda), `FLX-06`, `FLX-05`, `GOV-01`
- **Autor / Responsável:** Discovery (iniciativa 126), dono do projeto

## Contexto
O dono quer que, depois da Aprovação da spec, a esteira siga sem confirmações e que o merge na principal seja dele, de uma vez, no fim. Hoje cada PR de feature tem a principal como base, a feature dependente espera a predecessora ser mesclada e há `[Continuar]` por onda (ADR-0022, 0023). Empilhar PRs já fez um arquivo sumir da principal por squash (fix-106-24d).

## Opções Consideradas
1. **Branch de integração por iniciativa e um PR final:** um merge para o dono; dependências andam; exige permitir base fora da principal sob condição.
2. **PRs empilhados para a principal, mesclados em ordem no fim:** mantém a base; vários merges, sem squash, e repete o risco do fix-106-24d.
3. **Dono mescla a cada onda:** nada muda no Git; não atende ao pedido.
4. **Ligar o modo `sem-humano`:** já existe, mas aprova a spec sozinho e volta a cada sessão; contraria o `FLX-01` pedido.

## Decisão
Opção 1, ligada só quando a Constituição da branch base tem `Modo de revisão humana = no-fim` (valor novo) **e** `Início automático do Builder = local`. Nenhum campo novo. Sem os dois, nada muda.
- **D-1** Com [Seguir], a spec volta à principal como hoje e nasce `feat/<id>-<nome>-integracao` a partir dela.
- **D-2** Branches de feature nascem da integração; o PR de cada uma tem a integração como base e entra nela com parecer `conforme` do HEAD e checagem local verde. Sem `[Continuar]`.
- **D-3** O atestado `local` para esses PRs é o parecer com `head_sha`; a aprovação humana fica no PR final.
- **D-4** No fim, o Forge traz a principal para a integração por merge, confere que todo commit aprovado está nela, abre o PR final, libera o CI e avisa o dono. Nenhum agente ou comando mescla esse PR.
- **D-5** `pr_guard.py` passa a aceitar merge com base na integração da própria iniciativa nessas condições e continua recusando qualquer outra base fora da principal; em `no-fim` recusa merge na principal feito por agente.
- **D-6** O dono é chamado só no teto de tentativas, em mudança fora do escopo aprovado ou quando falta informação que só ele tem; conflito de merge e permissão negada entram no terceiro caso.
- **D-7** WIP humano conta spec sem resposta, parada aberta e PR final sem merge.
- **Texto proposto para a Regra 15** (acréscimo): "Na esteira fluida (`Modo de revisão humana = no-fim`), as branches de feature nascem da branch de integração da iniciativa e voltam para ela; só a integração vai para a principal, por PR mesclado pelo humano."
- **Relação:** substitui em parte, só em `no-fim`, a ADR-0022 e a 0023 (base do PR de feature, `[Continuar]`, CI por feature). Não substitui a 0033.

## Consequências
- **Positivas:** um ponto de decisão antes e um depois; menos execuções de CI; dependências não esperam o humano.
- **Negativas / Trade-offs:** o humano vê o código mais tarde; PR final maior; erro numa feature pode contaminar as dependentes; binários antigos recusam o valor `no-fim`; o CI externo só roda no PR final.
- **Ações de acompanhamento:** aplicar Constituição e `.agents/rules/sdd-modos-de-projeto.md` no mesmo PR desta ADR aceita; teste de ponta a ponta; `forge doctor` avisa sobre o valor em binário que não o conhece.
