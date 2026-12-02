# feat-111-01: visão geral da esteira no navegador

**Iniciativa:** 111-painel-de-metricas
**Origem:** `plan.md`, P-00 (bootstrap) e tasks 111-01, 111-02 (só a fila), 111-04, 111-05, 111-07 e 111-11
**Repositório:** `forge-sdd-metricas` (privado; o dono cria antes). Os critérios rodam na raiz desse repositório.
**Status:** Aprovação da spec pendente (aguarda o repositório do painel); proposta no PR #383
**Tamanho:** L
**Depende de:** o dono criar o repositório privado (decisão pendente 2). Não depende da 109.

## Problema

Hoje o dono só sabe o estado das iniciativas pelo `forge status` no terminal ou lendo arquivos. Esta é a primeira fatia do painel, de ponta a ponta: `forge-metricas gerar` lê a fila, `forge-metricas abrir` mostra uma página local com as iniciativas ativas, de backlog e entregues, e as tasks por estado (inclusive `merged`). Roda direto pelo binário do módulo; a chamada `forge metricas` vem na feat-111-05.

## Regras de negócio

- RN-2 e RN-3: todo número mostra `n` e a origem; linha ilegível é contada e mostrada ("3 linhas ilegíveis"), nunca descartada.
- RN-4 e RN-5: só lê arquivos públicos do core (decisão 2 do Gate) e só escreve em `.forge/modulos/metricas/`; nenhuma requisição de rede, nenhuma CDN.
- "Concluída" segue a regra única do core: `approved`, `merged` e os legados `completed` e `done`. Iniciativa: entregue, backlog ou ativa, com o mesmo critério. Como o módulo não importa o core, a regra é copiada e travada por teste de paridade com fixtures.
- Lê os dois layouts da fila: `queue.json` e `state/<sid>.json` (campo `escrito_por` ignorado).
- As outras abas aparecem com "sem registro ainda".

## Modelo do módulo

**Completo** (`ARQ-11`): `internal/esquema` (`forge-metricas/1`), `internal/fonte` (leitor da fila com versão do layout), `internal/gerar`, `cmd/forge-metricas`, `painel/` (`index.html`, `assets/css`, `assets/js`).

**Bootstrap (P-00):** forge-sdd na versão estável mais recente conferida no dia (tag `latest` do npm e release `Latest` do GitHub), `forge-sdd init --yes --agent claude --name forge-sdd-metricas --stack go --lang pt-BR`, CI com `go test ./...`, `LICENSE` conforme o dono, README com plano mostrado ao dono antes de gravar.

## Decisões do projeto aplicadas

- **Gate 1 da 111 (20/11):** nome `forge metricas`, leitura de arquivos na v0, onda 1 com Visão geral, repositório privado.
- **ADR-0011:** "painel" já é o painel do terminal; o comando é `metricas`.
- **ADR-0019:** a Edição Missões não é fonte de design; tokens de `docs/index.html:13-36` (`:root` da LP).
- **ADR-0018:** gravação segura do `data/`.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Regra de concluída | `internal/queue/mesclada.go:22` (`Concluida`, 119-01a, #376) | entregue no core | copiar a regra e travar com paridade (Go proíbe importar `internal/`) |
| Classificação da iniciativa | `internal/pipeline/classificar.go` (119-01a) | entregue | mesma regra no painel |
| Status `merged`, `pr`, `merged_at` | 104-20a (#352) | entregue | mostrar |
| Estado por feature | 106-07a (#169), `escrito_por` (104-21b) | entregue (a 111-11 antiga esperava isso) | ler já na v0 |
| Teste de HTML | `internal/scaffold/pipeline_scaffold_test.go` (leitura estática em Go) | padrão | reusar a técnica |

## Dependências novas

Nenhuma (só stdlib).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-04`, `ARQ-05`, `ARQ-11`, `DUP-01`, `DUP-04`, `SEG-01`, `SEG-02`, `SEG-05`, `TST-03`, `TST-04`, `UXI-04`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
# raiz do repositório forge-sdd-metricas
go build ./... && go vet ./...
go test ./... -list 'TestFilaClassificaComORegraDoCore' | grep -F 'TestFilaClassificaComORegraDoCore'
go test ./... -list 'TestLeQueueJsonEStateSid' | grep -F 'TestLeQueueJsonEStateSid'
go test ./... -list 'TestGerarEhIdempotente' | grep -F 'TestGerarEhIdempotente'
go test ./... -list 'TestHTMLTemLandmarksECaption' | grep -F 'TestHTMLTemLandmarksECaption'
go test ./... -list 'TestTokensCSSIgualAosValoresDaLP' | grep -F 'TestTokensCSSIgualAosValoresDaLP'
go test ./... -count=1
# negativo: linha ruim não some, painel não chama a rede, dry-run não grava
go test ./... -list 'TestLinhaRuimEContadaNaoDescartada' | grep -F 'TestLinhaRuimEContadaNaoDescartada'
go test ./... -list 'TestSemURLExternaNoPainel' | grep -F 'TestSemURLExternaNoPainel'
go test ./... -list 'TestGerarDryRunNaoGrava' | grep -F 'TestGerarDryRunNaoGrava'
go test ./... -run 'TestLinhaRuimEContadaNaoDescartada|TestSemURLExternaNoPainel|TestGerarDryRunNaoGrava' -count=1
```

**Teste negativo (`TST-03`):** fixtures em `testdata/` com `queue.json` truncado; `TestLinhaRuimEContadaNaoDescartada` falha se a contagem de ilegíveis não aparecer em `data/`. `TestSemURLExternaNoPainel` falha com qualquer `http://` ou `https://` em `src`, `href` ou `@import`.
