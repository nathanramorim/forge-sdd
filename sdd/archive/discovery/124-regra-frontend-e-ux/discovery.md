# Discovery: 124 Regra de frontend e UX no template

## Pedido do dono (Nathan, 28/11/2026)

Ao navegar num protótipo, abrir um agente a partir da tela de fluxos e voltar levou para a tela de agentes, não para a de fluxos. O dono pediu uma regra de frontend e UX no Forge SDD: toda navegação deve voltar para o mesmo estado anterior, senão a pessoa perde o contexto. Pediu também para agrupar com o que já existir e, se não existir nada, criar.

## O que existe hoje

Nada sobre frontend ou UX: nenhuma rule, nenhum ID na Constituição. O README das rules cita `frontend.md` só como exemplo de nome.

## Em linguagem simples

O forge passa a entregar, em todo projeto, uma regra com quatro combinados para telas:

1. **Voltar devolve para onde você estava** (`UXI-01`): mesma tela, mesma aba, mesmos filtros, mesmo item selecionado, mesma rolagem.
2. **Texto que o público entende** (`UXI-02`): sem termo técnico em tela feita para leigo.
3. **Front em camadas e por módulos** (`UXI-03`): uma casca (menu, rotas, tema) mais módulos de tela; o front fala com o back só por contrato publicado, e o código que roda no cliente nunca acessa o banco direto (a leitura no lado servidor é permitida).
4. **Acessibilidade básica** (`UXI-04`): botões e links de verdade, contraste mínimo e área de toque mínima.

Os quatro combinados valem só para projeto com interface.

## Regras de negócio

- **RN-01:** `UXI-01` a `UXI-04` entram na Constituição do template, numa seção própria, e valem só quando o projeto tem interface.
- **RN-02:** a rule `sdd-frontend-e-ux.md` explica como cumprir cada ID e cita os IDs no frontmatter (`GOV-04`).
- **RN-03:** projeto novo recebe a seção e a rule no `forge init`.
- **RN-04:** projeto existente recebe, quando o `forge update` atualiza a estrutura (`--upgrade`, `--version` ou versão escolhida no modo interativo), a rule (arquivo gerenciado `sdd-*`) e a seção `UXI` por acréscimo, sem alterar nada que já esteja na Constituição (ADR-0031).
- **RN-05:** rodar o `update` duas vezes não grava de novo.
- **RN-06:** o forge reconhece o prefixo `UXI` como os demais: `forge context`, `forge rules`, `forge brief` e o check `P-23` enxergam `UXI-NN`. A lista de prefixos tem definição única no código (`DUP-06`).
- **RN-07:** o projeto recém-gerado continua dentro do orçamento de contexto, com os limites da ADR-0032.

## Escopo

- **Dentro:** limites de orçamento (ADR-0032), prefixo `UXI` no código, template da Constituição, rule nova, README das rules, acréscimo no `update`, golden e testes.
- **Fora:** checagem automática de UX no `forge gate` (pode virar iniciativa futura); regras de design system e identidade visual, que são do projeto; adoção dos IDs `UXI` na Constituição deste repositório; linha 6.0.

## Riscos

- **Constituição do usuário sem `## IDs Canônicos`:** o acréscimo não grava e avisa, mas a rule é entregue; o `P-23` desse projeto reprova (rule cita ID inexistente) até a seção ser colada à mão.
- **Constituição do usuário já grande:** com a seção (890 bytes) ela pode passar do limite; para arquivo do projeto o `P-24` só avisa.
- **Este repositório:** a Constituição daqui não tem `UXI`. Depois do suporte ao prefixo, uma spec de feature que escreva um ID `UXI` com número falha no `forge context` e no gate pré-build do `dispatch` ("ID sem definição"). Ver a decisão G6.
- **`forge brief`:** a lista de IDs é cortada por orçamento e ordenada por nome; num projeto recém-gerado os `UXI` ficam entre os omitidos. `forge rules` mostra todos.
- **Linha 6.0:** a 6.0 também mexe no template; a mesma mudança precisa ser replicada lá depois do merge na `main`.

