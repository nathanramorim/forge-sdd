# Critérios — Iniciativa 110 (régua de estimativa de tokens)

**Versão:** proposta de 02/12/2026 (aguarda a leitura do dono; substitui os critérios de 20/11, que eram do repositório do módulo). Coerente com a seção "Atualização de 02/12/2026" da `discovery.md`, com a nota do `plan.md` e com `features/feat-110-01` a `feat-110-05`.

Legenda dos diagramas: **HUMANO** (dono), **IA** (agentes) e **AUTOMÁTICO** (código, sem LLM). Os diagramas de 20/11 em `diagramas/` mostram a forma "módulo" e serão refeitos se a decisão 1 for "core".

## Restrições (Constitution)
- `ARQ-01` (`cmd/` só adapta; `ClassifySessionType` sai de `cmd/` para `internal/monitor`), `ARQ-02`, `ARQ-04` (só stdlib), `ARQ-05` (`--dry-run` sem disco), `ARQ-06` (comando novo `forge estimar`), `ARQ-11`.
- `SEG-01` (transcrição e `estimativa.md` validados na borda), `SEG-02` (gravação só dentro da iniciativa; transcrição só sob `~/.claude/projects/`), `SEG-05` (só contadores, nunca texto da conversa), `SEG-07`.
- `DUP-01` (uso de tokens com dono único em `internal/monitor`; estatística com dono único em `internal/estimativa`), `DUP-02`, `DUP-10` (skills em `.agents/` e templates).
- `COD-01`, `COD-03`, `COD-05`; `TST-01`, `TST-03`, `TST-04` (sem rede, fixtures em `t.TempDir`); `FLX-01`, `GOV-01`.

## Modelo do módulo
**Enxuto** (`ARQ-11`), **no core** (decisão 1, pendente):
- `internal/monitor`: dono da leitura de uso. Ganha o adaptador da transcrição do Claude Code e o cursor (feat-110-01) e a classificação de sessão movida de `cmd/` (feat-110-02).
- `internal/estimativa` (novo): regra pura. Faz amostra, faixa e rótulos por n (02), estimativa por feature e `estimativa.md` (03), calibração (04) e conversão para o limite semanal (05).
- `cmd/forge-sdd/estimar.go` (novo) e `session.go`: só flags e impressão.

Sem estado novo além do cursor da transcrição (`.forge/runtime/`, fora do git) e do `estimativa.md` da iniciativa. O histórico estimado x real é calculado na hora (04).

