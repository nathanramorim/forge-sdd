# Discovery: 129 Repositório de referência e harness na instalação

> Pedido do dono (06/12/2026): "considere na instalação do forge, já atualizar o harness de acordo com a constituição, considere perguntar qual o repositório referência antes, porque pode acontecer da pessoa não ter um repo referência; o meu é privado (`arsenal-ia`), só usa quem eu der acesso." O dono pediu para esperar o `arsenal-ia` terminar a estruturação como RAG sem vector. A sessão do arsenal avisou: o trabalho está na branch `feat/rag-ready`, ainda não mesclada.

## Problema
O `forge init` grava a escolha de stack e banco só como linha no `.sddrc`: nenhuma regra, skill ou documento muda por causa dela, e a Constitution gerada não leva o harness junto. A 128 (onda 5) previa embutir uma cópia do arsenal no binário, mas isso só serve a quem usa o arsenal público do dono. Quem tem outro repositório de referência, ou nenhum, fica sem caminho.

## Para quem
1. Pessoa com repositório de referência próprio (privado ou público): quer o harness do projeto montado a partir dele.
2. Pessoa sem referência: quer instalar sem fricção e receber só o que o forge já traz.
3. O dono do `arsenal-ia`: o repositório é privado, e o acesso é decisão dele.

## Jornada
1. `forge init` (e `forge update`) **pergunta primeiro** o repositório de referência: *Nenhum*, *URL* ou *pasta local*.
2. Com URL, o forge confere o acesso com as credenciais que a pessoa já tem (`git`/`gh`). Sem acesso, mostra "peça acesso a quem mantém o repositório" e deixa seguir sem referência ou tentar de novo. A instalação nunca falha por isso.
3. O forge lê o índice do repositório (`INDEX.md` e `index.json`) e lista, para stack, arquitetura, plataforma e banco, **só o que tem documento**, mais "Outro" (decisão do dono na 128, 01/12/2026).
4. A Constitution é gerada com as escolhas, e **o harness é atualizado de acordo com ela** na mesma instalação: documentos roteados vão para `.agents/arsenal/`, com `ORIGEM.json` (origem, commit, sha256 por arquivo).
5. `forge update` repete o caminho, mostra o que mudou desde o commit gravado e preserva o que a pessoa editou.

## Regras de negócio
- **RN-1 Pergunta antes de tudo.** A referência é a primeira pergunta de escolha do `init`; as opções de stack dependem dela.
- **RN-2 Referência é opcional.** "Nenhum" é válido e instala só o que o binário traz (hoje, rules e skills do forge; com a 128, o catálogo embutido).
- **RN-3 Acesso é da pessoa.** O forge nunca guarda, lê nem repassa credencial; clona com o que o `git` do usuário já usa. Repositório privado sem acesso não é erro do forge.
- **RN-4 Origem fixada.** O harness grava o commit lido; atualizar é decisão explícita (`forge update`), nunca silenciosa.
- **RN-5 O repositório é só leitura.** O forge nunca escreve nele.
- **RN-6 Harness segue a Constitution.** Só entra o que a Constitution do projeto pede (stack, arquitetura, banco, plataforma). Mudou a Constitution, o `forge update` ajusta o harness.
- **RN-7 Contrato do índice.** O forge consome o contrato RAG do arsenal (`INDEX.md`, `index.json` com `tipo`, `secoes_h2`, `links`, `tokens_aprox`; frontmatter `atualizado` e `aplica_a`). Repositório sem `index.json` vale como "sem índice": a pessoa escolhe por pasta ou volta a "Nenhum".
- **RN-8 Privacidade.** O endereço de um repositório privado não vai para arquivo versionado sem a pessoa confirmar; o padrão é `.forge/config/` (já fora do git).

## Escopo
**Dentro:** pergunta da referência; verificação de acesso; leitura do índice; opções só com documento; instalação e atualização do harness em `.agents/arsenal/` com `ORIGEM.json`; `doctor` mostrando origem e commit; `--dry-run`.
**Fora:** escrever no arsenal; vetores, embeddings ou busca semântica; a TUI da 128 (ondas 1 a 4); credencial gerenciada pelo forge; publicar o arsenal; mudar a linha 6.0.

## Dependências e relação com outras iniciativas
- **128 (backlog), onda 5** (128-15 a 128-19) embute o arsenal `ccdfc92` no binário. A 129 **generaliza**: o embutido vira o padrão quando a pessoa escolhe "Nenhum" ou o repositório não responde. Ordem sugerida: 129 antes de 128-15, para a 128 não construir um sincronizador que a 129 refaz (`DUP-01`). **A confirmar** (D1).
- **ADR-0025:** o Go não faz rede; o clone é feito fora do Go (`git`, argumentos explícitos, `SEG-03`) e entregue como diretório de origem a `LerOrigemInstalacao`.
- **`arsenal-ia`:** o contrato RAG está na `feat/rag-ready` (commit `012d031` hoje). A construção só começa com esse contrato na `main` do arsenal e o commit fixado.

## Riscos
- Contrato do índice ainda muda no arsenal: leitor tolerante a campo novo, estrito no que consome (`SEG-01`).
- Clone de repositório grande ou lento: clone raso e limite de tamanho.
- Conteúdo do repositório de referência é dado não confiável (`FLX-08`, `SEG-08`): vai para `.agents/arsenal/` como documento, nunca como instrução executada.
- Vazamento do endereço de repositório privado (RN-8).

## Decisões a confirmar com o dono
- **D1:** a 129 substitui o sincronizador da 128-15 (embutido passa a ser o padrão sem referência)? Proposta: sim.
- **D2:** licença e acesso do arsenal embutido (D6 da 128) valem só para o embutido; repositório informado pela pessoa não passa por isso. Proposta: sim.
- **D3:** o que "harness de acordo com a Constitution" instala além dos documentos: apenas `.agents/arsenal/`, ou também rules do projeto em `.agents/rules/`? Proposta: só `.agents/arsenal/` nesta iniciativa; rules geradas ficam para outra.
- **D4:** o `forge update` pode trocar o commit sozinho quando o repositório avançar? Proposta: não, só com confirmação.
