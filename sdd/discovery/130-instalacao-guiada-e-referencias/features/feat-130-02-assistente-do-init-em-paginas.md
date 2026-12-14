# feat-130-02: o assistente do init em páginas, com logo e resumo antes de gravar

**Iniciativa:** 130-instalacao-guiada-e-referencias
**Origem:** 130 RN-1, RN-2, RN-3, RN-4, RN-8, D1 (`plan.md`, onda 1); assume a 128-11 e a parte de lista da 128-17
**Status:** aprovada em 06/12/2026 (spec mesclada em 390ce24)
**Tamanho:** M
**Depende de:** feat-130-01
**Telas do protótipo:** boas-vindas, nome, linguagem, assistente de IA, resumo e pronto

## Objetivo

O `init` interativo hoje é um formulário único de 7 campos, com termos técnicos e opções sem guia, e grava sem mostrar o resumo. Esta feature troca `survey.Run` por páginas do huh v0.3 (um `huh.NewGroup` por pergunta, Shift+Tab volta): boas-vindas com logo (RN-8), nome (vem da pasta), linguagem principal só com Node.js/TypeScript, Python, .NET e Go mais "Outra linguagem" (RN-4; "com guia" não aparece enquanto o catálogo da 128 não existir), assistente de IA, resumo com o plano do `--dry-run` e "Instalar"/"Cancelar", e no fim um único próximo passo (`/constitution`). Telemetria, nomenclatura, idioma e banco (D1) saem do assistente e ficam no padrão e nas flags. `--yes` segue sem perguntas.

## Modelo do módulo

**Enxuto** (`ARQ-11`): páginas, logo e resumo em `internal/survey` (único que importa `charmbracelet`); `cmd/forge-sdd/main.go` só liga o plano do `--dry-run` ao resumo e decide gravar (`ARQ-01`).

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/survey/survey.go` | `Run` em páginas; logo cheia com 60 colunas ou mais, só `forge` abaixo, sem cor com `NO_COLOR`, nunca sem TTY ou com `--json`; Rust e MongoDB saem da lista (seguem aceitos por `--stack` e `--db`) |
| `cmd/forge-sdd/main.go` (`runInitFlow`) | monta o plano com a mesma função do `--dry-run`, passa ao resumo e só grava com "Instalar" (RN-2, sem segunda lógica) |
| testes de `survey` e `cmd/forge-sdd` | testes nomeados abaixo |

## Decisões do projeto aplicadas

- **ADR-0018:** nada é gravado antes do "Instalar"; o resumo reusa o plano do `--dry-run` (`ARQ-05`).
- **130 D1:** banco, arquitetura, backend e frontend vão para a `/constitution`; `--db` fica.
- **ADR-0039 (rascunho da 128):** substituída em parte pela ADR-0040 (rascunho nesta pasta); a lista vem do catálogo só na 130-07.
- **Huh v0.3:** sem troca de versão aqui (a 128-09 está em backlog); quando ela vier, o assistente migra pelo construtor único da 128-01, sem dependência agora.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Formulário do `init` | `internal/survey/survey.go:12` (`Run`) | um `huh.NewGroup` com 7 campos | **estender** | vira páginas; mesmo `config.Config` |
| Flags do `init` | `cmd/forge-sdd/main.go` (`--yes`, `--dry-run`, `--stack`, `--db`, `--lang`, `--no-telemetry`, `--naming-convention`, `--agent`) | completas | **reusar** | RN-3 |
| Plano do `--dry-run` | `cmd/forge-sdd/main.go:115` (`runInitFlow`, `cfg.DryRun`) | lista de arquivos sem gravar | **reusar** | RN-2 (`DUP-01`) |
| Confirmação | `internal/survey/survey.go:222` (`RunConfirm`) | confirmação simples | **reusar** | "Instalar"/"Cancelar" |

## Dependências novas

`Nenhuma` (`SEG-07`): huh v0.3 já presente.

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-05`, `DUP-01`, `COD-05`, `TST-03`, `TST-04`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go test ./internal/survey -run '^(TestAssistenteUmaPerguntaPorPagina|TestLogoSomeSemTTYENoColor|TestStackSoComGuiaMaisOutra|TestTelemetriaNomenclaturaIdiomaForaDoAssistente)$' -count=1
go test ./cmd/forge-sdd -run '^(TestInitResumoAntesDeGravar|TestInitCancelarNoResumoNaoGrava|TestInitYesSemPerguntas)$' -count=1
# negativo: cancelar no resumo não grava nada
go test ./cmd/forge-sdd -list '^TestInitCancelarNoResumoNaoGrava$' | grep -x TestInitCancelarNoResumoNaoGrava >/dev/null
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestInitCancelarNoResumoNaoGrava` falha se existir qualquer arquivo novo na pasta depois de "Cancelar"; `TestLogoSomeSemTTYENoColor` falha se a logo sair sem TTY, com `--json` ou com cor sob `NO_COLOR`.

## Fica para depois

Pergunta da organização: 130-05. Lista vinda do catálogo e página de referências: 130-07.
