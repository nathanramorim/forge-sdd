# ADR-0035: Esteira fluida com branch de integração e merge no fim

- **Data:** 2026-11-29
- **Status:** `aceito` (aprovado pelo dono em 29/11/2026, Aprovação da spec da iniciativa 126; texto emendado em 29/11/2026 após a Conferência 1)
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
- **D-1** Com [Seguir], a spec volta à principal (D-8) e nasce `feat/<id>-<nome>-integracao` a partir dela.
- **D-2** Branches de feature nascem da integração; o PR de cada uma tem a integração como base e entra nela com parecer `conforme` do HEAD e checagem local verde. Sem `[Continuar]`.
- **D-3** O atestado `local` para esses PRs é o parecer com `head_sha`; a aprovação humana fica no PR final.
- **D-4** No fim, o Forge traz a principal para a integração por merge, confere que todo commit aprovado está nela e abre o PR final em draft. O Reviewer revisa o HEAD final; o PR só sai do draft com parecer `conforme` desse HEAD e checagem local verde. Commit novo invalida o parecer; violação gera correção dentro do teto. Só então o CI roda e o dono é avisado. Nenhum agente ou comando mescla esse PR.
- **D-5** `pr_guard.py` passa a aceitar merge com base na integração da própria iniciativa nessas condições e continua recusando qualquer outra base fora da principal; em `no-fim` recusa merge na principal feito por agente, salvo o PR de spec de D-8.
- **D-6** O dono é chamado só no teto de tentativas, em mudança fora do escopo aprovado ou quando falta informação que só ele tem; conflito de merge e permissão negada entram no terceiro caso.
- **D-7** WIP humano conta spec sem resposta, parada aberta e PR final sem merge.
- **D-8** (vale com ou sem `no-fim`) Depois do [Seguir], quem grava o marcador e mescla a spec é o comando `forge pipeline responder`, nunca o orquestrador editando arquivo. Marcador, commit só do `status.md` e push acontecem na cópia de trabalho da spec (worktree da Discovery, sob a trava de escritor), e só com a Conferência 1 válida para o HEAD anterior ao marcador; a mescla é pelo adaptador de VCS. Com VCS `nenhum`, a mescla é na cópia principal, apenas se limpa, na branch principal e com a trava livre; senão o dono é chamado. É a única exceção à recusa de mesclar na principal e vale só para **PR de spec**: branch `<prefixo>/<id>-<nome>`, base principal e todo arquivo do diff (origem e destino de renomeação) regular e em `sdd/discovery/<id>-<nome>/**` (`.md`, `.mmd`, `.png`, `.json`), `sdd/spec/adr/*.md` ou `sdd/.metrics/session-*.json`. Teste negativo: `TestMergeDeSpecRecusaArquivoForaDaDocumentacao`.
- **Relação:** substitui em parte, só em `no-fim`, a ADR-0022 e a 0023 (base do PR de feature, `[Continuar]`, CI por feature). Não substitui a 0033.

## Texto proposto para a Constituição (aplicado na feat-126-12, `GOV-01`)
- **`FLX-02`:** trocar "e a construção em uma branch por feature a partir da principal (Regra 15)." por "e a construção em uma branch por feature a partir da principal ou, em `no-fim`, da integração (Regra 15)."
- **Regra 15:** trocar a frase atual "aberta pelo Builder a partir da principal," por "aberta pelo Builder a partir da principal (em `no-fim`, a partir da `-integracao`, que só vai à principal por PR mesclado pelo humano),"
- **Orçamento:** a Constituição do forge-sdd passa de 9206 para 9334 bytes (limite 10240).
- **Template** (a Regra 15 dele tem outro texto): acrescentar ao fim dela " Em `no-fim`, exceção: uma branch por feature a partir de `-integracao`, que o humano mescla na principal." (108 bytes; 9885 para 9993). Constituição de projeto existente não é reescrita (ADR-0028).

## Consequências
- **Positivas:** um ponto de decisão antes e um depois; menos execuções de CI; dependências não esperam o humano.
- **Negativas / Trade-offs:** o humano vê o código mais tarde; PR final maior; erro numa feature pode contaminar as dependentes; binários antigos recusam o valor `no-fim`; o CI externo só roda no PR final.
- **Ações de acompanhamento:** aplicar Constituição e `.agents/rules/sdd-modos-de-projeto.md` no PR da feat-126-12, citando esta ADR; teste de ponta a ponta; documentar a versão mínima `5.4.0-beta` antes de gravar o valor (binário antigo não tem como ser avisado).
