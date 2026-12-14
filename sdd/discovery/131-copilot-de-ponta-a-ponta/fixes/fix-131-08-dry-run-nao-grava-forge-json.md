# fix-131-08 — `--dry-run` não grava o forge.json ao migrar perfis de CLI

**Iniciativa:** 131-copilot-de-ponta-a-ponta
**Branch da spec:** `fix/131-08-dry-run-nao-grava-forge-json` (só spec; o código vai na branch da feature do split, pelo Builder)
**Origem:** decisão do dono em 06/12/2026, ao aceitar a feat-131-03 (PR #425)
**Status:** `spec-para-revisao`
**Tamanho:** P, uma feature (`feat-131-08a`)
**Aprovação da spec:** aprovada (vale com o merge deste PR pelo dono)
**Próximo passo:** aguardando o dono priorizar (Conferência 1 e merge depois)

## Descrição de negócio (release notes)

Os comandos com `--dry-run` deixam de alterar o `.forge/config/forge.json`. Antes, um `forge up --dry-run` (e outros cinco comandos) gravava o perfil do Gemini/agy normalizado e, com a feat-131-03, também o perfil do Copilot. Agora a normalização vale só em memória durante o comando. O arquivo é atualizado pelo `forge update` sem `--dry-run`.

## Problema

`config.LoadForgeConfig` (`internal/config/forge.go:238-266`) normaliza perfis de CLI legados e, se algo mudou (`changed`), grava o arquivo com `SaveForgeConfig`. Isso vale para o gemini/agy desde a fix 78 e, com a feat-131-03 (PR #425), para o perfil copilot idêntico ao padrão antigo (`migrateCopilotProfile`). Ler a configuração tem efeito colateral no disco. Os comandos com `--dry-run` chamam `LoadForgeConfig` (o `up` antes até de ler a flag, `cmd/forge-sdd/up.go:49` e `:60`) e gravam o forge.json, contra a `ARQ-05` ("`--dry-run` não tem efeito colateral no disco").

**Decisão do dono:** nenhuma migração ou normalização de config grava em dry-run, para Copilot e Gemini/agy juntos, com o menor desenho e sem uma segunda lógica.

## Feature Correlacionada

- **Origem:** `internal/config/forge.go` (`LoadForgeConfig`, `MigrateLegacyProfiles`). A gravação na leitura veio com a fix 78 (gemini → agy, arquivada, sem iniciativa ativa). A feat-131-03 (`migrateCopilotProfile`, PR #425) acrescentou o perfil copilot ao mesmo caminho.
- **Por que na 131:** a 131 está ativa e é dona do perfil do Copilot e da migração que entrou no PR #425. A dona da normalização do gemini (fix 78) está arquivada. Um fix só cobre os dois perfis, porque o caminho de gravação é o mesmo.

### Causa-raiz

1. **Ler grava.** `LoadForgeConfig` mistura duas responsabilidades: carregar (com normalização em memória) e persistir a migração (`if changed { _ = SaveForgeConfig(dir, cfg) }`). Nenhum chamador consegue carregar sem gravar (`COD-01`).
2. **O dry-run não tem como evitar.** O `DryRun` dos comandos não chega ao `config`, e os comandos chamam `LoadForgeConfig` por caminhos internos: `pipeline.Dispatch`, `pipeline.EnqueueGoalSteps`, `pipeline.Concepcao`, `pipeline.Condutor` e `scaffold.SyncAgentModels(dir, true)`.
3. **O erro da gravação some.** `_ = SaveForgeConfig(...)` descarta o erro (`COD-03`).

### Evidência

Binário de `main` (5cf4f3a), projeto descartável com o forge.json do teste `TestLoadForgeConfig_MigraEPersisteGeminiLegado` (perfil `gemini` com `command: "gemini"`). Hash do arquivo antes e depois de cada comando:

| Comando | Resultado | Caminho até `LoadForgeConfig` |
|---|---|---|
| `forge up --dry-run` | **gravou** | `cmd/forge-sdd/up.go:49` (antes de ler `--dry-run` em `:60`) |
| `forge pipeline observar --dry-run` | **gravou** | `cmd/forge-sdd/pipeline_observar.go:60`; também `pipeline.Condutor` (`internal/pipeline/condutor.go:136`) |
| `forge dispatch <feature> --dry-run` | **gravou** | `pipeline.Dispatch` (`internal/pipeline/dispatch.go:83`) |
| `forge pipeline toca-ai <id> --dry-run` | **gravou** | `pipeline.EnqueueGoalSteps` (`internal/pipeline/goal.go:285`) |
| `forge queue card --feature <f> --dry-run` | **gravou** | `pipeline.Concepcao` (`internal/pipeline/concepcao.go:91`) e `config.ResolverGestorConcepcao` |
| `forge update --dry-run` (projeto inicializado) | **gravou** | `reportAgentModels` → `scaffold.SyncAgentModels(dir, true)` (`internal/scaffold/agent_models.go:28`) |
| `pipeline init`, `queue reconcile`, `archive --concluidas`, `init`, `pipeline worktree gc`, `modulo instalar/remover`, `skills propose`, `session record`, `estimar`, `destroy`, `pipeline delegacao listar` (todos com `--dry-run`) | intacto | não chamam `LoadForgeConfig` no caminho do dry-run |

O perfil copilot da feat-131-03 passa pelo mesmo `changed`, então os seis comandos gravam também nesse caso.

## Desenho

O menor desenho é tirar a gravação da leitura. A persistência fica só no caminho que já existe para isso, `MigrateLegacyProfiles`, que o `forge update` sem `--dry-run` já chama (`scaffold.Run` → `applyStructureUpgrade`, dentro do `if !cfg.DryRun`, `internal/scaffold/scaffold.go:79-81` e `:157`).

1. **`internal/config/forge.go`:**
   - Uma função privada `loadForgeConfig(dir) (cfg, found, changed bool, err)` faz tudo o que `LoadForgeConfig` faz hoje (decodificação estrita, padrões, normalização do gemini/agy e do copilot, `Validate`) e devolve `changed`, sem gravar.
   - `LoadForgeConfig(dir)` mantém a assinatura e chama a privada, sem gravar. Os chamadores (cerca de 30 em `cmd/` e `internal/`) não mudam.
   - `MigrateLegacyProfiles(dir)` chama a privada e, se `changed`, grava com `SaveForgeConfig`. Devolve o erro da gravação com contexto (`fmt.Errorf("migrar perfis de %s: %w", ...)`, `COD-03`) em vez de descartá-lo.
   - A normalização é uma só (`DUP-01`): o bloco gemini/agy e o `migrateCopilotProfile` continuam onde estão, só com outro chamador.
2. **Nenhum comando muda.** Sem a gravação na leitura, nenhum `--dry-run` precisa passar flag ao `config`. Um comando novo com `--dry-run` não reabre o defeito.
3. **Comportamento em execução igual.** Todo comando continua usando o perfil normalizado, em memória. A diferença é só no disco: um forge.json legado continua legado até o `forge update` sem `--dry-run`. Comandos só de leitura (`status`, `doctor`, `brief`) também deixam de gravar.

**Alternativa descartada:** manter a gravação na leitura e criar uma variante "sem gravar" para os seis comandos. Exige levar o `DryRun` até `Dispatch`, `EnqueueGoalSteps`, `Concepcao`, `Condutor` e `SyncAgentModels`, cria duas portas de entrada para a mesma leitura, e cada comando novo com `--dry-run` teria que lembrar de usar a variante certa.

**Ordem:** a `feat-131-08a` sai depois da feat-131-03 mesclada (PR #425), para cobrir o copilot no mesmo teste. Se o dono priorizar antes, a feature cobre só o gemini/agy, e a 131-03 rebaseia trocando a asserção "persiste no Load" pela do item abaixo.

**Testes que mudam:** `TestLoadForgeConfig_MigraEPersisteGeminiLegado` (`internal/config/forge_test.go:184`) passa a provar a persistência por `MigrateLegacyProfiles`. Na feat-131-03, `TestMigraPerfilCopilotPadraoAntigo` (`internal/config/forge_copilot_test.go`, "persiste: a próxima leitura já vem do disco migrado") passa a fazer a segunda leitura depois de `MigrateLegacyProfiles`.

## Modelo do módulo

**Enxuto** (`ARQ-11`). Muda uma função de `internal/config` e o seu par de persistência. Não há pacote, tipo exportado nem flag novos. O `cmd/` só ganha testes.

## Decisões do projeto aplicadas

- **ARQ-05 / Regra 9:** `--dry-run` não tem efeito colateral no disco. O fix garante isso por construção para a configuração.
- **feat-131-03** (perfil copilot com flags confirmadas, PR #425): a `migrateCopilotProfile` fica como está; só deixa de gravar na leitura.
- **Fix 78** (gemini → agy): a normalização continua, em memória e no `forge update`.
- **ADR-0022** (spec numa branch, código em uma branch por feature): seguida.
- `ARQ-01`: a regra fica em `internal/config`; o `cmd/` não muda. `COD-01`: carregar e persistir separados. `COD-03`: o erro da gravação deixa de ser descartado em `MigrateLegacyProfiles`. `DUP-01`: uma normalização, um caminho de persistência.
- **Fluxos:** "Pipeline Multi-Sessão" não muda. O `forge update` continua migrando o forge.json.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Persistência explícita da migração | `config.MigrateLegacyProfiles` (`internal/config/forge.go:271`) | Existe, mas só chama `LoadForgeConfig` e depende da gravação dele | Vira o único lugar que grava |
| Chamada da migração no update | `scaffold.applyStructureUpgrade` (`internal/scaffold/scaffold.go:157`), só fora do dry-run | Serve | Reusar, sem mudança |
| Normalização gemini/agy e copilot | `LoadForgeConfig` e `migrateCopilotProfile` (PR #425) | Servem | Ficam na função privada, sem cópia |
| Teste de dry-run do `up` | `TestUp_NaoGravaForgeJSON` (`cmd/forge-sdd/up_sessions_test.go:90`) | Usa forge.json atual, sem perfil legado; passa com o defeito | Novos testes com perfil legado |
| Helpers de teste do `cmd` | `runRoot`, `pipelineDir` (`cmd/forge-sdd`) | Servem | Reusar nos testes negativos |
| Skills e auto-skills | `.agents/skills/` | Nada sobre migração de config | Nenhuma muda |

## Dependências novas

Nenhuma (`ARQ-04`, `SEG-07`).

## Rules e IDs da Constituição Aplicáveis

| Rule | IDs |
|---|---|
| `sdd-arquitetura` | `ARQ-01`, `ARQ-05`, `ARQ-11` |
| `sdd-codigo-e-testes` | `COD-01`, `COD-02`, `COD-03`, `COD-04`, `TST-01`, `TST-02` |
| `sdd-reuso-e-duplicacao` | `DUP-01`, `DUP-02` |
| `sdd-fluxo-e-portao` | `FLX-01`, `FLX-02`, `GOV-01` |

## Split proposto

| Feature | Tamanho | Depende de | Arquivos principais |
|---|---|---|---|
| `feat-131-08a` leitura do forge.json sem gravar | P | feat-131-03 mesclada (recomendado) | `internal/config/forge.go`, `internal/config/forge_test.go`, `internal/config/forge_copilot_test.go`, `cmd/forge-sdd/*_test.go` (testes negativos por comando) |

## Testes a escrever (`TST-01`)

Cada teste negativo de comando cria o projeto com forge.json legado (perfil `gemini` com `command: "gemini"` e, depois da 131-03, perfil copilot igual ao padrão antigo), roda o comando com `--dry-run` e compara os bytes do arquivo antes e depois.

| Teste | Pacote | Prova |
|---|---|---|
| `TestLoadForgeConfig_NaoGravaPerfilLegado` | `config` | Negativo: bytes iguais depois do `Load`; o `cfg` devolvido já vem normalizado (gemini/agy e copilot) |
| `TestMigrateLegacyProfiles_PersistePerfilLegado` | `config` | Grava os dois perfis migrados; a próxima leitura não tem mudança |
| `TestMigrateLegacyProfiles_ErroDeGravacaoVolta` | `config` | Pasta só de leitura: o erro volta com contexto, não some |
| `TestUp_DryRunNaoMigraForgeJSON` | `cmd/forge-sdd` | Negativo: `up --dry-run` |
| `TestPipelineObservar_DryRunNaoMigraForgeJSON` | `cmd/forge-sdd` | Negativo: `pipeline observar --dry-run` |
| `TestDispatch_DryRunNaoMigraForgeJSON` | `cmd/forge-sdd` | Negativo: `dispatch <feature> --dry-run` |
| `TestTocaAi_DryRunNaoMigraForgeJSON` | `cmd/forge-sdd` | Negativo: `pipeline toca-ai <id> --dry-run` |
| `TestQueueCard_DryRunNaoMigraForgeJSON` | `cmd/forge-sdd` | Negativo: `queue card --feature <f> --dry-run` |
| `TestUpdate_DryRunNaoMigraForgeJSON` | `cmd/forge-sdd` | Negativo: `update --dry-run` num projeto inicializado |
| `TestRun_MigraPerfilLegadoNoForgeJSON` | `scaffold` | `scaffold.Run` sem dry-run (caminho do `forge update`) grava o perfil migrado |

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
# negativo: a leitura não grava (nenhum SaveForgeConfig dentro de LoadForgeConfig)
if awk '/^func LoadForgeConfig\(/,/^}/' internal/config/forge.go | grep -n 'SaveForgeConfig'; then exit 1; fi
# negativo: LoadForgeConfig não grava o perfil legado; MigrateLegacyProfiles grava
go test ./internal/config -list 'TestLoadForgeConfig_NaoGravaPerfilLegado' | grep -F 'TestLoadForgeConfig_NaoGravaPerfilLegado'
go test ./internal/config -list 'TestMigrateLegacyProfiles_PersistePerfilLegado' | grep -F 'TestMigrateLegacyProfiles_PersistePerfilLegado'
go test ./internal/config -list 'TestMigrateLegacyProfiles_ErroDeGravacaoVolta' | grep -F 'TestMigrateLegacyProfiles_ErroDeGravacaoVolta'
go test ./internal/config -run 'TestLoadForgeConfig_NaoGravaPerfilLegado|TestMigrateLegacyProfiles_PersistePerfilLegado|TestMigrateLegacyProfiles_ErroDeGravacaoVolta' -count=1
# negativo: cada comando com --dry-run que chama LoadForgeConfig deixa o forge.json intacto
go test ./cmd/forge-sdd -list 'TestUp_DryRunNaoMigraForgeJSON' | grep -F 'TestUp_DryRunNaoMigraForgeJSON'
go test ./cmd/forge-sdd -list 'TestPipelineObservar_DryRunNaoMigraForgeJSON' | grep -F 'TestPipelineObservar_DryRunNaoMigraForgeJSON'
go test ./cmd/forge-sdd -list 'TestDispatch_DryRunNaoMigraForgeJSON' | grep -F 'TestDispatch_DryRunNaoMigraForgeJSON'
go test ./cmd/forge-sdd -list 'TestTocaAi_DryRunNaoMigraForgeJSON' | grep -F 'TestTocaAi_DryRunNaoMigraForgeJSON'
go test ./cmd/forge-sdd -list 'TestQueueCard_DryRunNaoMigraForgeJSON' | grep -F 'TestQueueCard_DryRunNaoMigraForgeJSON'
go test ./cmd/forge-sdd -list 'TestUpdate_DryRunNaoMigraForgeJSON' | grep -F 'TestUpdate_DryRunNaoMigraForgeJSON'
go test ./cmd/forge-sdd -run 'TestUp_DryRunNaoMigraForgeJSON|TestPipelineObservar_DryRunNaoMigraForgeJSON|TestDispatch_DryRunNaoMigraForgeJSON|TestTocaAi_DryRunNaoMigraForgeJSON|TestQueueCard_DryRunNaoMigraForgeJSON|TestUpdate_DryRunNaoMigraForgeJSON' -count=1
# o forge update sem --dry-run continua migrando
go test ./internal/scaffold -list 'TestRun_MigraPerfilLegadoNoForgeJSON' | grep -F 'TestRun_MigraPerfilLegadoNoForgeJSON'
go test ./internal/scaffold -run 'TestRun_MigraPerfilLegadoNoForgeJSON' -count=1
# sem regressão
go test ./internal/config ./internal/scaffold ./internal/pipeline ./cmd/forge-sdd -count=1
go vet ./...
```

## Fora de escopo

- Migrar o forge.json no ramo do `forge update` que só acrescenta agentes (`scaffold.RunAgents`), que hoje não chama `MigrateLegacyProfiles`. O perfil continua normalizado em memória.
- Tratar o erro de `MigrateLegacyProfiles` no `applyStructureUpgrade` (hoje `_, _ =`). Fica como está para não fazer o `update` falhar num forge.json inválido.
- Outras gravações em dry-run fora da configuração. O levantamento acima só achou esta.