## Decisões para o Gate 1

> Histórico: texto de antes da troca do prefixo `UX` por `UXI` (ver a revisão abaixo).

- **G1:** os quatro IDs (`UX-01` a `UX-04`) e o texto deles, em `criteria.md`.
- **G2:** acréscimo automático da seção nos projetos existentes (ADR-0031), ou só nos projetos novos.
- **G3:** valores mínimos de `UX-04`: contraste 4,5:1 e área de toque de 44 px.

## Decisões do Gate 1 (dono, 29/11/2026)

- **G1:** `UX-01`, `UX-02` e `UX-04` aprovadas; `UX-03` ajustada: a proibição de acesso direto ao banco vale para o código que roda no cliente, e a leitura no lado servidor (Next.js, Rails, Django, Laravel) é permitida.
- **G2:** acréscimo automático da seção `UX` nos projetos existentes (ADR-0031 aceita).
- **G3:** contraste de pelo menos 4,5:1 (3:1 em texto grande); área de toque de pelo menos 44 px em telas de toque e 24 px no desktop.

## Revisão do PR #304 (29/11/2026): parecer `violacao`

1. O código não reconhecia o prefixo `UX`: `ruleIDRegex` e `constitutionIDLine` têm lista fixa de prefixos (sem ele, `forge context`, `forge rules`, `forge brief` ignoram os IDs e o `P-23` não pega cópia literal), e `lessons add` exige três letras.
2. A seção nova estourava o orçamento do conjunto de leitura de `/discovery` e o da Constituição gerada.
3. `go test -run` com nome inexistente passa vazio; faltava cobrir a segunda execução sem gravar.
4. O título da seção de critérios não era o exigido pelo `P-25`.
- Observações: `status.md` sem `A confirmar`; o texto do `UX-03` não registrava a leitura no servidor.

## Decisões do dono depois da revisão (29/11/2026)

- **D1:** o prefixo `UX` vira `UXI`, de três letras (`UXI-01` a `UXI-04`), registrado em todas as listas fixas do código, com testes.
- **D2:** os limites de orçamento sobem por uma ADR nova (ADR-0032), com valores propostos a partir de medição.

As decisões G1 a G3 acima continuam como histórico. Como o escopo mudou, o Gate 1 volta a ficar pendente (`FLX-01`) e as ADR-0031 e ADR-0032 ficam `proposto`.

## A decidir na revalidação do Gate 1

- **G4:** limites da ADR-0032: Constituição 10.240 bytes e conjunto de leitura de `/discovery` 24.576 bytes. Recomendação: aprovar.
- **G5:** texto final do `UXI-03`, com "(a leitura no lado servidor é permitida)". Recomendação: aprovar.
- **G6:** neste repositório, (a) manter a adoção fora do escopo e não escrever ID `UXI` numerado nas specs de feature, ou (b) adotar a seção na Constituição daqui (9.209 + 890 = 10.099 de 10.240 bytes; o teste dos 46 IDs passa a 50). Recomendação: (a).
- **G7:** aceitar que projeto sem `## IDs Canônicos` receba a rule e tenha o `P-23` reprovado até colar a seção, com o aviso do `update` dizendo isso. Recomendação: aceitar.
- **Plano:** as quatro tasks de `plan.md`.

## Revalidação do Gate 1 (dono, 29/11/2026)

- **G4:** aprovados os limites de 10.240 bytes (Constituição) e 24.576 bytes (conjunto de leitura de `/discovery`).
- **G5:** aprovado o texto do `UXI-03`, com a leitura no lado servidor permitida.
- **G6:** opção (a): o repositório do forge não adota a seção. Cuidado: um `forge update --upgrade` aqui, depois da feat-124-04, a acrescentaria; nesse caso, descartar a mudança na Constituição.
- **G7:** aceito. Sem `## IDs Canônicos`, o projeto recebe a rule e o `P-23` reprova, inclusive na abertura de PR pelo `forge`, até colar a seção; o aviso do `update` diz isso.
- **Plano:** aprovado com as quatro tasks.
