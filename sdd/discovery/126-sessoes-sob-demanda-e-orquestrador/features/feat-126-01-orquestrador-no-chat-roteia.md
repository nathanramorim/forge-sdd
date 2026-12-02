# feat-126-01: o orquestrador do chat roteia pela tabela

**Iniciativa:** 126-sessoes-sob-demanda-e-orquestrador (absorve a 107, se o dono aprovar a decisão 1)
**Origem:** 107-01 e 107-04; 126 (antiga feat-126-02, parte do roteamento)
**Status:** proposta (aguarda leitura do dono; não enfileirada)
**Tamanho:** M
**Depende de:** nenhuma

## Objetivo

O dono já trabalha assim: escreve no chat, a sessão escolhe o subagente, delega em worktree isolado e devolve um menu. Desde a 5.3.3 isso está escrito como instrução solta (regra "Quem executa", `.agents/rules/sdd-fluxo-e-portao.md:11`; `/implementar` com subagentes em worktree, `.agents/skills/sdd-build/references/implementar.md:29`). Falta o contrato: qual papel atende cada intenção, em que modo, com que isolamento e com qual portão. Sem isso, cada sessão decide de um jeito e quem adota o forge não recebe o padrão.

Esta feature cria a tabela de roteamento como dado validável, um comando que a consulta e a reference do papel Orquestrador.

## Modelo do módulo

**Enxuto** (`ARQ-11`): um arquivo novo em `internal/pipeline` (conceito dono: "Pipeline Multi-Sessão", `DUP-01`). Sem estado em disco.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/pipeline/roteamento.go` (novo) | tabela `Rotas` e `Rotear(intencao string, agentesDir string) (Rota, error)` |
| `cmd/forge-sdd/pipeline_rota.go` (novo) | `forge pipeline rota --intencao <x> [--json]`; só adapta flags (`ARQ-01`) |
| `.agents/skills/sdd-operacao/references/orquestrador.md` (novo) e template | briefing completo, novo ou retomar, portão da rota, menu com recomendada, "abrir pasta" |
| `.agents/skills/sdd-operacao/SKILL.md` e template | uma linha na tabela de referências |
| `.agents/rules/sdd-fluxo-e-portao.md` e template | "Quem executa" aponta para a reference (uma frase) |
| goldens do scaffold | atualizados juntos (`TST-02`) |

### Contrato

```go
type Rota struct {
    Intencao    string // discovery, conferencia-spec, implementar, conferencia-entrega, corrigir, arquivar, migrar, status
    Papel       string // nome em .claude/agents (pm-architect, builder, reviewer, governance, archivist, migrator) ou "orquestrador"
    Modo        string // novo | retomar-em-ajuste | sempre-novo
    Isolamento  string // worktree-da-spec | worktree-da-feature | somente-leitura | nenhum
    Portao      string // verificar-spec | verificar-entrega | dry-run | nenhum
}
```

- **Spec:** a rota termina com o PR em draft e a Conferência 1. Quem aprova é o dono, ao mesclar o PR (ADR-0035 D-8). Não existe mais [Seguir] nem mescla pelo adaptador.
- **Implementar:** papel `builder`, split dentro do `plan.md` aprovado; feature dependente só abre com a predecessora `merged` (`PodeComecar`, `internal/pipeline/onda.go:46`).
- **Revisão:** sempre executor novo e somente leitura.
- **Arquivar:** a partir da principal.
- **Status ou conversa:** o próprio orquestrador, sem delegar.

## Decisões do projeto aplicadas

- **ADR-0004:** o Go decide a tabela; o modelo decide o conteúdo do briefing.
- **ADR-0005:** o papel resolve o agente por `CLIFor`; a rota não escolhe CLI.
- **ADR-0034 D-3:** o orquestrador não escreve arquivo versionado, não aprova, não mescla.
- **ADR-0035 D-8:** aprovação da spec e do fix é o merge do dono.
- **ADR-0003:** o conteúdo vai em `references/`; nenhuma definição de agente cresce.
- **Junção (decisão 2 do dono):** se aprovada, este PR acrescenta à ADR-0034 uma nota: "o executor padrão é o subagente no chat; a sessão é o segundo executor" (`GOV-01`).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Regra de quem executa | `.agents/rules/sdd-fluxo-e-portao.md:11` | o chat orquestra subagentes sem worker ativo | **estender** (aponta para a reference) | `DUP-01` |
| Handoff do `/implementar` | `sdd-build/references/implementar.md:27-29`, `forge queue opcoes` (`cmd/forge-sdd/queue.go:148`) | seleção única e paralelo em worktree | **reusar** na rota `implementar` | `DUP-01` |
| Dependência mesclada | `onda.go:46` (`PodeComecar`) | só `merged` libera | **reusar** | `DUP-01` |
| Agente "Líder (Orquestrador)" | `.claude/agents/lider.md`, `launcher.go:125` | sessão de topo do `forge up`, sem ferramenta de subagente | **não reusar** como orquestrador do chat | `DUP-03` |
| Laço do modo chat | `laco.go:124` (`RunChat`) | sem chamador em `cmd/` | **não tocar** | fora do escopo |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-06`, `ARQ-11`, `COD-01`, `COD-04`, `DUP-01`, `DUP-03`, `DUP-10`, `FLX-01`, `SEG-01`, `TST-02`, `TST-03`, `GOV-01`.

Rules: `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-fluxo-e-portao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/pipeline -list 'TestRoteamentoCobreTodasAsIntencoes' | grep -F 'TestRoteamentoCobreTodasAsIntencoes'
go test ./internal/pipeline -list 'TestRoteamentoIntencaoDesconhecidaEPapelInexistenteFalham' | grep -F 'TestRoteamentoIntencaoDesconhecidaEPapelInexistenteFalham'
go test ./internal/pipeline -list 'TestRoteamentoSplitPeloBuilderEDependenteEspera' | grep -F 'TestRoteamentoSplitPeloBuilderEDependenteEspera'
go test ./internal/pipeline -list 'TestRoteamentoSpecSoVoltaPeloMergeDoDonoEArquivarDaPrincipal' | grep -F 'TestRoteamentoSpecSoVoltaPeloMergeDoDonoEArquivarDaPrincipal'
go test ./cmd/forge-sdd -list 'TestPipelineRotaRecusaIntencaoDesconhecida' | grep -F 'TestPipelineRotaRecusaIntencaoDesconhecida'
go test ./internal/pipeline -run 'TestRoteamento' -count=1
go test ./cmd/forge-sdd -run 'TestPipelineRota' -count=1
go test ./internal/scaffold -count=1
# negativo: intenção desconhecida e papel inexistente são recusados
go test ./internal/pipeline -run 'TestRoteamentoIntencaoDesconhecidaEPapelInexistenteFalham' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestRoteamentoIntencaoDesconhecidaEPapelInexistenteFalham` falha se uma intenção fora da tabela devolver rota, ou se um papel ausente de `.claude/agents/` for aceito. `TestRoteamentoSpecSoVoltaPeloMergeDoDonoEArquivarDaPrincipal` falha se a rota de spec tiver qualquer passo de mescla pelo agente ou pelo Forge. `TestPipelineRotaRecusaIntencaoDesconhecida` falha se o comando sair com código 0 para intenção desconhecida.
