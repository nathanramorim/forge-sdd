# feat-110-02: `forge estimar` mostra a faixa de tokens por papel

**Iniciativa:** 110-estimativa-de-tokens
**Origem:** onda 1 do `plan.md` (E-01 a E-03), refeita no core pela decisão 1 da leitura de 02/12/2026
**Status:** spec aprovada (Aprovação da spec em 02/12/2026)
**Tamanho:** M
**Depende de:** nenhuma

## Problema

O `forge report` soma o que já foi gasto (`cmd/forge-sdd/report.go`), mas ninguém diz quanto uma sessão de cada papel costuma custar. Com 244 sessões, já dá para uma faixa por papel, desde que a régua seja honesta: mostre n, a definição de token, a data do dado e se a medição é real ou estimada. Primeira entrega útil: um comando, sem escrever nada.

## Regras

- **R1** `forge estimar` (sem argumento) imprime uma tabela: `PAPEL | MEDICAO | N | MEDIANA | FAIXA | MODELO MAIS USADO | ROTULO`. Papéis: `discovery` (sessões com bloco `spec` ou concepção), `builder`, `reviewer`, `fix`. `--json` dá a mesma informação.
- **R2** Rótulos por n (RN-2): n < 5 `sem estimativa` (mostra só o observado, sem mediana); 5 ≤ n < 15 `amostra pequena` (mediana e mín–máx); n ≥ 15 mediana e p25–p75.
- **R3** `real` e `estimado` ficam em linhas separadas e nunca são somados. Linha `estimado` leva o texto `estimado pelo forge (bytes), não medido`.
- **R4** A saída sempre diz a definição de token (`entrada+saída`; o cache aparece em coluna própria quando houver) e o intervalo de datas da amostra (RN-3).
- **R5** `MODELO MAIS USADO` só aparece com n ≥ 5 e `outcome: approved`; abaixo disso, `-` (RN-2).
- **R6** Sessões `medicao: resumo` e com tokens zerados ficam fora; a saída diz quantas foram descartadas.
- **R7** Somente leitura: nenhum arquivo criado ou alterado.

## Modelo do módulo

**Enxuto** (`ARQ-11`): pacote novo `internal/estimativa` (regra pura, sem I/O além do leitor existente); `cmd/` só adapta.

| Arquivo | Mudança |
|---|---|
| `internal/estimativa/amostra.go` (novo) | `Amostra(sessoes []monitor.SessionMetrics) map[Celula][]Ponto`; papel por `monitor.NormalizeRole` e pela classificação de sessão |
| `internal/estimativa/regua.go` (novo) | `Faixa(pontos []Ponto) Resultado` (mediana, p25, p75, mín, máx, n, rótulo) |
| `internal/monitor/usage.go` ou `classificacao.go` | recebe `ClassificarSessao`, movida de `cmd/forge-sdd/session.go:250` (`ARQ-01`); `cmd` passa a chamar a de `internal` |
| `cmd/forge-sdd/estimar.go` (novo) | comando `estimar`, `--json`, `--dir` |
| golden do `--help` | atualizado |

## Decisões do projeto aplicadas

- **Decisões 1 e 2 da leitura de 02/12 (aprovadas em 02/12/2026):** core e comando `forge estimar`.
- **Gate 1 de 20/11:** limiares n 5/15 e "nunca número inventado" (RN-2, RN-3).
- **ADR-0014 / feat-90-02:** real e estimado com rótulo, sem mistura.
- `DUP-01`: leitura das sessões só por `monitor.ReadSessions`.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Leitura das sessões | `monitor.ReadSessions` (`internal/monitor/usage.go:228`) | lê e filtra | reusar | `DUP-01` |
| Soma por medição | `SumUsage` (`usage.go:206`) | só soma | não duplicar; a régua calcula faixa | estatística nova |
| Papel | `NormalizeRole` (`tokens.go:63`), `ClassifySessionType` (`cmd/forge-sdd/session.go:250`) | regra em `cmd/` | mover para `internal/monitor` | `ARQ-01` |
| Relatório do passado | `forge report` | tabela por item | não mudar | o `estimar` olha o futuro |
| Resumo `/gastos` | PR #297 `gastos.ts` | soma por estação | não reusar | duplica o `report` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-04`, `ARQ-06`, `ARQ-11`, `COD-01`, `COD-05`, `DUP-01`, `DUP-02`, `SEG-05`, `SEG-07`, `TST-01`, `TST-03`, `TST-04`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/estimativa -list 'TestFaixaMedianaP25P75' | grep -F 'TestFaixaMedianaP25P75'
go test ./internal/estimativa -list 'TestRotuloAmostraPequenaAteQuinze' | grep -F 'TestRotuloAmostraPequenaAteQuinze'
go test ./cmd/forge-sdd -list 'TestEstimarMostraNDefinicaoEDatas' | grep -F 'TestEstimarMostraNDefinicaoEDatas'
go test ./internal/estimativa ./internal/monitor -count=1
go test ./cmd/forge-sdd -run 'Estimar|Report|SessionRecord' -count=1
# negativo: cada teste abaixo existe e falha no caso proibido
go test ./internal/estimativa -list 'TestSemAmostraNaoInventaNumero' | grep -F 'TestSemAmostraNaoInventaNumero'
go test ./internal/estimativa -list 'TestRealEEstimadoNuncaSomados' | grep -F 'TestRealEEstimadoNuncaSomados'
go test ./cmd/forge-sdd -list 'TestEstimarNaoGravaNada' | grep -F 'TestEstimarNaoGravaNada'
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestSemAmostraNaoInventaNumero` falha se uma célula com 4 pontos imprimir mediana ou faixa. `TestRealEEstimadoNuncaSomados` falha se 3 sessões reais e 3 estimadas virarem uma linha com n = 6. `TestEstimarNaoGravaNada` tira a lista de arquivos e os tempos de modificação do `t.TempDir` antes e depois e falha com qualquer diferença.
