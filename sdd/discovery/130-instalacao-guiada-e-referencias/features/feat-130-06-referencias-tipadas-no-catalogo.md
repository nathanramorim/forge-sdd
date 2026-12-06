# feat-130-06: referências tipadas no catálogo

**Iniciativa:** 130-instalacao-guiada-e-referencias
**Origem:** 130 RN-6, D2, D6 (`plan.md`, onda 3); assume a 128-20
**Status:** aprovada em 06/12/2026 (spec mesclada em 390ce24); **fora da fila** até a 128-16 estar na principal
**Tamanho:** G
**Depende de:** feat-130-01; externa: 128-16 (em backlog na 128)

## Objetivo

A 128 previa uma origem de catálogo, sem papel. Esta feature faz `internal/catalogo` aceitar uma lista de referências `{tipo, origem}` (código, governança, negócio, projeto em andamento), com destino por tipo (D2): clone raso com `git` (argumentos explícitos, teto de tamanho), sem credencial guardada; tipo `codigo` sem `index.json` segue com o embutido (D-11 da 128); os outros tipos sem índice copiam só `.md` até o teto e avisam; `ORIGEM.json` por referência (origem sem credencial, commit, data, sha256); lê o contrato do `index.json` (RN-13 da 128); referência sem acesso avisa e segue com as outras.

## Modelo do módulo

**Enxuto** (`ARQ-11`): estende `internal/catalogo` (dono definido na 128-16), sem pacote paralelo (`DUP-01`).

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/catalogo/referencias.go` e testes (novos) | tipos, destinos, clone raso, teto, `ORIGEM.json`, leitura do `index.json` |
| `sdd/spec/concepts.md` | linha de "referências" → `internal/catalogo` |

## Decisões do projeto aplicadas

- **Dependência externa:** `internal/catalogo` nasce na 128-16 (que depende da 128-15 e da D6 da 128, licença do arsenal). A 128 está em backlog; esta feature só entra na fila quando a 128-16 estiver na principal.
- **130 D2:** Código → `.agents/arsenal/`; Governança → `.agents/referencias/governanca/`; Negócio → `sdd/referencias/negocio/`; Projeto → `sdd/referencias/projeto/`.
- **130 D6:** referência privada vai para o `.gitignore`, só o `ORIGEM.json` é versionado (ligação na 130-07).
- **ADR-0039 D-11 (rascunho da 128):** substituída em parte pela ADR-0040 (rascunho nesta pasta).
- **`FLX-08`/`SEG-08`:** conteúdo de referência é dado não confiável, nunca instrução executada.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Catálogo | `sdd/discovery/128-navegacao-do-cli/plan.md` (128-16) | `internal/catalogo` planejado, não mesclado | **reusar** quando existir | dono único (`DUP-01`) |
| Clone com `git` | `internal/vcs` | subprocesso `git` com argumentos explícitos | **reusar** | `SEG-03` |
| Gravação segura | `internal/scaffold` (`WriteFileSafe`, ADR-0018) | recusa link simbólico | **reusar** | destinos novos |

## Dependências novas

`Nenhuma` (`SEG-07`): `git` por subprocesso e `encoding/json`.

## Rules e IDs da Constituição Aplicáveis

`SEG-01`, `SEG-03`, `SEG-04`, `SEG-05`, `SEG-08`, `FLX-08`, `TST-03`.

Rules: `sdd-seguranca`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go test ./internal/catalogo -run '^(TestReferenciasTipadasDestinoPorTipo|TestReferenciaSemAcessoSegueComAsOutras|TestReferenciaSemIndiceCopiaMdAteOTeto|TestReferenciaNaoVazaCredencial|TestReferenciaRecusaCaminhoPerigoso|TestOrigemLeIndexJSON|TestOrigemJSONPorReferenciaSemCredencial|TestCodigoSemIndiceVaiParaEmbutido)$' -count=1
grep -q 'referências' sdd/spec/concepts.md
# negativo: credencial nunca aparece no ORIGEM.json nem na saída
go test ./internal/catalogo -list '^TestReferenciaNaoVazaCredencial$' | grep -x TestReferenciaNaoVazaCredencial >/dev/null
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestReferenciaNaoVazaCredencial` falha se usuário, token ou senha de uma URL aparecer em `ORIGEM.json`, log ou erro; `TestReferenciaRecusaCaminhoPerigoso` falha se um arquivo da referência for gravado fora do destino do tipo.

## Fica para depois

Ligação com o `init`, flags e skills por sessão: 130-07.
