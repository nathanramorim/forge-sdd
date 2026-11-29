# Discovery: 124 Regra de frontend e UX no template

## Pedido do dono (Nathan, 28/11/2026)

Ao navegar num protótipo, abrir um agente a partir da tela de fluxos e voltar levou para a tela de agentes, não para a de fluxos. O dono pediu uma regra de frontend e UX no Forge SDD: toda navegação deve voltar para o mesmo estado anterior, senão a pessoa perde o contexto. Pediu também para agrupar com o que já existir e, se não existir nada, criar.

## O que existe hoje

Nada sobre frontend ou UX: nenhuma rule, nenhum ID na Constituição. O README das rules cita `frontend.md` só como exemplo de nome.

## Em linguagem simples

O forge passa a entregar, em todo projeto, uma regra com quatro combinados para telas:

1. **Voltar devolve para onde você estava** (`UX-01`): mesma tela, mesma aba, mesmos filtros, mesmo item selecionado, mesma rolagem.
2. **Texto que o público entende** (`UX-02`): sem termo técnico em tela feita para leigo.
3. **Front em camadas e por módulos** (`UX-03`): uma casca (menu, rotas, tema) mais módulos de tela; o front fala com o back só por contrato publicado, e o código que roda no cliente nunca acessa o banco direto.
4. **Acessibilidade básica** (`UX-04`): botões e links de verdade, contraste mínimo e área de toque mínima.

Projeto sem interface não é afetado.

## Regras de negócio

- **RN-01:** `UX-01` a `UX-04` entram na Constituição do template, numa seção própria, e valem só quando o projeto tem interface.
- **RN-02:** a rule `sdd-frontend-e-ux.md` explica como cumprir cada ID e cita os IDs no frontmatter (`GOV-04`).
- **RN-03:** projeto novo recebe a seção e a rule no `forge init`.
- **RN-04:** projeto existente recebe a rule no `forge update` (arquivo gerenciado `sdd-*`) e a seção `UX` por acréscimo, sem alterar nada que já esteja na Constituição (ADR-0031).
- **RN-05:** rodar o `update` duas vezes não grava de novo.

## Escopo

- **Dentro:** template da Constituição, rule nova, README das rules, acréscimo no `update`, golden e testes.
- **Fora:** checagem automática de UX no `forge gate` (pode virar iniciativa futura); regras de design system e identidade visual, que são do projeto.

## Riscos

- **Constituição do usuário muito editada:** sem a seção `## IDs Canônicos`, o acréscimo não grava e avisa; o usuário cola a seção à mão.
- **Linha 6.0:** a 6.0 também mexe no template; a mesma mudança precisa ser replicada lá depois do merge na `main`.

## Decisões para o Gate 1

- **G1:** os quatro IDs (`UX-01` a `UX-04`) e o texto deles, em `criteria.md`.
- **G2:** acréscimo automático da seção nos projetos existentes (ADR-0031), ou só nos projetos novos.
- **G3:** valores mínimos de `UX-04`: contraste 4,5:1 e área de toque de 44 px.

## Decisões do Gate 1 (dono, 29/11/2026)

- **G1:** `UX-01`, `UX-02` e `UX-04` aprovadas; `UX-03` ajustada: a proibição de acesso direto ao banco vale para o código que roda no cliente, e a leitura no lado servidor (Next.js, Rails, Django, Laravel) é permitida.
- **G2:** acréscimo automático da seção `UX` nos projetos existentes (ADR-0031 aceita).
- **G3:** contraste de pelo menos 4,5:1 (3:1 em texto grande); área de toque de pelo menos 44 px em telas de toque e 24 px no desktop.
