# feat-131-04: o roteiro real do Copilot no PC

**Iniciativa:** 131-copilot-de-ponta-a-ponta
**Origem:** 131 RN-3, RN-5 (`plan.md`, onda 3; `criteria.md`, "Roteiro real no PC")
**Status:** aprovada em 06/12/2026 (spec mesclada em 8838910)
**Tamanho:** P
**Depende de:** feat-131-03 (usa a 130-01 se estiver mesclada)

## Objetivo

Nada do Copilot rodou de ponta a ponta. Esta feature entrega `scripts/copilot-e2e.sh --forge <binário>`, que o dono roda no PC (131-05): cria um projeto em `mktemp -d` (ou usa a pasta do sandbox da 130-01), roda `init --yes --agent copilot`, escreve uma spec mínima e sobe `up --builder copilot --reviewer copilot` com e sem tmux. Grava a versão do `copilot`, o JSONL bruto do worker e a saída de erro em `$TMPDIR/forge-copilot-e2e/`. Nunca grava token.

## Modelo do módulo

**Enxuto** (`ARQ-11`): script em `scripts/`, fora do binário; teste Go em `scripts/` que só valida a montagem, sem rede.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `scripts/copilot-e2e.sh` (novo) | `--forge <binário>` obrigatório; `--dir <pasta>` opcional (sandbox da 130-01); `--sem-tmux`; `--so-montar` (só monta o projeto, sem chamar o `copilot`, usado pelo teste); saída em `$TMPDIR/forge-copilot-e2e/` |
| `scripts/copilot_e2e_test.go` (novo) | `TestCopilotE2EMontaProjetoNoTmp` com binário compilado em `t.TempDir()` e `--so-montar` |

### Regras

- Argumentos sempre entre aspas; nada de `eval` (`SEG-03`).
- Não lê, não imprime e não grava `COPILOT_GITHUB_TOKEN`, `GH_TOKEN` nem `GITHUB_TOKEN`; sem login, para com a dica `copilot login` (RN-3).
- Nunca roda dentro do repositório do forge: recusa `--dir` igual à raiz do repositório.

## Decisões do projeto aplicadas

- **ADR-0026:** tmux é opção; o roteiro roda com e sem tmux.
- **130 (spec do PR #418):** com a 130-01 na principal, o roteiro reusa `scripts/forge-dev.sh` e `scripts/sandbox-instalacao.sh um-projeto`; sem ela, binário em `$TMPDIR`.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Teste real do Copilot | busca por `copilot` em `scripts/` | não achei | **criar** | `scripts/copilot-e2e.sh` |
| Binário e sandbox de teste | 130-01 (`scripts/forge-dev.sh`, `scripts/sandbox-instalacao.sh`) | planejados, não mesclados | **reusar** quando existir | `--dir` aceita a pasta do sandbox |
| Teste Go de script | `scripts/ci_local_test.go`, `scripts/lp_deploy_test.go` | padrão de teste de script em `scripts/` | **reusar** | mesmo pacote e estilo |

## Dependências novas

`Nenhuma` no binário (`SEG-07`). Na máquina do dono: `@github/copilot` (Node.js 22+) e login do Copilot.

## Rules e IDs da Constituição Aplicáveis

`SEG-02`, `SEG-03`, `SEG-04`, `SEG-05`, `TST-03`, `TST-04`.

Rules: `sdd-seguranca`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
bash -n scripts/copilot-e2e.sh
go test ./scripts -run '^TestCopilotE2EMontaProjetoNoTmp$' -count=1
# negativo: o script não grava nem imprime token
! grep -nE 'echo .*\$\{?(COPILOT_GITHUB_TOKEN|GH_TOKEN|GITHUB_TOKEN)' scripts/copilot-e2e.sh || exit 1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestCopilotE2EMontaProjetoNoTmp` falha se, com `--so-montar`, o script chamar o `copilot`, escrever fora do `t.TempDir()` ou se algum arquivo em `$TMPDIR/forge-copilot-e2e/` contiver o valor de um token falso posto no ambiente do teste.