## Decisões do projeto aplicadas
- **Gate 1 de 20/11:** RN-2 (sem número inventado), RN-3 (n, definição de token e data sempre), RN-5 (a régua só lê o estado do core), RN-6 (dado local), RN-7 (handoff em menu); limiares n 5/15.
- **ADR-0014 / feat-90-02:** `real` e `estimado` nunca se misturam sem rótulo.
- **ADR-0002:** o estado da iniciativa fica na pasta dela (`estimativa.md`).
- **K-01/K-02 (#165):** o evento `sessao.registrada` e o campo `tool` continuam na onda 5 da 109, fora destas features.
- **Pendentes da leitura de 02/12:** 1 core; 2 `forge estimar`; 3 flag `--transcricao`; 4 verificar a fonte do limite semanal; 5 meta contada em 15 features.

## O que já existe
Reuse Check completo na `discovery.md` ("Atualização de 02/12/2026"). Resumo:

| Procurei | Onde | Decisão |
|---|---|---|
| Leitura e soma real x estimado | `monitor.ReadSessions` (`internal/monitor/usage.go:228`), `SumUsage` (`:206`), `forge report` (`cmd/forge-sdd/report.go:46-49`) | reusar; o `report` olha o passado |
| Uso real de job | `ParseJobUsage` (`usage.go:57`), worker (`cmd/forge-sdd/worker.go:98-111`) | reusar o tipo `JobUsage` |
| Estimativa por bytes | `EstimateSessionUsage` (`usage.go:130`) | manter como fallback |
| Bloco `spec` | `CollectSpecMetrics` (`spec_metrics.go:50`, #131) | variável explicativa |
| `Tamanho: S/M/L` | 150 specs de feature | variável explicativa |
| `/gastos` e janela (6.0, PR #297) | `gastos.ts`, `janelas.ts` | `gastos.ts` não; `janelas.ts` só como referência da feat-110-05 |

## Fronteira com a 111
A 110 prevê e calcula o erro: é dona de `internal/estimativa`, de `forge estimar` e do `estimativa.md`. A 111 mostra o passado e lê o `estimativa.md` e o `forge estimar --calibracao --json`, sem recalcular a previsão. A medição real (feat-110-01) é da 110; a 111 a consome pelo mesmo `sdd/.metrics`. Falta conferir com a revisão da 111, em andamento.

## Fora do escopo
- Repositório privado do módulo, bootstrap (E-00), README e diagramas do módulo (obsoletos se a decisão 1 for core).
- `precos.json` e estimativa em dinheiro (o `cost_usd_tabela` existente segue como está).
- Leitores de tokens de Codex, Gemini e Copilot; regressão estatística.
- Eventos e campo `tool` da 109 (K-01/K-02); painel visual (111); teto de despacho por janela (6.0).
- Juntar ou mesclar a 6.0 (PR #297).

## Dependências novas
Nenhuma (`ARQ-04`, `SEG-07`). Ordem: 01 e 02 sem dependência; 03 depende de 02; 04 de 03; 05 de 01 e 03, condicional à decisão 4.

## Rules e IDs da Constituição Aplicáveis
`ARQ-01`, `ARQ-02`, `ARQ-04`, `ARQ-05`, `ARQ-06`, `ARQ-11`, `COD-01`, `COD-03`, `COD-05`, `DUP-01`, `DUP-02`, `DUP-10`, `SEG-01`, `SEG-02`, `SEG-05`, `SEG-07`, `TST-01`, `TST-03`, `TST-04`, `FLX-01`, `GOV-01`.

## Critérios de Aceitação Executáveis
Os artefatos da proposta conferem agora. Os testes `go test` são os que cada feature cria (detalhe em cada `features/feat-110-NN-*.md`) e passam quando a feature for entregue.

```bash
set -o pipefail
# artefatos da proposta
test -s sdd/discovery/110-estimativa-de-tokens/discovery.md
test -s sdd/discovery/110-estimativa-de-tokens/plan.md
test "$(wc -c < sdd/discovery/110-estimativa-de-tokens/status.md)" -le 1024
grep -F '## Atualização de 02/12/2026' sdd/discovery/110-estimativa-de-tokens/discovery.md
test "$(ls sdd/discovery/110-estimativa-de-tokens/features/feat-110-0[1-5]-*.md | wc -l)" -eq 5
test "$(grep -l '^\*\*Depende de:\*\*' sdd/discovery/110-estimativa-de-tokens/features/feat-110-0*.md | wc -l)" -eq 5
# feat-110-01: medição real da sessão interativa
go test ./internal/monitor -run 'TestTranscricaoSomaUsageEModelo|TestTranscricaoCursorNaoContaDuasVezes' -count=1
# feat-110-02: régua por papel
go test ./internal/estimativa -run 'TestFaixaMedianaP25P75|TestRotuloAmostraPequenaAteQuinze' -count=1
go test ./cmd/forge-sdd -run 'TestEstimarMostraNDefinicaoEDatas' -count=1
# feat-110-03: estimativa por feature
go test ./internal/estimativa -run 'TestEstimativaPorFeatureESomaDaIniciativa|TestCaiParaFaixaDoPapelSemAmostraDoTamanho' -count=1
go test ./cmd/forge-sdd -run 'TestEstimarIniciativaGravaEstimativaMd' -count=1
# feat-110-04: calibração com meta em 15 features
go test ./internal/estimativa -run 'TestCalibraErroMedianoPorFeature|TestRotuloCalibrandoAteQuinze' -count=1
# feat-110-05 (condicional à decisão 4): limite semanal
go test ./internal/estimativa -run 'TestPontosPor100kPorModelo' -count=1
# negativo: privacidade e caminho da transcrição (cada teste existe de fato e passa)
go test ./internal/monitor -list 'TestTranscricaoNuncaGuardaTexto' | grep -F 'TestTranscricaoNuncaGuardaTexto'
go test ./internal/monitor -list 'TestTranscricaoForaDeClaudeProjectsRecusa' | grep -F 'TestTranscricaoForaDeClaudeProjectsRecusa'
go test ./cmd/forge-sdd -list 'TestSessionRecordTranscricaoInvalidaEstimaESaiZero' | grep -F 'TestSessionRecordTranscricaoInvalidaEstimaESaiZero'
go test ./internal/monitor -run 'TestTranscricaoNuncaGuardaTexto|TestTranscricaoForaDeClaudeProjectsRecusa' -count=1
go test ./cmd/forge-sdd -run 'TestSessionRecordTranscricaoInvalidaEstimaESaiZero' -count=1
# negativo: sem número inventado e sem mistura de real com estimado
go test ./internal/estimativa -list 'TestSemAmostraNaoInventaNumero' | grep -F 'TestSemAmostraNaoInventaNumero'
go test ./internal/estimativa -list 'TestRealEEstimadoNuncaSomados' | grep -F 'TestRealEEstimadoNuncaSomados'
go test ./internal/estimativa -list 'TestEstimadoNaoContaComoReal' | grep -F 'TestEstimadoNaoContaComoReal'
go test ./internal/estimativa -list 'TestLimiteSemAmostraNaoInventaNumero' | grep -F 'TestLimiteSemAmostraNaoInventaNumero'
go test ./internal/estimativa -run 'TestSemAmostraNaoInventaNumero|TestRealEEstimadoNuncaSomados|TestEstimadoNaoContaComoReal|TestLimiteSemAmostraNaoInventaNumero' -count=1
# negativo: somente leitura, dry-run, ID hostil e estimativa congelada
go test ./cmd/forge-sdd -list 'TestEstimarNaoGravaNada' | grep -F 'TestEstimarNaoGravaNada'
go test ./cmd/forge-sdd -list 'TestEstimarDryRunNaoGrava' | grep -F 'TestEstimarDryRunNaoGrava'
go test ./cmd/forge-sdd -list 'TestEstimarIdHostilNaoGrava' | grep -F 'TestEstimarIdHostilNaoGrava'
go test ./cmd/forge-sdd -list 'TestCalibracaoNaoGravaNada' | grep -F 'TestCalibracaoNaoGravaNada'
go test ./internal/estimativa -list 'TestCongeladaNaoRegravaSemForcar' | grep -F 'TestCongeladaNaoRegravaSemForcar'
go test ./internal/estimativa -list 'TestFeatureSemEstimativaForaDaSoma' | grep -F 'TestFeatureSemEstimativaForaDaSoma'
go test ./internal/estimativa -list 'TestJanelaRenovadaNoMeioFicaFora' | grep -F 'TestJanelaRenovadaNoMeioFicaFora'
go test ./cmd/forge-sdd -run 'TestEstimarNaoGravaNada|TestEstimarDryRunNaoGrava|TestEstimarIdHostilNaoGrava|TestCalibracaoNaoGravaNada' -count=1
go test ./internal/estimativa -run 'TestCongeladaNaoRegravaSemForcar|TestFeatureSemEstimativaForaDaSoma|TestJanelaRenovadaNoMeioFicaFora' -count=1
# negativo: a proposta não traz mais o repositório do módulo
! grep -E 'internal/amostra|internal/historico|precos\.json' sdd/discovery/110-estimativa-de-tokens/features/*.md || exit 1
go vet ./... && go test ./... -count=1
```
