# feat-131-01: os agentes do VS Code no formato atual

**Iniciativa:** 131-copilot-de-ponta-a-ponta
**Origem:** 131 D1, D2, D3, RN-1, RN-4 (`plan.md`, onda 1)
**Status:** aprovada em 06/12/2026 (spec mesclada em 8838910)
**Tamanho:** M
**Depende de:** nenhuma

## Objetivo

O forge gera 10 `.github/chatmodes/*.chatmode.md`, formato que o VS Code 1.106 trocou por custom agents. Esta feature passa a gerar `.github/agents/<nome>.agent.md` com `name` e `description`, sem `tools` (D2) e sem `handoffs` (D3, RN-4). No `forge update`, o chatmode idêntico ao template anterior sai e o editado pela pessoa fica, com aviso (RN-1).

## Modelo do módulo

**Enxuto** (`ARQ-11`): sem pacote novo; templates e migração em `internal/scaffold`, orçamento em `internal/gate`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/scaffold/templates/.github/agents/*.agent.md.tmpl` (novos, 10) | mesmo corpo dos chatmodes; frontmatter só `name` e `description` |
| `internal/scaffold/templates/.github/chatmodes/` | sai inteira (`COD-04`) |
| `internal/scaffold/migrate.go` | `PlanObsoleteAgentArtifacts` passa a listar os `.chatmode.md` antigos: remove o idêntico ao template anterior, avisa o editado |
| `internal/scaffold/scaffold.go` | gera `.github/agents/` para o agente `copilot` |
| `internal/gate/gate.go` | orçamento `.github/chatmodes/*.md` vira `.github/agents/*.md` (`MaxRoleAdapterBytes`) |
| `internal/scaffold/testdata/golden/` e testes | goldens e testes nomeados abaixo |

## Decisões do projeto aplicadas

- **ADR-0018 e ADR-0025:** gravação segura dentro do projeto; arquivo editado pela pessoa é preservado (`shouldPreserve`).
- **131 D1, D2, D3:** `.agent.md` no lugar dos chatmodes; sem `tools`; sem `handoffs`.
- **ADR-0005:** os papéis são os mesmos; só muda o formato do arquivo do VS Code.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Chatmodes do Copilot | `internal/scaffold/templates/.github/chatmodes/` | 10 `.chatmode.md` com `tools: [read_file, ...]` | **estender** | viram `.agent.md` (D1, D2) |
| Remoção de artefato obsoleto | `internal/scaffold/migrate.go:294` (`PlanObsoleteAgentArtifacts`, feat 69-06) | remove só o idêntico ao template anterior | **reusar** | mesma regra (RN-1, `DUP-01`) |
| Teto dos adaptadores | `internal/gate/gate.go:842` (420 bytes) | orçamento por arquivo de papel | **estender** | padrão passa a `.github/agents/*.md` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-03`, `ARQ-11`, `DUP-01`, `SEG-02`, `COD-04`, `TST-02`, `TST-03`.

Rules: `sdd-arquitetura`, `sdd-seguranca`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/scaffold -run '^(TestCopilotGeraAgentMd|TestAgentMdTemNameEDescription|TestAgentMdSemHandoffs|TestUpdateRemoveChatmodeIgualAoTemplate|TestUpdatePreservaChatmodeEditado)$' -count=1
go test ./internal/gate -run '^TestOrcamentoAgentMd$' -count=1
test -z "$(ls internal/scaffold/templates/.github/chatmodes 2>/dev/null)"
test "$(ls internal/scaffold/templates/.github/agents/*.agent.md.tmpl | wc -l)" -eq 10
# negativo: chatmode editado pela pessoa não é apagado pelo update
go test ./internal/scaffold -list '^TestUpdatePreservaChatmodeEditado$' | grep -x TestUpdatePreservaChatmodeEditado >/dev/null
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestUpdatePreservaChatmodeEditado` falha se o `update` apagar um `.chatmode.md` diferente do template anterior ou não avisar dele. `TestAgentMdSemHandoffs` falha se algum `.agent.md` tiver `handoffs` ou `tools`.

## Fica para depois

`tools` com nomes estáveis (D2 "se não") e `--agent` no CLI ficam para a 131-07, depois do teste real (131-05).
