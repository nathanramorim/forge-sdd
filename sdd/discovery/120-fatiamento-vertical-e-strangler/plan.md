# Plano — 120

Revisado em 02/12/2026 (DA-5 a DA-9 propostas, aguardam o dono).

## Fatias e validação
Esta iniciativa se aplica a si: cada feature é uma fatia vertical (arquivo do repo + template + golden) que valida sozinha e entra sozinha na principal, num PR próprio (ADR-0022).
- **Piloto (baixo risco):** feat-120-01 (critério do split-features); exercita o ciclo repo + template + golden.
- **Validação:** `go test ./internal/scaffold/...` (inclui golden e orçamento `P-24`) e os greps, inclusive os negativos, de cada feature.
- **Reversão:** `git revert` do PR da feature; sem migração de dados e sem flag.
- Não é migração de legado: a variante Strangler não se aplica aqui.

## Onda 1 (3 features, independentes)
| # | Feature | Arquivos (repo, `.tmpl`, golden) | Depende de | Rules/IDs |
|---|---|---|---|---|
| 1 | feat-120-01: passo 4 do split-features exige fatia vertical por feature; "baixo para cima" só dentro dela; guias de `docs/` | `split-features.md`, `docs/guia-do-fluxo.html`, `docs/guia-forge-sdd.html` | nenhuma | ARQ-03, DUP-01, COD-05 |
| 2 | feat-120-02: seção `Fatias e validação` (aponta o critério); corrige a "única branch" | `discovery.md` passo 7, `sdd-planejamento/SKILL.md` | nenhuma | ARQ-03, DUP-01, DUP-04, FLX-02 |
| 3 | feat-120-03: S-08 acoplamento de implantação; alinha o SKILL.md de governança com o `.tmpl` | `sdd-governanca/SKILL.md`, `pr-review.md`, `revisar.md`, `governance.md` (agente Claude), `governance.chatmode.md` | nenhuma | ARQ-03, FLX-03, FLX-08, DUP-04 |

Sem arquivo em comum entre as três. A feat-120-02 aponta para o texto da 120-01 pelo nome do passo, sem copiá-lo, e não depende do merge dela. Cada feature regenera o golden (`go test ./internal/scaffold/ -update`, depois sem a flag) e roda `go build ./... && go vet ./...`. Lição de 97: depois de cada rebase, rodar `go test ./internal/scaffold/` inteiro (orçamento).
