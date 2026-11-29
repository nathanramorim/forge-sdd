# ADR-0031: Regras de frontend e UX no template do projeto

- **Data:** 2026-11-28
- **Status:** `aceito` (aprovado pelo dono no Gate 1 da iniciativa 124, 29/11/2026)
- **Regras afetadas (IDs da constitution):** novos `UX-01` a `UX-04` na Constituição do template; `GOV-04` (rule cita IDs, não reescreve); `SEG-02` (gravação segura na Constituição do usuário); `FLX-05`
- **Autor / Responsável:** Discovery (iniciativa 124), dono do projeto

> Numeração: a 6.0 beta já usa a ADR-0029 e a ADR-0030 na branch `claude/project-thread-kv01c3`; esta usa a 0031 para não colidir quando as linhas se juntarem.

## Contexto

O template não tem nenhuma regra de frontend nem de experiência de uso. O README das rules só cita `frontend.md` como exemplo de nome. Na prática, projetos com interface repetem os mesmos problemas: o botão Voltar leva para uma tela diferente da de origem e o usuário perde onde estava; telas para leigo usam termo técnico; a interface acessa dados sem passar pela API; botões feitos com `div` não funcionam no teclado.

O dono pediu (28/11/2026) uma regra de frontend e UX que vá para todo projeto, começando pela navegação que preserva o contexto.

## Opções Consideradas

1. **Só um arquivo de rule, sem IDs novos:** a rule precisaria citar IDs que já existem (`ARQ-10`), mas nenhum cobre navegação, linguagem ou acessibilidade. Viola `GOV-04`, que exige que a rule cite os IDs que detalha.
2. **IDs novos só para projetos novos:** projetos existentes nunca recebem a seção; a rule que o `update` entrega citaria IDs que a Constituição deles não tem.
3. **IDs novos no template, mais acréscimo seguro nos projetos existentes:** a seção `### Frontend e UX (UX)` entra no template e o `update` a acrescenta, sem reescrever nada, na Constituição de quem já usa o forge.

## Decisão

Opção 3.

- **Template:** a Constituição ganha a seção `### Frontend e UX (`UX`)` com `UX-01` a `UX-04`, logo depois de `### Código e Testes`. Os IDs valem só quando o projeto tem interface; projeto sem interface não é afetado.
- **Rule:** nova `sdd-frontend-e-ux.md` em `.agents/rules/`. Pelo prefixo `sdd-`, ela já é tratada como arquivo gerenciado (`regraGerenciada`): o `update` grava se faltar, atualiza se for igual ao entregue e, se o usuário editou, entrega a versão nova num `.novo.md`.
- **Projetos existentes:** depois de `Run`, o `update` acrescenta a seção `UX` na Constituição do usuário só se o marcador `### Frontend e UX` não existir, com gravação atômica (`writeFileSafe`), no mesmo espírito da ADR-0028. Nunca altera linha existente; segunda execução não grava; se a seção `## IDs Canônicos` não existir, não grava e avisa em stderr.

## Consequências

- **Positivas:** todo projeto com interface passa a ter um critério claro para revisar navegação, linguagem, camadas do front e acessibilidade, e o Reviewer pode cobrar pelo ID.
- **Negativas / Trade-offs:** o `update` passa a ter uma segunda exceção de escrita na Constituição do usuário (além dos campos de modo da ADR-0028), restrita a acrescentar uma seção que falta.
- **Ações de acompanhamento:** template, golden e testes do `update` no mesmo PR da implementação (`TST-02`); replicar na linha 6.0 depois do merge na `main`.
