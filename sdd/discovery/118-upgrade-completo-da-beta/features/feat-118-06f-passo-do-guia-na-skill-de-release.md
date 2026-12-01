# feat-118-06f: a skill de release ganha o passo do guia de atualização

**Iniciativa:** 118-upgrade-completo-da-beta
**Origem:** `fix-118-06` (`fixes/fix-118-06-guia-de-atualizacao-obrigatorio.md`), item 9 do Comportamento esperado
**Versão alvo:** 5.3.5-beta
**Status:** spec aprovada (split do fix-118-06, 01/12/2026)
**Tamanho:** S
**Depende de:** nenhuma

## Objetivo

A skill `release-beta-forge-sdd` tem 7 passos e nenhum cita o guia. Ela ganha o passo "escreva a seção `## X.Y.Z-beta` em `docs/atualizar.md` (o que rodar antes, depois e os cuidados)", junto das notas do `history.md`, para o release 5.3.5-beta já sair conforme o P-30 (feat-118-06d).

## Modelo do módulo

**Enxuto** (`ARQ-11`): só texto de skill. Sem código, comando ou estado novo.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `.agents/skills/release-beta-forge-sdd/SKILL.md` | passo novo logo depois do passo 3 (notas no `history.md`), renumerando os seguintes: "Seção `## <versão>` em `docs/atualizar.md`: o que rodar antes e depois e os cuidados, com pelo menos um item de lista ou bloco de código; sem nada a rodar, o item 'Nada a rodar além de Em toda atualização'. O P-30 do gate reprova o release sem ela." |

## Decisões do projeto aplicadas

- **Decisão do dono (fix-118-06):** o guia é regra do processo; a skill é onde o release lê os passos.
- **A confirmar 6:** a rule `sdd-fluxo-e-portao` não é alterada; só a skill.
- `FLX-07`: release com notas reais; o guia completa as notas com os passos.
- `DUP-01`: a skill aponta para `docs/atualizar.md` e não repete o conteúdo do guia.
- `GOV-01`: sem mudança na Constituição; sem ADR nova.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Passos do release | `.agents/skills/release-beta-forge-sdd/SKILL.md:10-16` | 7 passos, nenhum do guia | estender | É a skill que o release usa |
| Guia de atualização | `docs/atualizar.md` (#360) | uma seção por versão | reusar | Destino do passo novo |
| Checagem do guia no gate | `internal/gate/p30_guia.go` (feat-118-06d) | P-30 | reusar | O passo cita o P-30 como consequência |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-11`, `DUP-01`, `DUP-02`, `FLX-07`, `GOV-01`, `TST-03`.

Rules: `sdd-fluxo-e-portao`, `sdd-reuso-e-duplicacao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
grep -q 'docs/atualizar.md' .agents/skills/release-beta-forge-sdd/SKILL.md
grep -qE '^[0-9]+\. .*docs/atualizar\.md' .agents/skills/release-beta-forge-sdd/SKILL.md
# negativo: a skill não perde os 7 passos de hoje nem copia o texto do guia
[ "$(grep -cE '^[0-9]+\. ' .agents/skills/release-beta-forge-sdd/SKILL.md)" -ge 8 ]
grep -q 'sdd/releases/history.md' .agents/skills/release-beta-forge-sdd/SKILL.md
! grep -q 'forge queue reconcile' .agents/skills/release-beta-forge-sdd/SKILL.md
go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** a contagem `-ge 8` falha se o passo novo substituir um passo existente; o `! grep` falha se a skill copiar passos de versão do guia.
