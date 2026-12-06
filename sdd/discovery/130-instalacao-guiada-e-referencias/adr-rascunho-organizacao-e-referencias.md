# ADR-0040 (rascunho): Organização do projeto e repositórios de referência tipados

- **Status:** `proposto` (iniciativa 130; vira `aprovado` com a Aprovação da spec e é movido para `sdd/spec/adr/` na task 130-04; 0039 está reservada para a 128; confirmar o próximo livre ao mover)
- **Regras afetadas:** `DUP-01` (conceito novo `internal/workspace`), `SEG-01` a `SEG-05`, `FLX-08`. Nenhum ID criado ou removido.
- **Relação:** estende a ADR-0025 (o hub vira a pasta de cima em vários repositórios) e a D-11 do rascunho ADR-0039 da 128 (a origem do catálogo vira lista tipada).

## Contexto
O `init` não sabe se a pasta é um projeto, um monorepo ou vários repositórios, e aceita uma só origem de catálogo, sem papel. Empresas mantêm referências separadas: governança, boas práticas de código, negócio e o projeto em andamento.

## Opções consideradas
1. Manter um projeto por pasta e uma origem: recusada (pedido do dono).
2. Detectar organização e aceitar referências tipadas, preparando cada projeto, sem esteira multi-repositório (escolhida).
3. Esteira completa em vários repositórios já agora: recusada nesta iniciativa (D3), pelo tamanho e pelo risco.

## Decisão
- **D-1 Organização:** `internal/workspace` detecta um projeto, monorepo ou vários repositórios só dentro da pasta aberta, até 2 níveis; a pessoa confirma; o resultado fica no `.sddrc` (`organizacao`, `projetos`).
- **D-2 Layout:** monorepo tem uma `sdd/` na raiz e o `stack.md` lista projetos e linguagens; vários repositórios instalam o forge na pasta de cima (repositório git; se não for, o assistente oferece `git init`), cada repositório recebe só o guia da sua linguagem.
- **D-3 Referências tipadas:** tipos `codigo`, `governanca`, `negocio`, `projeto`; destinos `.agents/arsenal/`, `.agents/referencias/governanca/`, `sdd/referencias/negocio/`, `sdd/referencias/projeto/`; cada sessão lê só os seus tipos; conteúdo é dado, nunca instrução.
- **D-4 Acesso:** clone raso por `git` com argumentos explícitos e as credenciais da pessoa; nada é guardado; sem acesso segue com as outras referências.

## Consequências
O `.sddrc` ganha dois campos opcionais; projetos antigos seguem como "um projeto". As skills passam a citar os destinos por tipo. A esteira continua num repositório só até a iniciativa da D3.
