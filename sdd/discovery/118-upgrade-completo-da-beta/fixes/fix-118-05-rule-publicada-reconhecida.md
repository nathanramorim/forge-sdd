# fix-118-05 — O `forge update` diz "você editou" numa rule que o próprio forge publicou

**Branch da spec:** `fix/118-05-spec-rule-publicada`; **da correção:** `fix/118-05-rule-publicada-reconhecida`, a partir da principal
**Origem:** iniciativa 118, rules e `schema.json` no update (feat-118-04). Bloqueio de release.
**Tamanho:** `S`
**Status:** `spec` aprovada pelo dono em 30/11/2026

## Sintoma

Projeto criado com o forge 5.3.0-beta, sem nenhuma edição, roda `forge update --upgrade` com o binário da `main` e recebe `aviso: .agents/rules/sdd-fluxo-e-portao.md tem versão nova do forge e foi mantido (você o editou)`. A rule não é atualizada e o texto novo vai para `sdd-fluxo-e-portao.novo.md`.

## Feature Correlacionada

- **Arquivo de origem:** `features/feat-118-04-rules-e-schema.md`; hoje, `internal/scaffold/regras.go` (`arquivoDoForge`).
- **Causa-raiz:** `arquivoDoForge` só reconhece o conteúdo igual ao template da 5.0 (`renderV50`) ou ao template atual. Um texto publicado entre os dois cai em "editado pelo usuário".
- **Evidência:** textos de cada arquivo gerenciado em todas as tags `v5.*` e na `main` (`a6df0d8`), sha256 do template (8 primeiros caracteres):

| Arquivo | Textos publicados | Hoje reconhecido? |
|---|---|---|
| `sdd-fluxo-e-portao.md` | `cfee9d39` (5.0.0 a 5.2.0-beta); `ef71a944` (5.2.1-beta a 5.3.0-beta); `b6de66b5` (`main`, sem tag) | `ef71a944` **não** |
| `sdd-arquitetura.md`, `sdd-codigo-e-testes.md`, `sdd-reuso-e-duplicacao.md`, `sdd-seguranca.md` | um só, igual da 5.0.0 à `main` | sim |
| `sdd-frontend-e-ux.md` | `4072595f` (`main`, sem tag) | sim (template atual) |
| `sdd/.metrics/schema.json` | `31fc36e2` (5.0.0); `75bb3992` (5.1.0-beta à `main`) | sim; o `75bb3992` só por ser o atual |

Nenhum desses templates usa diretiva `{{ }}`: o arquivo gravado é igual ao template.

## Comportamento esperado

1. Rule `sdd-*` ou `schema.json` igual, a menos de CRLF e LF, a um texto que o forge publicou **para aquele caminho** conta como intocada: é atualizada, sem aviso e sem `.novo`.
2. Arquivo com qualquer outra diferença continua preservado, com aviso e `<nome>.novo.<ext>`. O texto publicado de uma rule colocado no caminho de outra conta como edição.
3. `forge update`, `forge update --dry-run` e `forge doctor` usam a mesma decisão (`arquivoDoForge`).
4. Os textos publicados ficam numa tabela de sha256 por caminho, no padrão de `prGuardPublicados`. Os textos já cobertos por `v50Table` não se repetem nela (`DUP-06`).
5. Um teste reprova quando um template gerenciado muda, ou um novo aparece, sem o sha256 registrado em `v50Table` ou na tabela. A linha de um texto que saiu em tag nunca é removida.
6. Link simbólico no destino continua sem ser seguido nem adotado.

## Modelo do módulo

**Enxuto** (`ARQ-11`): uma tabela e uma consulta em `internal/scaffold`, mais testes. Sem pacote, comando, flag ou estado novo.

## Decisões do projeto aplicadas

