# feat-131-07: o perfil usa --agent e o Copilot sai do "A CONFIRMAR"

**Iniciativa:** 131-copilot-de-ponta-a-ponta
**Origem:** 131 D4, RN-5 (`plan.md`, onda 3)
**Status:** aprovada em 06/12/2026 (spec mesclada em 8838910); enfileirar só depois da 131-05 (o resultado dela decide o `--agent`)
**Tamanho:** M
**Depende de:** feat-131-05

## Objetivo

Com o roteiro real verde (131-05), o perfil `copilot` ganha `--agent {agent}` em `Args` (D4), com a mesma migração da 131-03, e deixa de ser "A CONFIRMAR". A mudança da linha do Copilot da ADR-0005 vai numa ADR curta (`FLX-05`). **Se a 131-05 mostrar que `--agent builder` não funciona**, esta feature sai sem o `--agent` (D4 "se não") e só tira o "A CONFIRMAR" e escreve a ADR e a documentação.

## Modelo do módulo

**Enxuto** (`ARQ-11`): perfil e migração em `internal/config`; ADR e documentos.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/config/forge_profiles.go` | `Args` com `--agent {agent}`; parágrafo "A CONFIRMAR" de `defaultProfiles` sem o `copilot` |
| `internal/config/forge.go` | migração: perfil igual ao padrão da 131-03 vira o novo; editado fica (mesmo caminho e mesmo aviso do preflight) |
| testes de `internal/config` | `TestPerfilCopilotUsaAgente` substitui e remove `TestPerfilCopilotSemAgenteAntesDoTeste` (`COD-04`) |
| `sdd/spec/adr/` (nova) | ADR curta que substitui a linha do Copilot da ADR-0005; número na Aprovação |
| `docs/pipeline.md`, templates do `.forge` (`LEIA-ME.md`) | o Copilot na esteira, com login e Node 22+ |

## Decisões do projeto aplicadas

- **ADR-0005:** linha do Copilot substituída em parte pela ADR nova; nota na ADR-0005 no mesmo PR (lição da 97).
- **131 D4 e RN-5:** `--agent` só depois do teste real.
- **ADR-0014 D-5:** argv sem modelo e esforço segue igual.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Perfil e migração | `internal/config/forge_profiles.go`, `forge.go:238-266` (131-03) | padrão novo sem `--agent` e migração do padrão antigo | **estender** | mais um padrão antigo na mesma lista (`DUP-01`) |
| Marcador `{agent}` | `forge_profiles.go:82` (perfil do `claude`) | expansão já existe | **reusar** | sem lógica nova |
| Comentário "A CONFIRMAR" | `forge_profiles.go:74` | lista gemini, copilot, codex e agy | **estender** | tira o `copilot` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`FLX-05`, `DUP-01`, `COD-04`, `COD-05`, `TST-02`, `TST-03`.

Rules: `sdd-fluxo-e-portao`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/config -run '^(TestPerfilCopilotUsaAgente|TestMigraPerfilCopilotComAgente|TestPerfilCopilotForaDoAConfirmar)$' -count=1
# negativo: o teste antigo sem --agent foi removido
test -z "$(go test ./internal/config -list '^TestPerfilCopilotSemAgenteAntesDoTeste$' | grep -x TestPerfilCopilotSemAgenteAntesDoTeste)"
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestPerfilCopilotForaDoAConfirmar` lê o comentário de `defaultProfiles` com `go/parser` e falha se o parágrafo "A CONFIRMAR" citar `copilot`, em qualquer ordem ou quebra de linha. `TestMigraPerfilCopilotComAgente` falha se um perfil editado for trocado.
