# feat-110-05: a estimativa diz quanto do limite semanal a feature deve gastar

**Iniciativa:** 110-estimativa-de-tokens
**Origem:** pedido do dono (previsibilidade contra o limite semanal de uso); referência na 6.0 parada (PR #297, `janelas.ts`)
**Status:** spec aprovada em 02/12/2026, **fora da fila** até a conferência da fonte do limite semanal (decisão 4)
**Tamanho:** M
**Depende de:** feat-110-01, feat-110-03

## Problema

O dono bate no limite semanal. Tokens não dizem quanto do limite uma feature leva: o limite é medido em percentual pelo próprio Claude Code, e a relação entre tokens e esse percentual muda com o modelo e o cache. A 6.0 parada leu `rateLimits` (`kind`, `percentUsed`, `resetsAt`) das janelas de 5 h e 7 d. Se essa fonte estiver disponível e estável fora da 6.0, dá para gravar o percentual no início e no fim de cada sessão e converter a faixa de tokens da feature em "≈ X–Y % do limite semanal".

## Regras

- **R0 (pré-condição, primeira task)** Conferir, num arquivo real e só pelas chaves, de onde o Claude Code atual expõe o percentual da janela de 7 d a um processo local (entrada da status line ou hook) e se o formato bate com o da 6.0. Se não houver fonte estável, a feature para aqui e o resultado volta ao dono.
- **R1** Campos opcionais e aditivos no esquema da sessão: `janela_7d_inicio`, `janela_7d_fim` (percentual, 0 a 100) e `janela_7d_renova` (RFC 3339). Sessão antiga, sem os campos, continua válida; `sdd/.metrics/schema.json` ganha os campos sem mudar os existentes.
- **R2** A gravação vem da mesma fonte que a feat-110-01 usa (`--transcricao` ou a entrada que R0 indicar); nunca do agente declarando o número.
- **R3** Sessão em que a janela renovou no meio (`janela_7d_renova` entre início e fim) fica fora da conversão e é contada como descartada.
- **R4** Conversão: a régua calcula, por modelo, a mediana de "pontos percentuais por 100 mil tokens (entrada+saída)" com as mesmas regras de n (RN-2). `forge estimar <iniciativa>` ganha a coluna `LIMITE SEMANAL` com a faixa em pontos percentuais, ou `sem estimativa`.
- **R5** O texto sempre diz `percentual informado pelo Claude Code; o forge não conhece o limite em tokens`. Só o Claude tem essa coluna; outros agentes: `não disponível`.
- **R6** Nada sai da máquina (RN-6); só o percentual e a data são gravados.

## Modelo do módulo

**Enxuto** (`ARQ-11`).

| Arquivo | Mudança |
|---|---|
| `internal/monitor/session_record.go`, `sdd/.metrics/schema.json` e template do schema | campos opcionais de R1 |
| `internal/monitor/transcricao.go` ou adaptador indicado em R0 | leitura do percentual |
| `internal/estimativa/limite.go` (novo) | `PontosPor100k(sessoes) map[string]Resultado`, conversão de R4 |
| `cmd/forge-sdd/estimar.go` | coluna `LIMITE SEMANAL` |

## Decisões do projeto aplicadas

- **Decisão 4 da leitura de 02/12 (aprovada em 02/12/2026):** só entra se R0 confirmar a fonte.
- **ADR-0009 (tokens por janela):** a janela de contexto do painel é outra coisa; aqui é a janela de uso da assinatura. Não muda o ADR.
- **Gate 1 de 20/11:** RN-2 (sem número inventado), RN-6 (dado local).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Percentual da janela | PR #297 `.agents/plugins/forge-painel/hooks/lib/janelas.ts` | `rateLimits` com `percentUsed` e `resetsAt` | só referência para R0 | a 6.0 não entra |
| Teto por janela | ADR-0029 (proposta, só no PR #297) | despacho cai para 1 par acima de 85 % | fora daqui | consumidor futuro |
| Esquema da sessão | `internal/monitor/session_record.go:15-41` | campos opcionais com `omitempty` | estender | aditivo |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-11`, `COD-03`, `DUP-01`, `DUP-02`, `SEG-01`, `SEG-05`, `SEG-07`, `TST-01`, `TST-03`, `TST-04`, `GOV-01`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/estimativa -list 'TestPontosPor100kPorModelo' | grep -F 'TestPontosPor100kPorModelo'
go test ./cmd/forge-sdd -list 'TestEstimarMostraLimiteSemanal' | grep -F 'TestEstimarMostraLimiteSemanal'
go test ./internal/monitor -list 'TestSessaoAntigaSemJanelaContinuaValida' | grep -F 'TestSessaoAntigaSemJanelaContinuaValida'
go test ./internal/estimativa ./internal/monitor -count=1
go test ./cmd/forge-sdd -run 'Estimar|SessionRecord' -count=1
# negativo: cada teste abaixo existe e falha no caso proibido
go test ./internal/estimativa -list 'TestJanelaRenovadaNoMeioFicaFora' | grep -F 'TestJanelaRenovadaNoMeioFicaFora'
go test ./internal/estimativa -list 'TestLimiteSemAmostraNaoInventaNumero' | grep -F 'TestLimiteSemAmostraNaoInventaNumero'
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestJanelaRenovadaNoMeioFicaFora` falha se uma sessão com `inicio` 90 % e `fim` 5 % (renovou) entrar na conversão. `TestLimiteSemAmostraNaoInventaNumero` falha se um modelo com 4 sessões mostrar faixa. `TestSessaoAntigaSemJanelaContinuaValida` falha se um JSON de sessão de 5.3.6 for recusado ou regravado com os campos novos.
