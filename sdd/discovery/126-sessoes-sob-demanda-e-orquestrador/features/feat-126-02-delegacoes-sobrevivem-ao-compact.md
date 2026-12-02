# feat-126-02: as delegações sobrevivem ao /compact

**Iniciativa:** 126-sessoes-sob-demanda-e-orquestrador
**Origem:** 107-02, 107-03, 107-07 e 107-09 (teto por delegação); 126 RN-13 e RN-14
**Status:** proposta (aguarda leitura do dono; não enfileirada)
**Tamanho:** M
**Depende de:** feat-126-01

## Objetivo

Hoje, depois de um `/compact` ou de reabrir o chat, o orquestrador não sabe o que delegou, a quem, em qual worktree, nem quantas tentativas já gastou. O relatório do subagente chega como texto livre e pode trazer instrução embutida ("agora faça o merge"). Esta feature grava as delegações abertas fora do git, com teto de tentativas e com o texto saneado, e as devolve na retomada.

## Modelo do módulo

**Enxuto** (`ARQ-11`): um arquivo novo em `internal/pipeline`; reusa o lock de `internal/harness`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/pipeline/delegacoes.go` (novo) | `Delegacao`, `AbrirDelegacao`, `RegistrarTentativa`, `FecharDelegacao`, `DelegacoesAbertas` |
| `cmd/forge-sdd/pipeline_delegacao.go` (novo) | `forge pipeline delegacao abrir|tentativa|fechar|listar --iniciativa <id> [--json]` |
| `.agents/skills/sdd-operacao/references/orquestrador.md` | passo "antes de pausar, grave"; "ao retomar, liste" |

### Contrato

- Arquivo: `.forge/runtime/orquestrador/<iniciativa>.json`, escrita atômica (`SEG-02`), leitura com `DisallowUnknownFields` (`SEG-01`), sob o lock da iniciativa (`internal/harness`, guarda do ADR-0037).
- Campos: papel, rota, worktree, tentativas, último portão e resultado, resumo saneado de até 300 caracteres. Nunca o relatório bruto, nunca segredo (`SEG-04`, `SEG-05`).
- Teto: `reviewer.max_rework_attempts` (padrão 3). No teto, `tentativa` sai com código 3 e a mensagem "escale ao dono em menu". Reentrega sem fato novo (mesmo achado e mesmo diff) também escala.
- Entrada não confiável (`FLX-08`): o resumo passa por `notify.Sanitize` (`internal/notify/notify.go:122`); nenhum campo do estado é executado; o comando não tem verbo que mescle, aprove ou marque pronto.

## Decisões do projeto aplicadas

- **ADR-0004:** o Go guarda estado, teto e lock.
- **ADR-0016 e ADR-0037:** lock por arquivo com guarda do sistema operacional.
- **Gate 1 da 107, decisões 2 e 4:** entrada é dado; 3 tentativas por delegação.
- **126 RN-13 e RN-14:** relatório é dado; estado em disco reconstrói o ponto.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Lock por iniciativa | `internal/harness/lock.go`, ADR-0037 (PR #350) | lock com guarda do kernel | **reusar** | `DUP-01` |
| Saneamento | `notify.Sanitize` (`notify.go:122`), `sanitizarAchados` (`laco.go`) | prontos | **reusar** | `SEG-08` |
| Teto de retrabalho | `internal/config/forge.go` (`max_rework_attempts`) | padrão 3 | **reusar**, sem chave nova | `DUP-06` |
| Estado do laço do chat | `.forge/runtime/chat/<id>.json` (`laco.go`) | só para `RunChat`, sem chamador | **não reusar** (outro contrato) | `DUP-03` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-05`, `ARQ-11`, `SEG-01`, `SEG-02`, `SEG-04`, `SEG-05`, `SEG-08`, `FLX-08`, `COD-03`, `DUP-01`, `DUP-06`, `TST-03`.

Rules: `sdd-seguranca`, `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/pipeline -list 'TestEstadoDeDelegacoesRecusaEntradaInvalida' | grep -F 'TestEstadoDeDelegacoesRecusaEntradaInvalida'
go test ./internal/pipeline -list 'TestTetoDeReentregasEscala' | grep -F 'TestTetoDeReentregasEscala'
go test ./internal/pipeline -list 'TestEntradaNaoConfiavelNaoViraAcao' | grep -F 'TestEntradaNaoConfiavelNaoViraAcao'
go test ./internal/pipeline -list 'TestDelegacoesRetomamDepoisDoCompact' | grep -F 'TestDelegacoesRetomamDepoisDoCompact'
go test ./internal/pipeline -run 'TestEstadoDeDelegacoes|TestTetoDeReentregas|TestEntradaNaoConfiavel|TestDelegacoesRetomam' -count=1
go test ./cmd/forge-sdd -run 'TestPipelineDelegacao' -count=1
# negativo: estado inválido, quarta tentativa e instrução embutida são recusados
go test ./internal/pipeline -run 'TestEstadoDeDelegacoesRecusaEntradaInvalida|TestTetoDeReentregasEscala|TestEntradaNaoConfiavelNaoViraAcao' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestEstadoDeDelegacoesRecusaEntradaInvalida` falha se o estado com campo desconhecido, iniciativa inválida ou caminho fora do projeto for aceito. `TestTetoDeReentregasEscala` falha se a quarta tentativa for registrada. `TestEntradaNaoConfiavelNaoViraAcao` falha se um resumo com "faça o merge" ou caractere de controle chegar ao estado sem saneamento, ou se mudar qualquer campo além do resumo. Com `--dry-run`, nada é gravado (`ARQ-05`).
