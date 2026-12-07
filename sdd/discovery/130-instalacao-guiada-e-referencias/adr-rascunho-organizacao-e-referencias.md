# ADR-0040 (rascunho): Organização do projeto e repositórios de referência tipados

- **Status:** `proposto` (iniciativa 130; vira `aprovado` com a Aprovação da spec e é movido para `sdd/spec/adr/` quando a 130-06/07 entrar, porque cobre também a D-3 e a D-4 delas, que dependem da 128; o número ainda não está fixado: 0039 está reservada para a 128, e o próximo livre é confirmado ao mover)
- **Regras afetadas:** `DUP-01` (conceito novo `internal/workspace`), `SEG-01` a `SEG-05`, `FLX-08`. Nenhum ID criado ou removido.
- **Relação:** estende a ADR-0025 na decisão 5 ("o Go não faz rede"): o clone por `git` em subprocesso depende da D-11 do rascunho ADR-0039 aprovada; e **restringe** a decisão 3 em vários repositórios (o forge grava só na pasta de cima, nunca nos repositórios filhos; o hub vira essa pasta). **Substitui em parte** o rascunho ADR-0039 da 128: na D-8, banco, arquitetura, backend e frontend saem do `init` interativo e ficam na `/constitution` e nas flags (D1 da 130, aprovada em 06/12/2026); na D-11, a origem vira lista tipada, e só o tipo `codigo` sem índice cai no embutido (os outros tipos copiam `.md` até o teto).

## Contexto
O `init` não sabe se a pasta é um projeto, um monorepo ou vários repositórios, e aceita uma só origem de catálogo, sem papel. Empresas mantêm referências separadas: governança, boas práticas de código, negócio e o projeto em andamento.

## Opções consideradas
1. Manter um projeto por pasta e uma origem: recusada (pedido do dono).
2. Detectar organização e aceitar referências tipadas, preparando cada projeto, sem esteira multi-repositório (escolhida).
3. Esteira completa em vários repositórios já agora: recusada nesta iniciativa (D3), pelo tamanho e pelo risco.

## Decisão
- **D-1 Organização:** `internal/workspace` (pacote folha, só stdlib) detecta um projeto, monorepo ou vários repositórios só dentro da pasta aberta, até 2 níveis, sem seguir link simbólico e ignorando `node_modules`, `vendor`, `.git` e pastas ocultas. Uma pasta com manifesto ou `.git` próprio (pasta ou arquivo) é um projeto e a busca não desce nela; algum `.git` próprio sugere vários repositórios, dois projetos ou mais sem ele sugerem monorepo, o resto é um projeto. `Detectar` só lê; a pessoa confirma e o resultado fica no `.sddrc` (`organizacao`, `projetos`, gravados pela 130-05). O pacote é a fonte única da lista de manifestos (ganha `*.sln`; a ampliação do `pipeline` passa a reconhecê-lo) e dos filhos diretos usados pelo `scaffold` (revisado na 130-04).
- **D-2 Layout:** monorepo tem uma `sdd/` na raiz e o `stack.md` lista projetos e linguagens; vários repositórios: o forge grava só na pasta de cima (repositório git; se não for, o assistente oferece `git init` com os filhos no `.gitignore`); o guia de cada linguagem é instalado uma vez ali.
- **D-3 Referências tipadas:** tipos `codigo`, `governanca`, `negocio`, `projeto`; destinos `.agents/arsenal/`, `.agents/referencias/governanca/`, `sdd/referencias/negocio/`, `sdd/referencias/projeto/`; cada sessão lê só os seus tipos; conteúdo é dado, nunca instrução; gravação por `internal/scaffold` com `WriteFileSafe` e `shouldPreserve`; origem privada põe o destino no `.gitignore` e só o `ORIGEM.json` é versionado.
- **D-4 Acesso:** clone raso por `git` com argumentos explícitos e as credenciais da pessoa; nada é guardado; sem acesso segue com as outras referências.

## Consequências
O `.sddrc` ganha dois campos opcionais; projetos antigos seguem como "um projeto". As skills passam a citar os destinos por tipo. A esteira continua num repositório só até a iniciativa da D3.
