# feat-110-01: a sessão interativa grava tokens reais, lidos da transcrição do Claude Code

**Iniciativa:** 110-estimativa-de-tokens
**Origem:** atualização de 02/12/2026 da `discovery.md` (decisão 3, aprovada em 02/12/2026)
**Status:** spec aprovada (Aprovação da spec em 02/12/2026)
**Tamanho:** M
**Depende de:** nenhuma

## Problema

Das 244 sessões em `sdd/.metrics`, nenhuma tem `medicao: real`. O worker do pipeline já grava o real (`cmd/forge-sdd/worker.go:98-111`), mas a Discovery e o modo chat (subagentes) gravam pelo `forge session record` sem tokens, e o CLI estima por bytes (`session.go:83-95`). Sem dado real, a régua (feat-110-02) mostra só estimativa sobre estimativa, e a calibração (feat-110-04) não tem base. O Claude Code já guarda, por mensagem, `usage` e `model` na transcrição local (`~/.claude/projects/<slug>/<sessão>.jsonl`). Esta feature lê só esses contadores.

## Regras

- **R1** Nova flag `forge session record --transcricao <arquivo|auto>`. Com `auto`, procura em `~/.claude/projects/<slug do diretório do projeto>/` o `.jsonl` mais recente.
- **R2** Lê só `timestamp`, `message.model` e `message.usage` (`input_tokens`, `output_tokens`, `cache_read_input_tokens`, `cache_creation_input_tokens`). O decodificador usa um tipo com esses campos e nunca guarda, imprime nem grava texto da conversa (`SEG-05`).
- **R3** Sem dupla contagem: um cursor em `.forge/runtime/transcricao-cursor.json` (por arquivo, último `uuid` contado, gravação atômica) faz cada registro somar só as mensagens novas desde o registro anterior.
- **R4** Com leitura válida: grava `tokens_*`, `tokens_cache_*`, `model` (o mais frequente no trecho) e `medicao: real`. Flags de token passadas à mão vencem a transcrição.
- **R5** Arquivo ausente, ilegível, sem `usage` ou com formato desconhecido: grava como hoje (estimado), avisa no stderr `transcrição não lida (<motivo>); tokens estimados` e sai com código 0. A telemetria nunca bloqueia o comando.
- **R6** Caminho resolvido (com `EvalSymlinks`) fora de `$HOME/.claude/projects/` é recusado com erro (`SEG-02`); `--dry-run` não grava o cursor (`ARQ-05`).
- **R7** Subagentes: se existir a pasta de transcrições dos subagentes da mesma sessão, soma também; se não existir, avisa uma vez. **Formato do Claude Code sem contrato:** o adaptador é isolado e a primeira task confere, só pelas chaves, um arquivo real.
- **R8** As referências `/discovery`, `/nova-feature`, `/novo-fix` e o `/implementar` no modo chat passam a chamar `--transcricao auto` quando o agente é o Claude; os outros agentes seguem como hoje.

## Modelo do módulo

**Enxuto** (`ARQ-11`): adaptador puro de leitura em `internal/monitor`; `cmd/` só liga a flag.

| Arquivo | Mudança |
|---|---|
| `internal/monitor/transcricao.go` (novo) | `LerUsoDaTranscricao(caminho string, desde string) (JobUsage, string, error)`, `LocalizarTranscricao(home, projeto string) (string, error)` |
| `internal/monitor/transcricao_cursor.go` (novo) | `LerCursor`, `GravarCursor` (usa `internal/atomico`) |
| `cmd/forge-sdd/session.go` | flag `--transcricao`; aplica R4 e R5 |
| `.agents/skills/sdd-concepcao/references/{discovery,nova-feature,novo-fix}.md`, `.agents/skills/sdd-build/references/implementar.md` e templates em `internal/scaffold/templates/` | passo de telemetria com `--transcricao auto` (Claude) |
| golden do `--help` e das skills | atualizados |

## Decisões do projeto aplicadas

- **ADR-0014 / feat-90-02:** `real` e `estimado` nunca se misturam sem rótulo.
- **Decisão 3 da leitura de 02/12 (aprovada em 02/12/2026):** flag nova e leitura fora do projeto, só contadores.
- `DUP-01`: o uso de tokens continua com dono único em `internal/monitor` (mesmo `JobUsage` de `ParseJobUsage`).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Uso real de job | `monitor.ParseJobUsage` (`internal/monitor/usage.go:57`) | lê o `result` do stream-json | reusar o tipo `JobUsage` | mesma forma de saída |
| Estimativa por bytes | `EstimateSessionUsage` (`usage.go:130`) | fallback atual | manter como R5 | sem regressão |
| Gravação atômica | `internal/atomico` | serve | reusar | cursor |
| Telemetria pelo hook | PR #297 `forge-painel/hooks/lib/telemetria.ts` | grava real sem campo novo | só referência | a 6.0 não entra |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-04`, `ARQ-05`, `ARQ-11`, `COD-03`, `DUP-01`, `DUP-02`, `SEG-01`, `SEG-02`, `SEG-05`, `SEG-07`, `TST-01`, `TST-03`, `TST-04`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/monitor -run 'TestTranscricao' -count=1
go test ./internal/monitor -list 'TestTranscricaoSomaUsageEModelo' | grep -F 'TestTranscricaoSomaUsageEModelo'
go test ./internal/monitor -list 'TestTranscricaoCursorNaoContaDuasVezes' | grep -F 'TestTranscricaoCursorNaoContaDuasVezes'
go test ./cmd/forge-sdd -run 'TestSessionRecord' -count=1
# negativo: cada teste abaixo existe e falha no caso proibido
go test ./internal/monitor -list 'TestTranscricaoNuncaGuardaTexto' | grep -F 'TestTranscricaoNuncaGuardaTexto'
go test ./internal/monitor -list 'TestTranscricaoForaDeClaudeProjectsRecusa' | grep -F 'TestTranscricaoForaDeClaudeProjectsRecusa'
go test ./cmd/forge-sdd -list 'TestSessionRecordTranscricaoInvalidaEstimaESaiZero' | grep -F 'TestSessionRecordTranscricaoInvalidaEstimaESaiZero'
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`), com fixtures em `t.TempDir` (`TST-04`):** `TestTranscricaoNuncaGuardaTexto` usa uma transcrição com `SEGREDO-123` no conteúdo e falha se a string aparecer no JSON gravado, no stdout ou no stderr. `TestTranscricaoForaDeClaudeProjectsRecusa` falha se um caminho fora (ou um link simbólico que sai) for aceito. `TestSessionRecordTranscricaoInvalidaEstimaESaiZero` falha se o JSON quebrado gerar código diferente de 0, `medicao: real` ou ausência do aviso. `TestTranscricaoCursorNaoContaDuasVezes` falha se dois registros seguidos somarem a mesma mensagem.
