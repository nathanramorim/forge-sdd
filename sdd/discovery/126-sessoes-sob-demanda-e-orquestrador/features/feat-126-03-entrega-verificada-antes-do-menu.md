# feat-126-03: a entrega só chega ao dono verificada

**Iniciativa:** 126-sessoes-sob-demanda-e-orquestrador
**Origem:** 107-05 e 107-06 (verificador único, Gate 1 da 107 decisão 3); 126 (antiga feat-126-07, mensagem do `queue review`)
**Status:** proposta (aguarda leitura do dono; não enfileirada)
**Tamanho:** M
**Depende de:** nenhuma

## Objetivo

Hoje o orquestrador pode repassar ao dono o relatório do subagente sem conferir nada. O conferidor sem LLM existe só como script do repositório do forge-sdd (`scripts/validar_entrega.py:9-10`, PR #170), que não vai para os projetos dos usuários e não tem chamador fora do próprio teste. Esta feature cria `forge pipeline verificar`, em Go, como o conferidor único: o orquestrador o roda antes de todo menu de entrega.

## Modelo do módulo

**Enxuto** (`ARQ-11`): um arquivo novo em `internal/pipeline`; reusa `internal/gate` e `internal/vcs`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/pipeline/verificar.go` (novo) | `Verificar(dir string, p ParamsVerificar) (Relatorio, error)` com uma lista de checagens e evidência |
| `cmd/forge-sdd/pipeline_verificar.go` (novo) | `forge pipeline verificar --ponto spec|entrega [--feature <sid>] [--veredito <arq>] [--json]` |
| `scripts/validar_entrega.py` e `scripts/validar_entrega_test.go` | **removidos** se o dono aprovar a decisão 3 (`COD-04`); as checagens passam para o Go |
| `internal/queue/queue.go:534` | a mensagem "task não encontrada na fila" ganha a dica `forge queue review --fora-da-fila --ponto ...` |
| `.agents/skills/sdd-operacao/references/orquestrador.md` | "rode verificar antes do menu; reprovado volta ao subagente" |

### Checagens

- **Ponto `spec`:** seções obrigatórias, IDs de rule existentes, ADRs citadas vigentes, `status.md` até 1 KB, imagem de cada diagrama citado existe.
- **Ponto `entrega` (exige `--feature`):** `forge gate` Camada A; critérios executados (`gate --executar-criterios`); commit existe; branch não é a principal; fila da feature sem task em `queued` ou `building`.
- **Com `--veredito`:** `head_sha` igual ao HEAD, ponto certo e veredito `conforme` (JSON é dado, `FLX-08`).
- **PR:** estado lido pelo adaptador de `internal/vcs`; com VCS `nenhum`, "n/a, sem VCS" e nenhuma chamada a `gh` ou `az`.
- Nenhuma checagem lê o relatório do subagente. Saída 0 conforme, 1 pendência, 2 uso inválido.

## Decisões do projeto aplicadas

- **ADR-0004:** a parte determinística é do Go.
- **`FLX-06`:** Camada A antes da Camada B; o julgamento (o diagrama diz a coisa certa?) segue com o orquestrador.
- **Gate 1 da 107, decisão 3:** um verificador só, sob `forge pipeline` (`ARQ-06` não muda).
- **ADR-0022 e ADR-0023:** parecer preso ao `head_sha`.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Conferidor sem LLM | `scripts/validar_entrega.py` (PR #170) | `--ponto`, `--feature`, `--veredito`; só no repositório; sem chamador | **substituir** pelo Go | `ARQ-04`, `DUP-01`, `COD-04` |
| Portão estático e critérios | `internal/gate`, `forge gate --executar-criterios` (`cmd/forge-sdd/gate.go:105`) | pronto | **reusar** | `FLX-06` |
| Parecer fora da fila | `queue.RegistrarForaDaFila` (`internal/queue/registro.go:62`, PR #329) | pronto | **reusar** na dica | `DUP-01` |
| Adaptador de VCS | `internal/vcs` | pronto | **reusar**; nunca `gh` direto | `SEG-03` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-04`, `ARQ-05`, `ARQ-06`, `ARQ-11`, `SEG-01`, `SEG-03`, `FLX-06`, `FLX-08`, `DUP-01`, `COD-04`, `TST-03`.

Rules: `sdd-arquitetura`, `sdd-seguranca`, `sdd-fluxo-e-portao`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/pipeline -list 'TestVerificarExigePontoEFeature' | grep -F 'TestVerificarExigePontoEFeature'
go test ./internal/pipeline -list 'TestVerificarReprovaEntregaSemCommitOuNaMain' | grep -F 'TestVerificarReprovaEntregaSemCommitOuNaMain'
go test ./internal/pipeline -list 'TestVerificarSemVCSNaoChamaCLI' | grep -F 'TestVerificarSemVCSNaoChamaCLI'
go test ./internal/queue -list 'TestReviewForaDaFilaOrienta' | grep -F 'TestReviewForaDaFilaOrienta'
go test ./internal/pipeline -run 'TestVerificar' -count=1
go test ./internal/queue -run 'TestReviewForaDaFilaOrienta' -count=1
# negativo: entrega sem commit, na principal ou sem --ponto reprova
go test ./internal/pipeline -run 'TestVerificarExigePontoEFeature|TestVerificarReprovaEntregaSemCommitOuNaMain' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestVerificarExigePontoEFeature` falha se `verificar` sem `--ponto`, com ponto desconhecido ou sem `--feature` no ponto `entrega` sair com 0. `TestVerificarReprovaEntregaSemCommitOuNaMain` falha se uma entrega sem commit, na principal ou com veredito de outro `head_sha` passar, mesmo com relatório dizendo "pronto". `TestVerificarSemVCSNaoChamaCLI` falha se, com VCS `nenhum`, o executor falso registrar chamada a `gh` ou `az`.
