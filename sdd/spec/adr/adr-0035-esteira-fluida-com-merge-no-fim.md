# ADR-0035: Esteira fluida com branch de integração e merge no fim

- **Data:** 2026-11-29
- **Status:** `aceito` (aprovado pelo dono em 29/11/2026, Aprovação da spec da iniciativa 126; texto emendado em 29/11/2026; vale com o merge do PR #316 pelo dono)
- **Regras afetadas (IDs da constitution):** `FLX-01`, `FLX-02` e Regra 15 (textos mudam no PR de implementação), `FLX-06`, `FLX-05`, `GOV-01`
- **Autor / Responsável:** Discovery (iniciativa 126), dono do projeto

## Contexto
O dono quer que, depois da Aprovação da spec, a esteira siga sem confirmações e que o merge na principal seja dele, de uma vez, no fim. Hoje cada PR de feature tem a principal como base, a feature dependente espera a predecessora ser mesclada e há `[Continuar]` por onda (ADR-0022, 0023). Empilhar PRs já fez um arquivo sumir da principal por squash (fix-106-24d).

## Opções Consideradas
1. **Branch de integração por iniciativa e um PR final:** um merge para o dono; dependências andam; exige permitir base fora da principal sob condição.
2. **PRs empilhados para a principal, mesclados em ordem no fim:** mantém a base; vários merges, sem squash, e repete o risco do fix-106-24d.
3. **Dono mescla a cada onda:** nada muda no Git; não atende ao pedido.
4. **Ligar o modo `sem-humano`:** já existe, mas aprova a spec sozinho e volta a cada sessão; contraria o `FLX-01` pedido.

## Decisão
Opção 1, ligada só quando a Constituição da branch base tem `Modo de revisão humana = no-fim` (valor novo) **e** `Início automático do Builder = local`. Nenhum campo novo. Sem os dois, não há avanço automático (**confirmar no merge**). D-8 e D-9 valem sempre.
- **D-1** Com a spec aprovada na principal (D-8), nasce `feat/<id>-<nome>-integracao` a partir dela.
- **D-2** Branches de feature nascem da integração; o PR de cada uma tem a integração como base e entra nela com parecer `conforme` do HEAD e checagem local verde. A junção é por commit de merge (`--merge --match-head-commit`; local `--no-ff`), sem squash nem rebase, para o `head_sha` aprovado ser ancestral da integração. Sem `[Continuar]`.
- **D-3** O atestado `local` para esses PRs é o parecer com `head_sha`; a aprovação humana fica no PR final.
- **D-4** No fim, o Forge traz a principal para a integração por merge, confere que todo commit aprovado está nela e abre o PR final em draft. O Reviewer revisa o HEAD final; o PR só sai do draft com parecer `conforme` desse HEAD e checagem local verde. Commit novo invalida o parecer; violação gera correção dentro do teto. Só então o CI roda e o dono é avisado. Nenhum agente ou comando mescla esse PR.
- **D-5** `pr_guard.py` recusa, fora da exceção de D-10, todo merge de agente na principal (`gh pr merge`, com ou sem número; `az repos pr update --status completed`) e também `git push` para ela e `git merge` com ela em uso, salvo `--ff-only` da própria ref remota; base ilegível recusa (**confirmar no merge** o alcance). Passa a aceitar merge com base na integração da própria iniciativa nas condições de D-2; qualquer outra base continua recusada.
- **D-6** O dono é chamado só no teto de tentativas, em mudança fora do escopo aprovado ou quando falta informação que só ele tem; conflito de merge e permissão negada entram no terceiro caso.
- **D-7** WIP humano conta PR de spec ou fix aguardando merge, parada aberta e PR final sem merge.
- **D-8 Aprovação é o merge do dono.** O PR da spec e o de todo fix ficam em draft; o agente faz a Conferência 1 em draft; o dono lê, marca pronto e mescla, inclusive em lote. Fora de D-10, Forge e agente não mesclam na principal em caso nenhum, incluindo release, hotfix e o fluxo em que o Reviewer libera o PR. Com VCS `nenhum`, o dono faz o merge local. O PR traz a linha `Aprovação da spec: aprovada (vale com o merge deste PR pelo dono)` (spec: `status.md`; fix: o próprio arquivo), que só vale lida da principal (**confirmar no merge** o lugar da linha). O Builder começa com ela lá. Limite: agente com a conta do dono aparece como o dono, e o hook falha aberto (ADR-0027) e não vê outros caminhos; recomenda-se conta separada e revisão obrigatória na principal.
- **D-9 Escopo.** Discovery, criteria, plan e todo fix pedem aprovação antes da fila; feature do split dentro do aprovado vai direto. Pedem de novo: task fora do `plan.md`; comando, flag ou configuração nova; dependência nova; critério alterado; Constituição ou ADR não prevista. Fix surgido na construção segura só a task afetada e as dependentes. Correção dentro do critério aprovado é retrabalho (**confirmar no merge**).
- **D-10 Exceção `sem-humano`.** Explícita e desligada por padrão: exige `Modo de revisão humana = sem-humano` lido da principal (**confirmar no merge** essa exigência), o aviso de riscos aceito e registrado na sessão e a Conferência 1 `conforme` do HEAD. Mantém o comportamento atual de marcar pronto e mesclar a spec sozinho, e nada além disso: o PR precisa ser só de documentação da spec (`sdd/discovery/<id>-<nome>/**` sem `fixes/`, `sdd/spec/adr/*.md`, `sdd/.metrics/session-*.json`). Fix, código, release, hotfix e PR final ficam com o dono. Com VCS `nenhum` o Forge só informa, como hoje.
- **Relação:** substitui em parte a ADR-0022 e a 0023 (quem mescla spec e fix; e, só em `no-fim`, base do PR de feature, `[Continuar]` e CI por feature), a ADR-0033 (a resposta [Seguir]/[Ajustar]; o nome do portão fica) e a RN-25 da 106 (merge local pelo Forge). O modo `sem-humano` da 106 permanece, restrito na principal à spec.

## Texto proposto para a Constituição (`GOV-01`)
A feat-126-19 aplica o `FLX-01` e a feat-126-12 o restante; cada uma registra a aplicação nesta ADR no mesmo PR.
- **`FLX-01`** (confirmar no merge): trocar "(Aprovação da spec: [Seguir]/[Ajustar])" por "(Aprovação da spec e de cada fix: o dono mescla o PR na principal; exceção: a spec no modo `sem-humano`)" e "mudança de escopo revalida a Spec." por "ampliação de escopo volta à aprovação."
- **`FLX-01` no template:** trocar "nenhuma implementação inicia sem Spec revisada;" por "nenhuma implementação inicia sem Spec ou fix aprovado pelo dono no merge do PR (exceção: a spec em `sem-humano`);"
- **`FLX-02`:** trocar "e a construção em uma branch por feature a partir da principal (Regra 15)." por "e a construção em uma branch por feature a partir da principal ou, em `no-fim`, da integração (Regra 15)."
- **Regra 15:** trocar a frase atual "aberta pelo Builder a partir da principal," por "aberta pelo Builder a partir da principal (em `no-fim`, a partir da `-integracao`, que só vai à principal por PR mesclado pelo humano),"
- **Orçamento** (limite 10240): a Constituição do forge-sdd vai de 9206 para 9336 (`SEG-02`, ADR-0034), 9411 (`FLX-01`) e 9539 (`FLX-02` e Regra 15).
- **Template** (a Regra 15 dele tem outro texto): acrescentar ao fim dela " Em `no-fim`, exceção: uma branch por feature a partir de `-integracao`, que o humano mescla na principal." (108 bytes; com o `FLX-01`, de 9885 para 10061). Constituição de projeto existente não é reescrita (ADR-0028).

## Consequências
- **Positivas:** um ponto de decisão antes e um depois; menos execuções de CI; dependências não esperam o humano.
- **Negativas / Trade-offs:** o humano vê o código mais tarde; PR final maior; erro numa feature pode contaminar as dependentes; binários antigos recusam o valor `no-fim`; o CI externo só roda no PR final.
- **Ações de acompanhamento:** aplicar Constituição e `.agents/rules/sdd-modos-de-projeto.md` nas features indicadas, registrando aqui; teste de ponta a ponta; documentar a versão mínima `5.4.0-beta` antes de gravar o valor (binário antigo não tem como ser avisado).
