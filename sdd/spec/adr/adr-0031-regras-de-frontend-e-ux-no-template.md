# ADR-0031: Regras de frontend e UX no template do projeto

- **Data:** 2026-11-28
- **Status:** `aceito` (Gate 1 revalidado pelo dono em 29/11/2026), com o prefixo `UXI`; a aceitação anterior era com o prefixo `UX`; emendado em 30/11/2026 (fix-118-05)
- **Regras afetadas (IDs da constitution):** novos `UXI-01` a `UXI-04` na Constituição do template; `GOV-04` (rule cita IDs, não reescreve); `SEG-02` (gravação segura na Constituição do usuário); `DUP-06` (lista única de prefixos); `FLX-05`
- **Autor / Responsável:** Discovery (iniciativa 124), dono do projeto

> Numeração: a 6.0 beta já usa a ADR-0029 e a ADR-0030 na branch `claude/project-thread-kv01c3`; esta usa a 0031 para não colidir quando as linhas se juntarem.

## Contexto

O template não tem nenhuma regra de frontend nem de experiência de uso. O README das rules só cita `frontend.md` como exemplo de nome. Na prática, projetos com interface repetem os mesmos problemas: o botão Voltar leva para uma tela diferente da de origem e o usuário perde onde estava; telas para leigo usam termo técnico; a interface acessa dados sem passar pela API; botões feitos com `div` não funcionam no teclado.

O dono pediu (28/11/2026) uma regra de frontend e UX que vá para todo projeto, começando pela navegação que preserva o contexto.

A revisão de 29/11/2026 mostrou que o prefixo de duas letras `UX` não é reconhecido pelo código: `ruleIDRegex` (`internal/gate/gate.go`) e `constitutionIDLine` (`internal/gate/context.go`) têm lista fixa de prefixos, e `internal/gate/brief.go`, `cmd/forge-sdd/lessons.go` e os scripts de lições e de entrega esperam três letras.

## Opções Consideradas

1. **Só um arquivo de rule, sem IDs novos:** a rule precisaria citar IDs que já existem (`ARQ-10`), mas nenhum cobre navegação, linguagem ou acessibilidade. Viola `GOV-04`, que exige que a rule cite os IDs que detalha.
2. **IDs novos só para projetos novos:** projetos existentes nunca recebem a seção; a rule que o `update` entrega citaria IDs que a Constituição deles não tem.
3. **IDs novos no template, mais acréscimo seguro nos projetos existentes:** a seção entra no template e o `update` a acrescenta, sem reescrever nada, na Constituição de quem já usa o forge.

Para o prefixo: manter `UX` e aceitar duas letras em todos os leitores de ID, ou usar `UXI`, de três letras, e só incluí-lo nas listas fixas. O dono escolheu `UXI` (29/11/2026).

## Decisão

Opção 3, com o prefixo `UXI`.

- **Código:** `UXI` entra na lista de prefixos, com definição única no pacote `gate`, usada por `ruleIDRegex` e `constitutionIDLine`.
- **Template:** a Constituição ganha a seção ``### Frontend e UX (`UXI`)`` com `UXI-01` a `UXI-04`, logo depois de `### Código e Testes`. Os IDs valem só quando o projeto tem interface.
- **Rule:** nova `sdd-frontend-e-ux.md` em `.agents/rules/`. Pelo prefixo `sdd-`, ela é tratada como arquivo gerenciado (`regraGerenciada`): o `update` que atualiza a estrutura a grava se faltar; se existir e for diferente do que o forge reconhece como seu (o template atual ou o entregue na 5.0), mantém o arquivo e entrega a versão nova num `.novo.md`.
- **Emenda de 30/11/2026 (fix-118-05), aprovada pelo dono:** os textos publicados desde a 5.0 contam como entregues pelo forge. Para as rules `sdd-*` e o `sdd/.metrics/schema.json`, "o que o forge reconhece como seu" passa a ser o template atual ou um texto que o forge publicou para o mesmo caminho da 5.0 em diante, ignorando CRLF e LF; no restante, o item **Rule** acima segue igual. Texto que só existiu na `main`, sem release, não conta como publicado.
- **Projetos existentes:** no mesmo ponto do passo da ADR-0028 (depois de `Run`, quando o `update` recebe versão nova por `--upgrade`, `--version` ou pela escolha interativa), o `update` acrescenta a seção só se o marcador `### Frontend e UX` não existir, com gravação atômica (`writeFileSafe`). A seção entra no fim da subseção `### Código e Testes`; sem essa subseção, no fim da seção `## IDs Canônicos`. Nunca altera linha existente; segunda execução não grava; sem uma seção cujo título comece por `## IDs Canônicos`, não grava e avisa em stderr. O `--dry-run` mostra o acréscimo pela mesma decisão, sem gravar.

## Consequências

- **Positivas:** todo projeto com interface passa a ter um critério claro para revisar navegação, linguagem, camadas do front e acessibilidade, e o Reviewer pode cobrar pelo ID.
- **Negativas / Trade-offs:**
  - O `update` passa a ter uma segunda exceção de escrita na Constituição do usuário (além dos campos de modo da ADR-0028), restrita a acrescentar uma seção que falta.
  - A seção ocupa 890 bytes e exige limites maiores (ADR-0032).
  - Projeto em que a seção não é acrescentada recebe a rule mesmo assim, e o `P-23` reprova até a seção ser colada à mão; o aviso do `update` precisa dizer isso.
  - Binário anterior a esta mudança ignora os IDs `UXI` em `context`, `rules` e `brief`, e o `P-23` dele não pega cópia literal dessas linhas.
  - A Constituição deste repositório não adota os IDs agora; specs daqui não devem escrever ID `UXI` numerado.
- **Ações de acompanhamento:** template, golden e testes no mesmo PR de cada task (`TST-02`); replicar na linha 6.0 depois do merge na `main`.
