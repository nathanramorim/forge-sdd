# feat-110-04: `forge estimar --calibracao` mede o erro da régua

**Iniciativa:** 110-estimativa-de-tokens
**Origem:** onda 3 do `plan.md` (E-11, E-12), sem depender de evento da 109
**Status:** spec aprovada (Aprovação da spec em 02/12/2026)
**Tamanho:** S
**Depende de:** feat-110-03

## Problema

Uma régua que não mede o próprio erro vira palpite. O Gate 1 de 20/11 pediu o histórico estimado x real e a meta de erro. Com `estimativa.md` congelada (feat-110-03) e as sessões em `sdd/.metrics`, o erro pode ser calculado na hora, sem arquivo de estado novo.

## Regras

- **R1** `forge estimar --calibracao` lê todo `estimativa.md` congelado em `sdd/discovery/*` e `sdd/archive/discovery/*` e, para cada feature com sessões, compara a mediana estimada com o real gasto (soma das sessões da feature, por `monitor.BelongsToInitiative` e caminho da spec).
- **R2** Erro relativo por feature: `|real − estimado| / real`. Saída: n de features avaliadas, erro mediano, e as 5 maiores diferenças. `--json` dá o mesmo.
- **R3** Só sessões `medicao: real` contam como "real". Feature que só tem sessões estimadas aparece como `sem medição real` e fica fora do erro (RN-2).
- **R4** Rótulo da régua (decisão 5): `calibrando` até 15 features avaliadas com medição real; depois, `calibrada` se o erro mediano ≤ 40 %, senão `fora da meta (erro mediano N %)`. A meta é revisável.
- **R5** `forge estimar` e `forge estimar <iniciativa>` passam a mostrar o rótulo de R4 na última linha.
- **R6** Somente leitura: nenhum arquivo criado ou alterado.

## Modelo do módulo

**Enxuto** (`ARQ-11`).

| Arquivo | Mudança |
|---|---|
| `internal/estimativa/calibracao.go` (novo) | `Calibrar(estimativas []Estimativa, sessoes []monitor.SessionMetrics) Calibracao`, `Rotulo(c Calibracao) string` |
| `cmd/forge-sdd/estimar.go` | flag `--calibracao`; rótulo nas outras saídas |

## Decisões do projeto aplicadas

- **Gate 1 de 20/11:** histórico estimado x real; meta de erro (RN-2, RN-3).
- **Decisão 5 da leitura de 02/12 (aprovada em 02/12/2026):** a unidade da meta é a feature.
- `DUP-01`: sem arquivo de histórico novo; a fonte é `estimativa.md` mais `sdd/.metrics`.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Sessões por iniciativa | `monitor.BelongsToInitiative` (`internal/monitor/usage.go:198`), `ReadSessions` (`:228`) | filtro pronto | reusar | `DUP-01` |
| Estimativa congelada | `estimativa.Ler` (feat-110-03) | bloco json | reusar | fonte única |
| Histórico em arquivo | proposta de 20/11 (`.forge/modulos/estimar/historico.jsonl`) | não existe | **não criar** | calcular na hora evita estado |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-11`, `COD-01`, `DUP-01`, `DUP-02`, `SEG-07`, `TST-01`, `TST-03`, `TST-04`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/estimativa -list 'TestCalibraErroMedianoPorFeature' | grep -F 'TestCalibraErroMedianoPorFeature'
go test ./internal/estimativa -list 'TestRotuloCalibrandoAteQuinze' | grep -F 'TestRotuloCalibrandoAteQuinze'
go test ./internal/estimativa -run 'Calibr|Rotulo|Estimado' -count=1
go test ./cmd/forge-sdd -run 'Estimar|Calibracao' -count=1
# negativo: cada teste abaixo existe e falha no caso proibido
go test ./internal/estimativa -list 'TestEstimadoNaoContaComoReal' | grep -F 'TestEstimadoNaoContaComoReal'
go test ./cmd/forge-sdd -list 'TestCalibracaoNaoGravaNada' | grep -F 'TestCalibracaoNaoGravaNada'
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestEstimadoNaoContaComoReal` falha se uma feature só com sessões `estimado` entrar no erro mediano ou no n avaliado. `TestRotuloCalibrandoAteQuinze` falha se 14 features com erro 0 % já derem `calibrada`. `TestCalibracaoNaoGravaNada` falha com qualquer arquivo novo ou alterado no `t.TempDir`.
