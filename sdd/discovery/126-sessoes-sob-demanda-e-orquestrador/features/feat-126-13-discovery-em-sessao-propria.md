# feat-126-13: a Discovery roda em sessão própria e pergunta pelo orquestrador

**Iniciativa:** 126-sessoes-sob-demanda-e-orquestrador
**Origem:** 126 pedido 2, RN-6, RN-9, ADR-0034 D-2, D-6 e D-7; antigas feat-126-05, feat-126-06 e feat-126-08
**Status:** **substituída pela 132-03** (worktree do escritor e isolamento); fila `discovery` no backlog (spec 132, D4); testes mapeados em `criteria.md`, "Substituídas pela 132". Vale com o merge da spec 132; o conteúdo abaixo fica como histórico e não vai à fila.
**Tamanho:** L
**Depende de:** feat-126-01, feat-126-12

## Objetivo

No modo de janelas, a Discovery é a sessão interativa do `lider` e escreve na cópia principal, junto com o que mais estiver aberto. Esta feature dá à Discovery uma fila própria, faz as perguntas dela voltarem ao orquestrador como menu e garante um escritor por cópia de trabalho. No modo chat, a mesma rota já vai a um subagente `pm-architect` em worktree (feat-126-01).

## Modelo do módulo

**Completo** (`ARQ-11`): fila `discovery` no barramento e contrato de resultado.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/bus` | fila e papel `discovery`, job `concepcao` |
| `internal/pipeline/concepcao_job.go` (novo) | resultado `pronto`, `precisa_do_dono` ou `falhou`; `perguntas[]`; `arquivos[]`; campo desconhecido recusado |
| `cmd/forge-sdd/pipeline_pedir.go` (novo) | `forge pipeline pedir` e `responder` (só respostas; não aprova nem mescla) |
| `internal/pipeline/worktree.go` | um escritor por worktree com lock; aviso para sessão aberta à mão |
| inbox | passa ao orquestrador; o caminho antigo continua lido |
| `sdd-concepcao/references/` (job), `sdd-build/references/worker-job.md` | contrato do job e worktree próprio |

### Regras

- Filas, presença e estado só sob a raiz do próprio projeto; nenhum envio por título de janela ou nome de processo.
- Discovery e Builder escrevem em worktree próprio; Reviewer e orquestrador não escrevem arquivo versionado.
- A Discovery abre o PR da spec em draft e pede a Conferência 1; não marca pronto e não mescla.

## Decisões do projeto aplicadas

- **ADR-0034 D-2, D-6 e D-7.**
- **ADR-0007:** a Discovery segue começando por `forge brief`.
- **ADR-0016:** lock por arquivo.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Barramento | `internal/bus` | filas builder e reviewer | **estender** | `DUP-01` |
| Worktree | `worktree.go`, `forge pipeline worktree add` | worktree por task | **reusar** | `DUP-01` |
| Lock | `internal/harness/lock.go` | pronto | **reusar** | `DUP-01` |
| Vínculo da concepção | `concepcao.go` (113-04) | outro conceito (cartão do gestor) | **não misturar** | `DUP-03` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-06`, `SEG-01`, `SEG-02`, `SEG-06`, `SEG-08`, `FLX-01`, `FLX-08`, `DUP-01`, `DUP-03`, `DUP-10`, `TST-02`, `TST-03`.

Rules: `sdd-seguranca`, `sdd-fluxo-e-portao`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/pipeline -list 'TestConcepcaoPerguntaVoltaAoDonoERecusaContratoInvalido' | grep -F 'TestConcepcaoPerguntaVoltaAoDonoERecusaContratoInvalido'
go test ./internal/pipeline -list 'TestUmEscritorPorWorktree' | grep -F 'TestUmEscritorPorWorktree'
go test ./internal/pipeline -list 'TestOrquestradorNaoAlcancaOutroProjeto' | grep -F 'TestOrquestradorNaoAlcancaOutroProjeto'
go test ./internal/pipeline -run 'TestConcepcaoPergunta|TestUmEscritor|TestOrquestradorNaoAlcanca' -count=1
go test ./internal/bus -count=1
# negativo: segundo escritor e outro projeto são recusados
go test ./internal/pipeline -run 'TestUmEscritorPorWorktree|TestOrquestradorNaoAlcancaOutroProjeto' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestConcepcaoPerguntaVoltaAoDonoERecusaContratoInvalido` falha se resultado com campo desconhecido for aceito. `TestUmEscritorPorWorktree` falha se o segundo escritor no mesmo worktree for aceito. `TestOrquestradorNaoAlcancaOutroProjeto` falha se um destino, registro ou job de outra raiz for usado.
