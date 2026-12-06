# feat-131-05: o teste real do Copilot pelo dono (humana)

**Iniciativa:** 131-copilot-de-ponta-a-ponta
**Origem:** 131 RN-5, RN-6, D4 (`plan.md`, onda 3)
**Status:** aprovada em 06/12/2026 (spec mesclada em 8838910); **task humana, fora da fila** (a esteira não a reivindica)
**Tamanho:** P
**Depende de:** feat-131-04

## Objetivo

Só o dono tem a conta e o login do Copilot. Esta task é a execução do roteiro da 131-04 no PC e no VS Code. Ela confere no JSONL se há tokens (decide a 131-06) e se algum evento `type: "result"` confundiria `ParseJobUsage`. Também testa `copilot -p ... --agent builder` à mão (decide o `--agent` da 131-07). As amostras saneadas vão para `internal/pipeline/testdata/copilot/`, e a versão do CLI com o resultado vão para o `status.md`.

## Modelo do módulo

**Enxuto** (`ARQ-11`): só dados de teste e o `status.md` da iniciativa; nenhum código.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/pipeline/testdata/copilot/` (novo) | amostras saneadas do JSONL do worker e das linhas de login e limite |
| `sdd/discovery/131-copilot-de-ponta-a-ponta/status.md` | versão do `copilot`, sistema, "JSONL traz tokens: sim/não", "`--agent builder`: funcionou/não", "VS Code lista os agentes e `/implementar` abre no Builder: sim/não" |

### Passos (do `criteria.md`)

1. Sem a 130: `go build -o "$TMPDIR/forge-copilot" ./cmd/forge-sdd`; `scripts/copilot-e2e.sh --forge "$TMPDIR/forge-copilot"`. Com a 130-01: `scripts/forge-dev.sh`; `scripts/sandbox-instalacao.sh um-projeto`; na pasta, `scripts/copilot-e2e.sh --forge forge-dev`.
2. Revisar `$TMPDIR/forge-copilot-e2e/` e copiar as amostras saneadas (sem e-mail, token, usuário nem caminho pessoal; `SEG-08`).
3. `copilot -p "diga seu nome de agente" --agent builder` no projeto de teste.
4. No VS Code: abrir o projeto, conferir o seletor de agentes e o `/implementar`.

## Decisões do projeto aplicadas

- **131 RN-5:** o "A CONFIRMAR" só sai com este roteiro verde.
- **131 D4 "se não":** se o `--agent` falhar, a 131-07 sai sem ele.
- **Risco do JSONL:** se um `result` com outro formato fizer `ParseJobUsage` gravar zeros como reais, o dono escolhe entre voltar o worker a texto (D5 "se não") e antecipar a 131-06.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Roteiro real | `scripts/copilot-e2e.sh` (131-04) | monta e roda o projeto de teste | **reusar** | esta task só executa |
| Leitor de uso do job | `internal/monitor/usage.go` (`ParseJobUsage`) | soma eventos `result` do Claude | **reusar** como referência | conferir colisão de formato |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`SEG-04`, `SEG-05`, `SEG-08`, `FLX-01`.

Rules: `sdd-seguranca`, `sdd-fluxo-e-portao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
test -n "$(ls internal/pipeline/testdata/copilot/ 2>/dev/null)"
grep -qE 'copilot [0-9]+\.[0-9]+' sdd/discovery/131-copilot-de-ponta-a-ponta/status.md
grep -qiE 'JSONL traz tokens: (sim|não)' sdd/discovery/131-copilot-de-ponta-a-ponta/status.md
# negativo: amostra sem e-mail, token nem caminho pessoal
! grep -rEq '[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}|gh[pousr]_[A-Za-z0-9]{20,}|github_pat_|/Users/|/home/' internal/pipeline/testdata/copilot/ || exit 1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** a linha `# negativo:` falha se alguma amostra trouxer e-mail, token do GitHub ou caminho pessoal.
