# Critérios: 148 ganchos antes e depois de cada etapa, em qualquer CLI

Base: `discovery.md` (RN-1 a RN-5) e `plan.md`. Base de comparação: Spec Kit 1.5.0 (`templates/commands/*.md`) e a `main` do forge-sdd no commit `ccfc970`.

## Restrições (Constitution)
- `FLX-01`: nada é implementado sem a spec aprovada (merge do dono).
- `DUP-10`: o texto do comando mora em `.agents/skills/`; os arquivos de `.claude/commands/` e dos outros agentes só apontam para ele.
- `TST-02`: mudança em template do scaffold atualiza testes e goldens no mesmo PR.
- `TST-03`: cada feature tem teste conforme e negativo.
- `FLX-05`: contrato novo de configuração pede ADR.
- `ARQ-06`: subcomando dentro do `forge hook`, que já existe e é escondido.
- `ARQ-05`: `--dry-run` sem efeito.
- `SEG-03`: argv explícito.

## Modelo do módulo
**Completo** (`ARQ-11`): contrato novo de configuração, execução e diagnóstico.

| Peça | Feature | Onde |
|---|---|---|
| Contrato e execução | 148-01 | `internal/hook/etapa.go`; `forge hook etapa`; ADR nova |
| Chamada nos comandos e ganchos padrão | 148-02 | references das skills e `internal/scaffold` |
| Diagnóstico | 148-03 | `cmd/forge-sdd/doctor.go` |

## Decisões do projeto aplicadas
| Decisão | Como a spec respeita |
|---|---|
| ADR-0027 (pr_guard) | continua; o gancho de etapa não substitui a barreira de PR |
| ADR nova no PR da 148-01 | define o contrato de ganchos de etapa |

## O que já existe
| Procurei | Onde achei | Decisão |
|---|---|---|
| ganchos | `internal/scaffold/hooks.go`, `internal/hook/prguard.go` | reusar a casa `internal/hook` |
| subcomando hook | `cmd/forge-sdd/hook.go` | estender |
| doctor | `cmd/forge-sdd/doctor.go` | estender |

## Dependências novas
Nenhuma biblioteca nova (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`FLX-05`, `ARQ-05`, `ARQ-06`, `SEG-03`, `TST-02`, `TST-03`, `DUP-01`.

## Critérios de Aceitação

### Comportamento
- Gancho obrigatório que falha: a etapa para com a mensagem do comando.
- Opcional que falha: avisa e segue.
- `--dry-run`: lista e não roda.
- Comando fora do `forge.json`: recusado.

## Critérios de Aceitação Executáveis
Os nomes de teste são o contrato que as features criam. Antes da implementação, as linhas `go test -list` e `grep` falham de propósito.
```bash
set -o pipefail
go build ./... && go vet ./...
# 148-01: contrato e execução dos ganchos de etapa
go test ./internal/hook -list 'TestEtapaObrigatorioFalhaPara' | grep -F 'TestEtapaObrigatorioFalhaPara'
go test ./internal/hook -list 'TestEtapaOpcionalFalhaAvisa' | grep -F 'TestEtapaOpcionalFalhaAvisa'
go test ./internal/hook -list 'TestEtapaDryRunNaoExecuta' | grep -F 'TestEtapaDryRunNaoExecuta'
go test ./cmd/forge-sdd -list 'TestHookEtapaRecusaEtapaDesconhecida' | grep -F 'TestHookEtapaRecusaEtapaDesconhecida'
# negativo: obrigatório que falha para
go test ./internal/hook -run 'TestEtapaObrigatorioFalhaPara' -count=1
# 148-02: ganchos chamados nos comandos e padrões
go test ./internal/scaffold -list 'TestScaffoldGeraGanchosPadrao' | grep -F 'TestScaffoldGeraGanchosPadrao'
grep -F 'forge hook etapa' .agents/skills/sdd-concepcao/SKILL.md
# negativo: padrões são opcionais
go test ./internal/scaffold -run 'TestScaffoldGeraGanchosPadrao' -count=1
# 148-03: doctor mostra os ganchos de etapa
go test ./cmd/forge-sdd -list 'TestDoctorListaGanchosDeEtapa' | grep -F 'TestDoctorListaGanchosDeEtapa'
# negativo: comando desconhecido aparece como aviso
go test ./cmd/forge-sdd -run 'TestDoctorListaGanchosDeEtapa' -count=1
```