- feat-118-04: rules `sdd-*` e `schema.json` são atualizados quando intocados e preservados com `.novo` quando editados. Mantida; muda só o que conta como intocado.
- fix-118-01: adoção por igualdade sha256 com o que o forge publicou. Mesmo padrão aqui.
- fix-118-04: CRLF x LF não é edição (`internal/eol`).
- ADR-0010 (adoção de arquivos gerados pelo scaffold): rules de outros nomes seguem do usuário.
- `TST-02`: contrato do `update` com teste no mesmo PR.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| tabela de textos publicados | `internal/scaffold/pr_guard_script.go` (`prGuardPublicados`) | sha256 para versão | **estender** o padrão | a chave precisa do caminho; a tabela do guard não muda |
| textos da 5.0 | `internal/scaffold/instrucao.go` (`v50Table`, `renderV50`) | sha256 e conteúdo embutido | **reusar** sem repetir | `DUP-06` |
| decisão de preservar | `regras.go` (`arquivoDoForge`), usada por `decideDestino` e `PlanoRegras` | ponto único | **estender** | update, dry-run e doctor herdam |
| comparação sem CRLF | `internal/eol` | `LF`, `Iguais` | **reusar** | `DUP-04` |
| textos publicados para teste | `testdata/guard-publicado/` | fixtures por tag | **reusar** o padrão | os testes não dependem das tags do git |

## Arquivos que toca

- `internal/scaffold/regras.go` e um arquivo de teste novo em `internal/scaffold`.
- `internal/scaffold/testdata/regras-publicadas/`: o texto `ef71a944`, copiado da tag `v5.3.0-beta`.

## Impacto e riscos

- Quem copiou de propósito um texto antigo publicado passa a recebê-lo atualizado.
- O teste do item 5 exige a linha nova a cada mudança de template. Ele não impede que alguém **apague** a linha de um texto antigo: isso é coberto por fixture só para o texto já publicado e hoje diferente do atual (`ef71a944`). Os textos que são o atual ganham fixture quando forem substituídos.
- Texto registrado que mudar de novo antes de sair em tag pode ser trocado na tabela.
- Binários antigos não mudam: o ganho vale para o update feito com a versão que levar o fix.

## Dependências novas

Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

Rules `sdd-codigo-e-testes.md`, `sdd-fluxo-e-portao.md`, `sdd-reuso-e-duplicacao.md`, `sdd-seguranca.md`.
IDs: `ARQ-03`, `ARQ-05`, `ARQ-11`, `COD-05`, `DUP-02`, `DUP-04`, `DUP-06`, `SEG-02`, `SEG-07`, `TST-01`, `TST-02`, `TST-03`, `TST-04`, `TST-05`, `FLX-01`, `FLX-06`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
T='^(TestRulePublicadaIntocadaEAtualizada|TestRulePublicadaMesmaDecisaoNoDryRun|TestTemplatesGerenciadosEstaoRegistrados|TestTextosPublicadosSeguemReconhecidos)$'
[ "$(go test ./internal/scaffold -list "$T" | grep -o '^Test' | wc -l)" -eq 4 ]
go test ./internal/scaffold -run "$T" -count=1
go test ./internal/scaffold -run '^(TestRuleEditadaFicaIntocadaEGeraNovo|TestSchemaEditadoFicaIntocado|TestRegrasComCRLFNaoViramEditadas|TestRuleDoUsuarioNuncaEMexida)$' -count=1
# negativo: rule publicada com edição continua preservada com .novo, e template mudado sem registro é apontado
N='^(TestRulePublicadaEditadaContinuaPreservada|TestTemplateMudadoSemRegistroEApontado)$'
[ "$(go test ./internal/scaffold -list "$N" | grep -o '^Test' | wc -l)" -eq 2 ]
go test ./internal/scaffold -run "$N" -count=1
go test ./internal/scaffold ./internal/doctor ./cmd/forge-sdd -count=1
go vet ./...
go test ./...
```

O que os testes novos conferem:

- `TestRulePublicadaIntocadaEAtualizada`: o texto da 5.3.0-beta, em LF e em CRLF, vira o template atual, sem `.novo`.
- `TestRulePublicadaMesmaDecisaoNoDryRun`: `PlanoRegras` e `PlanoDoUpdate` marcam atualizar/reescrever e não gravam nada.
- `TestRulePublicadaEditadaContinuaPreservada`: texto publicado com uma linha a mais, ou no caminho de outra rule, fica intacto e gera `.novo`.
- `TestTemplatesGerenciadosEstaoRegistrados`: todo template gerenciado está registrado e não usa diretiva.
- `TestTemplateMudadoSemRegistroEApontado`: a mesma verificação aponta um template alterado e um novo.
- `TestTextosPublicadosSeguemReconhecidos`: cada fixture de `testdata/regras-publicadas/` continua na tabela.

## Fora do escopo

- Nota de release e mudança de versão.
- Guard de PR, instruções raiz, skills e comandos.
- Mesclar o texto do usuário com o novo.
- Réplica na linha 6.0.
