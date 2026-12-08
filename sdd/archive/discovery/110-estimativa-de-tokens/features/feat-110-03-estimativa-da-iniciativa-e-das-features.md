# feat-110-03: `forge estimar <iniciativa>` grava a estimativa por feature e a Discovery e o `/implementar` mostram

**Iniciativa:** 110-estimativa-de-tokens
**Origem:** onda 2 do `plan.md` (E-07 a E-09), refeita no core pela decisão 1 da leitura de 02/12/2026
**Status:** spec aprovada (Aprovação da spec em 02/12/2026)
**Tamanho:** M
**Depende de:** feat-110-02

## Problema

O pedido de 20/11 é saber, antes do Gate 1 e antes de cada feature começar, quanto ela vai consumir. A faixa por papel (feat-110-02) não basta: o dono decide por feature. As specs já trazem as variáveis: `**Tamanho:** S/M/L` (150 specs), bytes e número de critérios. Esta feature junta as duas coisas e põe o número onde o dono decide: no menu final da Discovery e na pergunta do `/implementar`.

## Regras

- **R1** `forge estimar <iniciativa>` lê `features/*.md` e `fixes/*.md` da iniciativa e, para cada spec, o `Tamanho`, os bytes e o número de linhas de critério executável.
- **R2** A estimativa da feature é a faixa da célula `builder+reviewer` × `Tamanho` quando essa célula tem n ≥ 5; senão, a faixa do papel com a nota `sem amostra para o tamanho <T>`; senão, `sem estimativa` (RN-2). Spec sem `Tamanho`: `sem tamanho`, usa a faixa do papel.
- **R3** Total da iniciativa: soma das medianas e soma de p25 e p75, com a frase `soma simples das faixas, não é intervalo de confiança`. Feature `sem estimativa` não entra na soma e o total diz quantas ficaram de fora.
- **R4** Grava `sdd/discovery/<id>-<nome>/estimativa.md` (gravação atômica, dentro da iniciativa; `SEG-02`): tabela legível e um bloco ```json com versão, data, definição de token, n e a faixa de cada feature (base da feat-110-04). `--dry-run` só imprime (`ARQ-05`).
- **R5** Regravar sobrescreve só o próprio `estimativa.md`. Se ele já tiver o carimbo `congelada` (gravado depois do Gate 1), recusa sem `--forcar` e diz por quê: a calibração compara com a estimativa do Gate.
- **R6** A referência `/discovery` roda `forge estimar <id>` antes do menu final e mostra uma linha com o total e o rótulo. A referência `/implementar` mostra a faixa de cada feature no texto da opção da pergunta, lida de `estimativa.md`; sem o arquivo, não mostra nada.
- **R7** Iniciativa inexistente ou ID com `..` ou `/`: erro claro, nada gravado.

## Modelo do módulo

**Enxuto** (`ARQ-11`).

| Arquivo | Mudança |
|---|---|
| `internal/estimativa/plano.go` (novo) | `LerSpecs(dir, iniciativa string) ([]Spec, error)`, `EstimarIniciativa(specs []Spec, amostra) Estimativa` |
| `internal/estimativa/arquivo.go` (novo) | `Gravar(dir string, e Estimativa, forcar bool) error`, `Ler(dir, iniciativa string) (Estimativa, error)` |
| `cmd/forge-sdd/estimar.go` | argumento `<iniciativa>`, `--dry-run`, `--forcar`, `--congelar` |
| `.agents/skills/sdd-concepcao/references/discovery.md`, `.agents/skills/sdd-build/references/implementar.md` e templates | os passos de R6 |
| golden do `--help` e das skills | atualizados |

## Decisões do projeto aplicadas

- **Decisão 1 da leitura de 02/12 (aprovada em 02/12/2026):** no core.
- **Gate 1 de 20/11:** saída em `estimativa.md`; handoff ao dono é menu (RN-7).
- **ADR-0002:** estado por iniciativa dentro da pasta dela.
- `DUP-01`: a faixa vem de `internal/estimativa` (feat-110-02), sem segunda estatística.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Achar a pasta da iniciativa | `internal/layout` (resolução por ID, fix-106-01) | serve | reusar | uma regra só |
| Bytes da spec | `monitor.CollectSpecMetrics` (`internal/monitor/spec_metrics.go:50`) | bytes e seções da concepção | reusar o padrão de leitura | `DUP-01` |
| Tamanho | `**Tamanho:**` nas specs | só texto | ler | variável grátis |
| Opções do `/implementar` | `forge queue opcoes` | lista executáveis | não mudar o comando; a skill lê o `estimativa.md` | sem mexer na fila |
| Gravação atômica | `internal/atomico` | serve | reusar | R4 |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-03`, `ARQ-05`, `ARQ-11`, `COD-01`, `COD-03`, `DUP-01`, `DUP-02`, `DUP-10`, `SEG-01`, `SEG-02`, `SEG-07`, `TST-01`, `TST-03`, `TST-04`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/estimativa -list 'TestEstimativaPorFeatureESomaDaIniciativa' | grep -F 'TestEstimativaPorFeatureESomaDaIniciativa'
go test ./internal/estimativa -list 'TestCaiParaFaixaDoPapelSemAmostraDoTamanho' | grep -F 'TestCaiParaFaixaDoPapelSemAmostraDoTamanho'
go test ./cmd/forge-sdd -list 'TestEstimarIniciativaGravaEstimativaMd' | grep -F 'TestEstimarIniciativaGravaEstimativaMd'
grep -F 'forge estimar' .agents/skills/sdd-concepcao/references/discovery.md
grep -F 'estimativa.md' .agents/skills/sdd-build/references/implementar.md
go test ./internal/estimativa -count=1
go test ./cmd/forge-sdd -run 'Estimar' -count=1
# negativo: cada teste abaixo existe e falha no caso proibido
go test ./internal/estimativa -list 'TestFeatureSemEstimativaForaDaSoma' | grep -F 'TestFeatureSemEstimativaForaDaSoma'
go test ./internal/estimativa -list 'TestCongeladaNaoRegravaSemForcar' | grep -F 'TestCongeladaNaoRegravaSemForcar'
go test ./cmd/forge-sdd -list 'TestEstimarIdHostilNaoGrava' | grep -F 'TestEstimarIdHostilNaoGrava'
go test ./cmd/forge-sdd -list 'TestEstimarDryRunNaoGrava' | grep -F 'TestEstimarDryRunNaoGrava'
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestFeatureSemEstimativaForaDaSoma` falha se uma feature `sem estimativa` somar zero ao total sem o aviso de quantas ficaram de fora. `TestCongeladaNaoRegravaSemForcar` falha se o arquivo congelado mudar um byte. `TestEstimarIdHostilNaoGrava` usa `../x` e `a/b` e falha se algo for gravado fora de `sdd/discovery`. `TestEstimarDryRunNaoGrava` falha se `estimativa.md` existir depois do `--dry-run`.
