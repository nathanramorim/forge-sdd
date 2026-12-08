# feat-126-06: nenhum agente mescla na principal, salvo a exceção `sem-humano`

**Iniciativa:** 126-sessoes-sob-demanda-e-orquestrador
**Origem:** 126 RN-8, RN-20, decisões 1A, 2A, F e G; antiga feat-126-19 (parte do `pr_guard` e da exceção)
**Status:** aprovada em 02/12/2026
**Tamanho:** L
**Depende de:** feat-126-05

## Objetivo

Hoje há caminhos em que o Forge mescla na principal: a volta da spec (`internal/pipeline/volta_da_spec.go:74`), a mescla do `sem-humano` (`gate1_marcador.go:141`) e `queue/pr_ready.go` (`MesclarPR`). O `vcs.Mescla` não exige método nem SHA. Esta feature fecha a principal para agentes: só o dono mescla, com uma exceção estreita e presa ao HEAD revisado.

## Modelo do módulo

**Enxuto** (`ARQ-11`): a regra mora numa função em `internal/pipeline`; o `pr_guard` a consulta.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/pipeline/excecao_sem_humano.go` (novo) | `PodeMesclarSpecSemHumano(dir, pr) (bool, motivo)`: casa única da regra |
| `cmd/forge-sdd/hook.go` | `forge hook spec-merge` (oculto): responde ao `pr_guard` |
| `internal/vcs` | `Mescla` com método explícito e `--match-head-commit`; sem `--admin` nem `--auto` |
| `volta_da_spec.go`, `gate1_marcador.go`, `queue/pr_ready.go` | recusam a principal fora da exceção; sai o que ficar sem chamador (`COD-04`) |
| `scripts/pr_guard.py` e `pr_guard.py.tmpl` | recusa `gh pr merge` (com e sem número), `az repos pr update --status completed`, `git push` e `git merge` na principal; consulta `forge hook spec-merge`; falha ou ausência recusa |

### Exceção `sem-humano` (todas as condições)

Modo `sem-humano` lido da principal; aviso de riscos aceito e registrado; Conferência 1 `conforme` com `head_sha` igual ao HEAD; spec inicial (`discovery.md`, `criteria.md` e `plan.md` ausentes na principal); todo arquivo do diff **adicionado** em `sdd/discovery/<id>-<nome>/**` (sem `fixes/`), `sdd/spec/adr/*.md` ou `sdd/.metrics/session-*.json`; mescla com `--merge --match-head-commit`. Fix, código, ADR existente, release, hotfix e PR final ficam com o dono.

### Liberação por PR (ajuste de 02/12/2026, decisão do dono)

O dono pediu que o Líder continue mesclando os PRs das features. Segunda exceção, mais estreita ainda: só o PR de **feature** (nunca spec, release, hotfix, fix nem PR final de iniciativa) e só com liberação explícita do dono **para aquele PR e aquele HEAD**.

- `forge liberar-merge <pr>` grava `.forge/state/merge-liberado.json` (`pr`, `head_sha`, `em`). Recusa fora de terminal interativo (TTY), para que um agente não consiga rodá-lo sozinho; o dono o roda com `! forge liberar-merge <pr>` no prompt.
- O `forge hook spec-merge` também consulta esse arquivo: libera só se `pr` e `head_sha` batem com o PR e o HEAD atuais, com Conferência `conforme` do mesmo HEAD e 3 checks verdes. A liberação vale uma mescla: o arquivo é apagado depois (ou ao mudar o HEAD).
- Mescla sempre `--squash --match-head-commit`, sem `--admin` nem `--auto`. Falha, ausência ou leitura ruim recusam.
- Teste negativo extra (`TST-03`): `TestLiberacaoPorPRPresaAoHeadEUmaMescla` falha se aceitar outro PR, outro HEAD, segunda mescla, PR que não seja de feature, ou criação do arquivo sem TTY.

## Decisões do projeto aplicadas

- **ADR-0035 D-5, D-8 e D-10.**
- **ADR-0027:** o hook falha aberto se o invólucro quebrar; a garantia forte é conta separada para agentes e proteção de branch (recomendação, fora do código).
- **106 RN-25:** substituída no que permitia ao Forge mesclar.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Caminhos que mesclam | `volta_da_spec.go:74`, `gate1_marcador.go:141`, `queue/pr_ready.go` | três caminhos | **restringir** e remover o sem chamador | `COD-04` |
| Barreira de PR | `scripts/pr_guard.py`, ADR-0027 | exige parecer do HEAD | **estender** | `DUP-01` |
| Aviso do `sem-humano` | `modo_humano.go:64` | pronto | **reusar** | `DUP-01` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`FLX-01`, `FLX-06`, `FLX-07`, `ARQ-06`, `SEG-03`, `SEG-06`, `COD-04`, `DUP-01`, `GOV-01`, `TST-02`, `TST-03`.

Rules: `sdd-fluxo-e-portao`, `sdd-seguranca`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/pipeline -list 'TestEsteiraNuncaMesclaNaPrincipal' | grep -F 'TestEsteiraNuncaMesclaNaPrincipal'
go test ./internal/pipeline -list 'TestExcecaoSemHumanoMesclaASpec' | grep -F 'TestExcecaoSemHumanoMesclaASpec'
go test ./internal/pipeline -list 'TestExcecaoSemHumanoDesligadaPorPadraoEExigeAviso' | grep -F 'TestExcecaoSemHumanoDesligadaPorPadraoEExigeAviso'
go test ./internal/pipeline -list 'TestExcecaoSemHumanoRecusaAmpliacaoEADRExistente' | grep -F 'TestExcecaoSemHumanoRecusaAmpliacaoEADRExistente'
go test ./internal/pipeline -list 'TestExcecaoSemHumanoPresaAoHeadEMetodo' | grep -F 'TestExcecaoSemHumanoPresaAoHeadEMetodo'
go test ./internal/pipeline -list 'TestExcecaoSemHumanoNaoAlcancaAlemDaSpec' | grep -F 'TestExcecaoSemHumanoNaoAlcancaAlemDaSpec'
go test ./internal/pipeline -list 'TestOrquestradorEDiscoveryNaoAprovamNemEnfileiram' | grep -F 'TestOrquestradorEDiscoveryNaoAprovamNemEnfileiram'
go test ./internal/pipeline -list 'TestLiberacaoPorPRPresaAoHeadEUmaMescla' | grep -F 'TestLiberacaoPorPRPresaAoHeadEUmaMescla'
go test ./scripts -list 'TestPRGuardSemHumanoSoSpec' | grep -F 'TestPRGuardSemHumanoSoSpec'
go test ./internal/pipeline -run 'TestEsteiraNuncaMescla|TestExcecaoSemHumano|TestOrquestradorEDiscovery' -count=1
go test ./scripts -run 'TestPRGuard' -count=1
# negativo: nenhum caminho mescla na principal fora da exceção
go test ./internal/pipeline -run 'TestEsteiraNuncaMesclaNaPrincipal|TestExcecaoSemHumanoPresaAoHeadEMetodo' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestEsteiraNuncaMesclaNaPrincipal` falha se qualquer caminho do Forge chamar mescla com destino na principal fora da exceção (spec, fix, código, release, hotfix, PR liberado pelo Reviewer). `TestExcecaoSemHumanoPresaAoHeadEMetodo` falha se commit depois do parecer, merge sem `--match-head-commit`, `--admin` ou `--auto` forem aceitos. `TestPRGuardSemHumanoSoSpec` falha se o `pr_guard` liberar quando a consulta nega, falha ou não existe.
