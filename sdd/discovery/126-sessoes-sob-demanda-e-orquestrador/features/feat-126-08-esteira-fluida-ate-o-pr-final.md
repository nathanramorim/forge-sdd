# feat-126-08: esteira fluida, as tasks entram na integração sem pergunta

**Iniciativa:** 126-sessoes-sob-demanda-e-orquestrador
**Origem:** 107-13 (início automático); 126 RN-7, RN-8, ADR-0035 D-1 a D-4; antigas feat-126-12, feat-126-13 e feat-126-14
**Status:** proposta (aguarda leitura do dono; não enfileirada)
**Tamanho:** L
**Depende de:** feat-126-04, feat-126-06, feat-126-07

## Objetivo

Hoje, depois da Aprovação da spec, cada feature espera a predecessora ser mesclada na principal e cada onda pede `[Continuar]`. `ContinuarPorOnda` (`internal/pipeline/onda.go:95`) existe e nenhum comando o chama. O dono quer um ponto de decisão antes (o merge da spec) e um depois (o merge do PR final). Esta feature liga o avanço automático do condutor, só com `Modo de revisão humana = no-fim` e `Início automático do Builder = local`, até abrir o PR final em draft.

## Modelo do módulo

**Completo** (`ARQ-11`): estado da esteira por iniciativa em disco; integração sobre `internal/vcs`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/vcs/modos.go` | valor `no-fim` em `Modo de revisão humana`; `no-fim` não aprova spec |
| `internal/pipeline/integracao.go` (novo) | `feat/<id>-<nome>-integracao` a partir da principal; base do PR de feature; junção `--merge --match-head-commit` (local `--no-ff`), sem squash nem rebase; confere que cada `head_sha` aprovado é ancestral |
| `internal/pipeline/condutor.go` | com os dois valores: lote de aprovações na ordem do ID, split, despacho, revisão, junção, próxima onda, WIP; no fim traz a principal por merge e abre o PR final em draft |
| `.forge/runtime/esteira/<iniciativa>.json` | fase, onda, commit da aprovação, parada; leitura estrita; retomada sem mesclar duas vezes |
| `scripts/pr_guard.py` e template | aceita merge com base na integração da própria iniciativa só com parecer do HEAD |
| Constituição e template | `FLX-02` e Regra 15 (ADR-0035), registrados na ADR no mesmo PR |
| rule de modos, `upgrade-sdd.md`, nota de versão | versão mínima `5.4.0-beta` antes de gravar `no-fim` |

## Decisões do projeto aplicadas

- **ADR-0035 D-1 a D-5 e D-7.**
- **ADR-0022 e ADR-0023:** substituídas em parte, só em `no-fim`.
- **fix-106-24d:** squash apagou arquivo; por isso a junção é por commit de merge.
- **ADR-0028:** Constituição existente não é reescrita.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Onda e dependência | `onda.go:46,95` | sem chamador em `cmd/` | **estender**: "mesclada" vale na integração em `no-fim` | `DUP-01` |
| Split | `split.go:167` (`SplitPeloBuilder`) | enfileira dentro do plano | **reusar** | `DUP-01` |
| PR por feature | `pr_por_feature.go` | base sempre a principal | **estender** | `DUP-01` |
| Merge na fila | `forge queue merged` e `reconcile` (5.3.4) | `merged` com PR | **reusar** na integração | `DUP-01` |
| Teto | `review.go:63` (`ApplyVerdict`), contador `Attempt` | pronto | **reusar** | `DUP-06` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`FLX-01`, `FLX-02`, `FLX-05`, `FLX-06`, `ARQ-05`, `ARQ-11`, `SEG-01`, `SEG-02`, `SEG-03`, `DUP-06`, `GOV-01`, `TST-02`, `TST-03`, `TST-04`.

Rules: `sdd-fluxo-e-portao`, `sdd-modos-de-projeto`, `sdd-seguranca`, `sdd-arquitetura`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/vcs -list 'TestModoNoFimNaoAprovaSpec' | grep -F 'TestModoNoFimNaoAprovaSpec'
go test ./internal/pipeline -list 'TestJuncaoNaIntegracaoSemSquash' | grep -F 'TestJuncaoNaIntegracaoSemSquash'
go test ./internal/pipeline -list 'TestCondutorExigeAprovacaoEModos' | grep -F 'TestCondutorExigeAprovacaoEModos'
go test ./internal/pipeline -list 'TestEsteiraFluidaDuasOndasAtePRFinal' | grep -F 'TestEsteiraFluidaDuasOndasAtePRFinal'
go test ./internal/pipeline -list 'TestEsteiraRetomaDoDiscoERecusaEstadoCorrompido' | grep -F 'TestEsteiraRetomaDoDiscoERecusaEstadoCorrompido'
go test ./internal/pipeline -list 'TestInicioAutomaticoExigeSpecNaPrincipalWIPETeto' | grep -F 'TestInicioAutomaticoExigeSpecNaPrincipalWIPETeto'
go test ./internal/pipeline -list 'TestInicioAutomaticoTetoReusaAttemptEGatilhoNaoVemDeTexto' | grep -F 'TestInicioAutomaticoTetoReusaAttemptEGatilhoNaoVemDeTexto'
go test ./scripts -list 'TestPRGuardIntegracao' | grep -F 'TestPRGuardIntegracao'
go test ./internal/vcs -run 'TestModoNoFim' -count=1
go test ./internal/pipeline -run 'TestJuncao|TestCondutorExige|TestEsteiraFluida|TestEsteiraRetoma|TestInicioAutomatico' -count=1
go test ./scripts -run 'TestPRGuardIntegracao' -count=1
# negativo: sem aprovação ou sem os dois valores não avança; squash é recusado
go test ./internal/pipeline -run 'TestCondutorExigeAprovacaoEModos|TestJuncaoNaIntegracaoSemSquash' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestCondutorExigeAprovacaoEModos` falha se a esteira avançar sem a aprovação na principal ou sem os dois valores lidos da branch base. `TestJuncaoNaIntegracaoSemSquash` falha se squash, rebase ou HEAD diferente do parecer forem aceitos. `TestEsteiraFluidaDuasOndasAtePRFinal` (executor e VCS falsos) falha se alguma chamada de merge tiver a principal como destino. `TestEsteiraRetomaDoDiscoERecusaEstadoCorrompido` falha se estado com campo desconhecido for aceito ou se uma task for mesclada duas vezes.
