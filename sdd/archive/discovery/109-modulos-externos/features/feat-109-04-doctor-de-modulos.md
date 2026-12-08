# feat-109-04: o `doctor` diz por que um módulo não roda

**Iniciativa:** 109-modulos-externos
**Origem:** `plan.md`, task 109-09 (checagem do `doctor` e capacidade `doctor` do módulo)
**Status:** spec aprovada em 02/12/2026 (PR #383)
**Tamanho:** S
**Depende de:** feat-109-03

## Problema

Pela RN-2, um módulo quebrado é ignorado em silêncio. Sem um lugar para ver o motivo, o dono fica sem saber por que `forge metricas` sumiu da ajuda. Esta feature põe o motivo no `forge doctor --harness`, só quando há módulo permitido, e deixa o módulo somar as checagens dele.

## Regras de negócio

- Checagem `modulos` só aparece com `Módulos permitidos` diferente de `nenhum`. Sem isso, a saída do `doctor` fica idêntica.
- Lista nome, versão, contrato, hash curto e autorização.
- Ausente, não autorizado, hash mudado ou contrato fora da faixa: **aviso**, nunca falha. O código de saída `ExitFalha` não muda por causa de módulo.
- Capacidade `doctor` do módulo: prazo de 10 s, saída saneada, IDs sempre com o prefixo `modulo:<nome>` (o módulo não consegue imitar uma checagem do core). Só o `forge doctor` na linha de comando executa o módulo (30 s no total para o conjunto); o MCP mostra só o estado. Formato da saída do módulo: `{"checagens":[{id, status, detalhe}]}`; o campo `sugestao` é lido e ignorado, e o core sempre sugere "consulte a documentação do módulo X".

## Modelo do módulo

**Enxuto** (`ARQ-11`): uma checagem a mais na lista de `internal/doctor`, lendo `internal/modulo`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/doctor/harness.go` | `checaModulos` acrescentada à lista de `Diagnose` (`:68-83`) só com módulo permitido |
| `internal/modulo/doctor.go` (novo) | `Diagnosticar`: estado de cada módulo e chamada à capacidade `doctor` |

## Decisões do projeto aplicadas

- **Decisão 2 do dono:** nada novo na saída sem módulo.
- **ADR-0017:** saída de terceiro é dado não confiável e passa por saneamento.
- Padrão de aviso com sugestão de `internal/doctor` (`aviso(id, detalhe, sugestao)`, `harness.go:166`).

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Lista de checagens | `internal/doctor/harness.go:68-83` (12 checagens hoje, não 7) | lista fechada | estender com 1 condicional |
| Saneamento do doctor | `internal/doctor/harness.go:137,147` (`sanear`, `cortar`) | serve | reusar |
| Checagem que lista versão por item | `checaWorkers` (`harness.go:317`, 104-21a, #367) | formato de linha | reusar o formato |

## Dependências novas

Nenhuma.

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `DUP-01`, `SEG-01`, `SEG-08`, `TST-02`, `TST-03`, `TST-04`. Rules: `sdd-arquitetura`, `sdd-seguranca`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./... && go vet ./...
go test ./internal/doctor -list 'TestDoctorListaModuloAutorizado' | grep -F 'TestDoctorListaModuloAutorizado'
go test ./internal/doctor -list 'TestDoctorCapacidadeDoModuloComPrefixo' | grep -F 'TestDoctorCapacidadeDoModuloComPrefixo'
go test ./internal/doctor -count=1
go test ./cmd/forge-sdd -run 'TestSemModuloDoctorIdentico' -count=1
# negativo: problema de módulo nunca vira falha, módulo lento não trava e não imita checagem do core
go test ./internal/doctor -list 'TestDoctorModuloProblemaViraAvisoNuncaFalha' | grep -F 'TestDoctorModuloProblemaViraAvisoNuncaFalha'
go test ./internal/doctor -list 'TestDoctorModuloLentoNaoTrava' | grep -F 'TestDoctorModuloLentoNaoTrava'
go test ./internal/doctor -list 'TestDoctorModuloNaoImitaChecagemDoCore' | grep -F 'TestDoctorModuloNaoImitaChecagemDoCore'
go test ./internal/doctor -run 'TestDoctorModuloProblemaViraAvisoNuncaFalha|TestDoctorModuloLentoNaoTrava|TestDoctorModuloNaoImitaChecagemDoCore' -count=1
```

**Teste negativo (`TST-03`):** `TestDoctorModuloProblemaViraAvisoNuncaFalha` falha se algum estado de módulo gerar `StatusFalha` ou mudar o código de saída. `TestDoctorModuloLentoNaoTrava` usa um módulo falso que dorme 30 s e falha se o `doctor` passar de 12 s. `TestDoctorModuloNaoImitaChecagemDoCore` falha se uma checagem do módulo com ID `workers` sair sem o prefixo.
