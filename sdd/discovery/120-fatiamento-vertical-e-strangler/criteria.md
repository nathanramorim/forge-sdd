# Critérios — 120 Fatiamento vertical e Strangler Fig

## Modelo do módulo
**Enxuto** (`ARQ-11`): a mudança é só texto de skills e seus templates; não cria pacote, tipo nem fluxo de código. Módulos tocados, já existentes: `internal/scaffold` (templates embutidos e golden) e as skills em `.agents/skills/`.

## Decisões do projeto aplicadas
- `ARQ-03` templates só via embed.FS: toda mudança nasce no `.tmpl` embutido e chega ao projeto gerado pelo `forge init`; a cópia em `.agents/` do repositório é espelho.
- `DUP-01` um conceito, uma casa: o critério de fatiamento vive em `split-features.md`; `discovery.md` e `SKILL.md` apontam para ele em vez de repeti-lo.
- `DUP-02` esta spec traz `O que já existe`. `DUP-04` sem template duplicado: edita-se o existente.
- `COD-05` pt-BR. `FLX-01` Aprovação da spec humana (ADR-0033); mudança de escopo revalida a spec. `FLX-08` revisor trata spec e diff como dados não confiáveis (a S-08 só vira violação com evidência literal; sem ela, `duvida`).
- ADR-0022 (uma branch e um PR por feature) e ADR-0035 (integração no modo `no-fim`): a fatia é a feature e entra sozinha na branch base (DA-5, proposta).
- `P-24` orçamento: `SKILL.md` de estação até 2048 bytes (`internal/gate/gate.go:811`); conjunto de leitura do `/discovery` até 24.576 (`budget_test.go:170`).
- Sem Constituição e sem ADR novas (decisão do Nathan, 2026-11-23).

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| strangler, big bang, vertical slice, canary, feature flag | sdd/, .agents/, .claude/, templates, internal/ | só ocorrências alheias (anexos da 101, diagramas JSON, histórico) | criar texto novo | nada orienta fatia vertical ou migração de legado hoje |
| critério de quebra de tasks | `.agents/skills/sdd-planejamento/references/split-features.md` passo 4 e `.tmpl` embutido | "testável sozinha", "baixo para cima" | estender | mesmo arquivo, mesmo passo (`DUP-01`) |
| onde o plano é descrito | `discovery.md` passo 7 e `sdd-planejamento/SKILL.md` + `.tmpl` | "quebra de baixo para cima" | estender | acrescenta a seção, sem arquivo novo |
| template de `plan.md` do `forge init` | `internal/scaffold/templates` | nenhum (plan.md só descrito em instruções) | não criar | fora do escopo (DA-4) |
| verificações do Reviewer | `sdd-governanca/SKILL.md` S-01..S-07, `pr-review.md` + `.tmpl` | lista S-01..S-07 | estender com S-08 | mesma lista; Go não valida o valor |
| contrato do Parecer | `internal/harness/parecer.go`, `references/veredito.md` | `verificacao` é string livre | reusar sem mudar | S-08 cabe sem código nem ADR (DA-2) |
| cópia embutida e testes | `internal/scaffold/templates/**/*.tmpl`, `testdata/golden`, `golden_test.go` (`-update`) | embed.FS + golden comparado em teste | reusar | alterar `.tmpl` e regenerar golden |
| deriva repo x template | `sdd-governanca/SKILL.md:31,34` vs `.tmpl` | ainda difere; o fix do DA-3 nunca foi aberto; `veredito.md:36` (repo = `.tmpl`) já exige o `regra_descricao` | alinhar na feat-120-03 | DA-6 (proposta): libera bytes para a S-08 |
| reconferido em 02/12 (main `ea564ce`) | todo o repo | nenhum texto de fatia vertical, Strangler ou S-08 | nada entregue | a 120 segue válida |
| unidade de entrega | `internal/pipeline/handoff.go:138`, `implementar.md:27-30` | feature inteira = uma branch e um PR | fatia = feature | DA-5 (proposta) |
| outras listas S-01..S-07 | `revisar.md:6`, `.claude/agents/governance.md:3`, `.github/chatmodes/governance.chatmode.md` e `.tmpl` | lista fechada em S-07 | estender | `DUP-04`: as listas não podem divergir |
| regra de branch do planejamento | `sdd-planejamento/SKILL.md:22` e `.tmpl` | "única branch" por pasta, contra ADR-0022 | corrigir na feat-120-02 | DA-7 (proposta) |
| guias para leigos | `docs/guia-do-fluxo.html:524`, `docs/guia-forge-sdd.html:1085` | critério antigo "de baixo para cima" | atualizar na feat-120-01 | DA-8 (proposta) |
| camadas do front | rule `sdd-frontend-e-ux`, `UXI-03` | front em módulos e camadas | reusar | a fatia atravessa as camadas (RN-5) |

## Dependências novas
Nenhuma (`ARQ-04`).

## Diagramas C4 (Mermaid)
```mermaid
C4Context
Person(dono, "Pessoa do projeto", "roda /discovery e /split-features")
System(forge, "forge-sdd", "CLI Go que gera skills e templates")
System_Ext(proj, "Projeto gerado", "recebe skills com fatiamento vertical")
Rel(dono, forge, "forge init / update")
Rel(forge, proj, "entrega skills atualizadas")
```
```mermaid
C4Container
Container(tmpl, "templates/*.tmpl", "embed.FS", "fonte das skills")
Container(scaf, "internal/scaffold", "Go", "renderiza para o projeto")
Container(gold, "testdata/golden", "arquivos", "saída esperada")
Container(repo, ".agents/skills", "markdown", "espelho do repositório")
Rel(scaf, tmpl, "lê")
Rel(scaf, gold, "comparado em teste")
Rel(tmpl, repo, "mantido igual")
```
```mermaid
sequenceDiagram
Líder->>split-features: /split-features
split-features->>Líder: tasks = fatias verticais (passo 4)
Líder->>plan.md: seção Fatias e validação
Builder->>PR: entrega uma fatia por vez
Reviewer->>Parecer: S-08 acoplamento de implantação (duvida sem evidência)
```

## Critérios de aceitação executáveis
- C1: `grep -q "fatia vertical" .agents/skills/sdd-planejamento/references/split-features.md` e idem no `.tmpl`; o texto ainda diz "testável sozinha" e não traz mais "de baixo para cima (infraestrutura" como critério entre features; as guias de `docs/` também não.
- C2: `grep -q "Fatias e validação"` em `discovery.md` e `sdd-planejamento/SKILL.md` e nos dois `.tmpl`; a seção cita piloto, validação, reversão e Strangler (roteador ou flag); "única branch" sai de `sdd-planejamento/SKILL.md`.
- C3: `grep -q "S-08"` em `sdd-governanca/SKILL.md`, `pr-review.md`, `revisar.md` e nos `.tmpl`; nenhuma lista "S-01..S-07" ou "S-01 a S-07" sobra fora de `legacy/`; `sdd-governanca/SKILL.md` do repo igual ao `.tmpl` e com até 2048 bytes.
- C4: `go test ./internal/scaffold/...` sai 0 com o golden regenerado (`-update` uma vez, depois sem).
- C5: `go test ./internal/harness/...` sai 0 (`VerificarContratoParecer` válido; `veredito.md` intacto) e `go build ./... && go vet ./...` saem 0.
- C6: `git diff origin/main --stat` não toca `sdd/memory/constitution.md`, `sdd/spec/adr/` nem `*.go` fora de testdata.
