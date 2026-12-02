# feat-120-01: critério de fatia vertical no split-features

**Iniciativa:** 120-fatiamento-vertical-e-strangler
**Origem:** RN-1 e RN-5 de `discovery.md`, revistas pela DA-5 e pela DA-8 (propostas em 02/12/2026)
**Status:** proposta revisada; aguarda a leitura do dono (revalida a Aprovação da spec de 23/11, `FLX-01`)
**Tamanho:** P
**Depende de:** nenhuma (piloto da Onda 1)

## Objetivo

O passo 4 de `split-features.md` (linha 8) manda fatiar "de baixo para cima (infraestrutura, domínio, aplicação, interface)". O resultado são features horizontais: nada funciona até a última camada subir, e a falha fica difícil de localizar. Desde a 5.3.3 a unidade de entrega é a feature inteira, com uma branch e um PR (`internal/pipeline/handoff.go:138`, ADR-0022). Esta feature muda o critério: cada feature é uma **fatia vertical**, com comportamento observável, que valida sozinha e entra sozinha na branch base. A ordem de baixo para cima continua valendo **dentro** da feature. As guias para leigos (125) repetem o critério antigo e mudam junto.

## Regras

- **Fatia vertical:** a feature atravessa as camadas necessárias para entregar um comportamento observável, tem critério executável próprio e entra na branch base sem esperar outra feature para funcionar. A branch base é a principal, ou a integração no modo `no-fim` (ADR-0035 D-2).
- **Dentro da feature:** as tasks podem seguir de baixo para cima; essa ordem deixa de ser o critério de quebra entre features.
- **Mantido:** "testável sozinha", sem dependência circular, até 7 por onda, fatiar quando cruzar contexto delimitado.
- **Exceção:** um projeto de camada única ou uma feature só de infraestrutura pode fugir da regra, com justificativa de uma linha no `plan.md` (R-2).
- **Casa única (`DUP-01`):** o critério vive só aqui. A seção `Fatias e validação` (feat-120-02) aponta para este passo.

## Modelo do módulo

**Enxuto** (`ARQ-11`): só texto de skill, o `.tmpl` dela e duas guias HTML; sem pacote, tipo nem fluxo de código.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/scaffold/templates/.agents/skills/sdd-planejamento/references/split-features.md.tmpl` | passo 4 com o critério de fatia vertical (fonte, `ARQ-03`) |
| `.agents/skills/sdd-planejamento/references/split-features.md` | espelho idêntico do `.tmpl` |
| `internal/scaffold/testdata/golden/.agents/skills/sdd-planejamento/references/split-features.md` | regenerado por `-update` |
| `docs/guia-do-fluxo.html` (linha 524) e `docs/guia-forge-sdd.html` (linha 1085) | etapa "Split" em linguagem simples: "cada parte entrega algo que funciona sozinho" |

## Decisões do projeto aplicadas

- `ARQ-03`: a mudança nasce no `.tmpl` embutido; a cópia em `.agents/` é espelho.
- `DUP-01`: o critério tem uma casa só (este passo).
- ADR-0022 e ADR-0035: feature = branch e PR; a base pode ser a integração.
- `UXI-03` (124): o front continua em camadas; a fatia as atravessa.
- `COD-05` pt-BR. DA-1 a DA-4: sem Constituição, sem ADR e sem template de `plan.md`.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| critério de quebra | `split-features.md:8` e `.tmpl` | "testável sozinha", "de baixo para cima" | estender (mesmo passo) | `DUP-01` |
| unidade de entrega | `handoff.go:138`, `implementar.md:27-30` | feature inteira | reusar o conceito | DA-5 |
| texto para leigos | `docs/guia-do-fluxo.html:524`, `docs/guia-forge-sdd.html:1085` | critério antigo | atualizar | DA-8 |
| golden | `internal/scaffold/golden_test.go:14` (`-update`) | comparação com a saída | reusar | `TST-01` |

## Dependências novas

Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-03`, `ARQ-11`, `DUP-01`, `COD-05`, `TST-01`. Rules: `sdd-arquitetura`, `sdd-reuso-e-duplicacao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
S=.agents/skills/sdd-planejamento/references/split-features.md
T=internal/scaffold/templates/$S.tmpl
go test ./internal/scaffold/ -update && go test ./internal/scaffold/ -count=1
grep -q "fatia vertical" "$S" && grep -q "fatia vertical" "$T"
grep -q "testável sozinha" "$S"
grep -q "dentro da feature" "$S"
grep -qi "integração" "$S"
diff "$S" "$T"
# negativo: o critério antigo entre features sai do skill e das guias
if grep -n "ordem de baixo para cima (infraestrutura" "$S" "$T"; then exit 1; fi
if grep -n "de baixo para cima: infraestrutura" docs/guia-do-fluxo.html docs/guia-forge-sdd.html; then exit 1; fi
go test ./internal/harness/... && go build ./... && go vet ./...
! git diff --name-only origin/main | grep -E '^(sdd/memory/constitution\.md|sdd/spec/adr/)|\.go$' | grep -v '/testdata/'
```

**Teste negativo obrigatório (`TST-03`):** os dois `grep` com `exit 1` falham se o critério horizontal sobreviver no skill, no `.tmpl` ou numa guia; o `diff` falha se o espelho divergir do template.
