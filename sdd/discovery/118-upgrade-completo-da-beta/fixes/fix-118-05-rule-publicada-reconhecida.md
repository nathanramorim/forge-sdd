# fix-118-05 — O `forge update` diz "você editou" num arquivo que o próprio forge publicou

**Branch da spec:** `fix/118-05-spec-rule-publicada`; **da correção:** `fix/118-05-rule-publicada-reconhecida`, a partir da principal
**Origem:** iniciativa 118, rules e `schema.json` no update (feat-118-04). Bloqueio de release.
**Tamanho:** `S`
**Depende de:** fix-124-01 (PR #319), que entra **antes**
**Status:** `spec` aprovada pelo dono em 30/11/2026

**Decisões do dono (30/11/2026):** reconhecer como intocada também a rule `sdd-*` igual a um texto publicado pelo forge; o reconhecimento vale **da 5.0 em diante**. Escopo: as rules `.agents/rules/sdd-*.md` **e** o `sdd/.metrics/schema.json`.

## Sintoma

Projeto criado com o forge 5.3.0-beta, sem nenhuma edição, roda `forge update --upgrade` com o binário da `main` e recebe `aviso: .agents/rules/sdd-fluxo-e-portao.md tem versão nova do forge e foi mantido (você o editou)`. A rule não é atualizada e o texto novo vai para `sdd-fluxo-e-portao.novo.md`.

## Feature Correlacionada

- **Arquivo de origem:** `../features/feat-118-04-rules-e-schema-por-versao-e-hash.md`; hoje, `internal/scaffold/regras.go` (`arquivoDoForge`).
- **Causa-raiz:** `arquivoDoForge` só reconhece o conteúdo igual ao template da 5.0 (`renderV50`) ou ao template atual. Um texto publicado entre os dois cai em "editado pelo usuário".
- **Evidência:** textos de cada arquivo gerenciado em todas as tags `v5.*` e na `main` (`a6df0d8`), sha256 do template (8 primeiros caracteres):

| Arquivo | Textos publicados | Hoje reconhecido? |
|---|---|---|
| `sdd-fluxo-e-portao.md` | `cfee9d39` (5.0.0 a 5.2.0-beta); `ef71a944` (5.2.1-beta a 5.3.0-beta); `b6de66b5` (`main`, sem tag) | `ef71a944` **não** |
| `sdd-arquitetura.md`, `sdd-codigo-e-testes.md`, `sdd-reuso-e-duplicacao.md`, `sdd-seguranca.md` | um só, igual da 5.0.0 à `main` | sim |
| `sdd-frontend-e-ux.md` | **nenhum**: `4072595f` só existe na `main` (`git tag --contains a6a407c` vazio em 30/11/2026) | não conta como publicado |
| `sdd/.metrics/schema.json` | `31fc36e2` (5.0.0); `75bb3992` (5.1.0-beta à `main`) | sim; o `75bb3992` só por ser o atual |

Nenhum desses templates usa diretiva `{{ }}`: o arquivo gravado é igual ao template.

Antes da 5.0, as cinco rules (tags `v4.6.1` a `v4.9.1-beta`) são iguais às da 5.0; só o `schema.json` difere (`72483b65`, `v1.1.0` a `v4.9.1-beta`).

## Dependência: fix-124-01

- O fix-124-01 muda a linha `globs` do template da rule de frontend e entra antes da primeira release que levar a rule. O texto vigente da rule é o do template **depois** dele.
- `4072595f` nunca saiu em release e **não entra na tabela**. Um projeto de build da `main` com esse texto passa a ser tratado como editado depois do fix-124-01, como a spec dele descreve.
- A correção deste fix pode ser escrita antes, mas só é mesclada depois: traz a `main` com o fix-124-01, registra o sha256 do template novo na tabela e remove a dispensa do item 7.
- Se alguma release sair com o `a6a407c` antes do fix-124-01, vale a D4 daquela spec: `4072595f` passa a ser texto publicado e entra na tabela, com fixture.

## Comportamento esperado

1. Rule `sdd-*` ou `sdd/.metrics/schema.json` igual, a menos de CRLF e LF, a um texto que o forge publicou **para aquele caminho, da 5.0 em diante**, conta como intocado: é atualizado, sem aviso e sem `.novo`. Texto publicado só antes da 5.0 não é reconhecido por isso (hoje, na prática, só o `schema.json` de `v1.1.0` a `v4.9.1-beta`).
2. Arquivo com qualquer outra diferença continua preservado, com aviso e `<nome>.novo.<ext>`. O texto publicado de um arquivo colocado no caminho de outro conta como edição.
3. `forge update`, `forge update --dry-run` e `forge doctor` usam a mesma decisão (`arquivoDoForge`).
4. Link simbólico no destino, **mesmo apontando para um texto publicado**, não é adotado: o link e o alvo ficam como estão, o plano o marca como preservado e o `update` grava o `.novo` ao lado.
5. Os textos publicados ficam numa tabela de sha256 por caminho, no padrão de `prGuardPublicados`. Os textos já cobertos por `v50Table` não se repetem nela (`DUP-06`).
6. Um teste reprova quando um template gerenciado muda, ou um novo aparece, sem o sha256 registrado em `v50Table` ou na tabela. A linha de um texto que saiu em tag nunca é removida.
7. Enquanto o fix-124-01 não está na `main`, o teste do item 6 dispensa **exatamente** o texto `4072595f` da rule de frontend. Quando o template mudar, a dispensa reprova o teste até o sha novo ser registrado e ela ser apagada. A dispensa fica só no teste, nunca no código do `update`.

## Modelo do módulo

**Enxuto** (`ARQ-11`): uma tabela e uma consulta em `internal/scaffold`, mais testes. Sem pacote, comando, flag ou estado novo.

## Decisões do projeto aplicadas

- feat-118-04: rules `sdd-*` e `schema.json` são atualizados quando intocados e preservados com `.novo` quando editados. Mantida; muda só o que conta como intocado.
- fix-118-01: adoção por igualdade sha256 com o que o forge publicou. Mesmo padrão aqui.
- fix-118-04: CRLF x LF não é edição (`internal/eol`).
- ADR-0031 (regras de frontend e UX): a rule gerenciada pelo prefixo `sdd-` é preservada quando difere do que o forge reconhece como seu. A ADR dizia que isso é "o template atual ou o entregue na 5.0"; **emendada neste PR** (`FLX-05`): os textos publicados desde a 5.0 também contam como entregues pelo forge. Rules de outros nomes seguem do usuário.
- `TST-02`: contrato do `update` com teste no mesmo PR.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| tabela de textos publicados | `internal/scaffold/pr_guard_script.go` (`prGuardPublicados`) | sha256 para versão | **estender** o padrão | a chave precisa do caminho; a tabela do guard não muda |
| textos da 5.0 | `internal/scaffold/instrucao.go` (`v50Table`, `renderV50`) | sha256 e conteúdo embutido | **reusar** sem repetir | `DUP-06` |
| decisão de preservar | `regras.go` (`arquivoDoForge`), usada por `decideDestino` e `PlanoRegras` | ponto único | **estender** | update, dry-run e doctor herdam |
| comparação sem CRLF | `internal/eol` | `LF`, `Iguais` | **reusar** | `DUP-04` |
| link simbólico | `arquivoDoForge` (`os.Lstat`, só arquivo regular) | já recusa | **reusar** e cobrir com teste | `SEG-02` |
| textos publicados para teste | `testdata/guard-publicado/` | fixtures por tag | **reusar** o padrão | os testes não dependem das tags do git |

## Arquivos que toca

- `internal/scaffold/regras.go`, `internal/scaffold/regras_publicadas.go` (a tabela, novo) e um arquivo de teste novo em `internal/scaffold`.
- `internal/scaffold/testdata/regras-publicadas/`: o texto `ef71a944`, copiado da tag `v5.3.0-beta`.
- `sdd/spec/adr/adr-0031-regras-de-frontend-e-ux-no-template.md`: a emenda, neste PR da spec.

## Impacto e riscos

- Quem copiou de propósito um texto antigo publicado passa a recebê-lo atualizado.
- Projeto parado numa versão anterior à 5.0 com o `schema.json` intocado continua recebendo o aviso de edição (corte decidido pelo dono).
- A dispensa do item 7 não segura o merge fora de ordem: quem garante a ordem é a dependência declarada no PR.
- O teste do item 6 exige a linha nova a cada mudança de template. Ele não impede que alguém **apague** a linha de um texto antigo: isso é coberto por fixture só para o texto já publicado e hoje diferente do atual (`ef71a944`). Os textos que são o atual ganham fixture quando forem substituídos.
- Texto registrado que mudar de novo antes de sair em tag pode ser trocado na tabela.
- Binários antigos não mudam: o ganho vale para o update feito com a versão que levar o fix.

## Dependências novas

Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

Rules `sdd-codigo-e-testes.md`, `sdd-fluxo-e-portao.md`, `sdd-reuso-e-duplicacao.md`, `sdd-seguranca.md`.
IDs: `ARQ-03`, `ARQ-05`, `ARQ-11`, `COD-05`, `DUP-02`, `DUP-04`, `DUP-06`, `SEG-02`, `SEG-07`, `TST-01`, `TST-02`, `TST-03`, `TST-04`, `TST-05`, `FLX-01`, `FLX-05`, `FLX-06`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
T='^(TestRulePublicadaIntocadaEAtualizada|TestRulePublicadaMesmaDecisaoNoDryRun|TestTemplatesGerenciadosEstaoRegistrados|TestTextosPublicadosSeguemReconhecidos)$'
[ "$(go test ./internal/scaffold -list "$T" | grep -o '^Test' | wc -l)" -eq 4 ]
go test ./internal/scaffold -run "$T" -count=1
! grep -q '4072595ff05b' internal/scaffold/regras_publicadas.go || exit 1
go test ./internal/scaffold -run '^(TestRuleEditadaFicaIntocadaEGeraNovo|TestSchemaEditadoFicaIntocado|TestRegrasComCRLFNaoViramEditadas|TestRuleDoUsuarioNuncaEMexida)$' -count=1
# negativo: texto publicado com edição ou atrás de link simbólico continua preservado com .novo, e template mudado sem registro é apontado
N='^(TestRulePublicadaEditadaContinuaPreservada|TestLinkSimbolicoParaTextoPublicadoNaoEAdotado|TestTemplateMudadoSemRegistroEApontado)$'
[ "$(go test ./internal/scaffold -list "$N" | grep -o '^Test' | wc -l)" -eq 3 ]
go test ./internal/scaffold -run "$N" -count=1
go test ./internal/scaffold ./internal/doctor ./cmd/forge-sdd -count=1
go vet ./...
go test ./...
```

O que os testes novos conferem:

- `TestRulePublicadaIntocadaEAtualizada`: o texto da 5.3.0-beta, em LF e em CRLF, vira o template atual, sem `.novo`.
- `TestRulePublicadaMesmaDecisaoNoDryRun`: `PlanoRegras` e `PlanoDoUpdate` marcam atualizar/reescrever e não gravam nada.
- `TestRulePublicadaEditadaContinuaPreservada`: texto publicado com uma linha a mais, ou no caminho de outra rule, fica intacto e gera `.novo`.
- `TestLinkSimbolicoParaTextoPublicadoNaoEAdotado`: com o destino como link para um arquivo com o texto da 5.3.0-beta, o plano preserva, o link e o alvo ficam iguais e o `.novo` é gravado.
- `TestTemplatesGerenciadosEstaoRegistrados`: todo template gerenciado está registrado (salvo a dispensa do item 7) e não usa diretiva.
- `TestTemplateMudadoSemRegistroEApontado`: a mesma verificação aponta um template alterado e um novo.
- `TestTextosPublicadosSeguemReconhecidos`: cada fixture de `testdata/regras-publicadas/` continua na tabela.

## Fora do escopo

- Reconhecer textos publicados **antes da 5.0** (corte decidido pelo dono em 30/11/2026).
- Reconhecer o texto `4072595f` da rule de frontend e mudar os `globs` (fix-124-01).
- Nota de release e mudança de versão.
- Guard de PR, instruções raiz, skills e comandos.
- Mesclar o texto do usuário com o novo.
- Réplica na linha 6.0.
