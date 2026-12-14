# feat-130-05: a pergunta da organização e o harness por projeto

**Iniciativa:** 130-instalacao-guiada-e-referencias
**Origem:** 130 jornada passo 3, RN-5, D4 (`plan.md`, onda 2)
**Status:** aprovada em 06/12/2026 (spec mesclada em 390ce24)
**Tamanho:** M
**Depende de:** feat-130-02, feat-130-04
**Telas do protótipo:** organização (um projeto, monorepo ou vários repositórios, com "detectado")

## Objetivo

Com a detecção pronta, o assistente ganha a página "Organização": mostra o que foi detectado (marcado "detectado", com a lista de projetos ou repositórios achados) e a pessoa confirma ou troca. O `.sddrc` grava `organizacao` e `projetos`. Monorepo: uma `sdd/` na raiz e o `stack.md` lista cada projeto e a linguagem dele. Vários repositórios: grava só na pasta de cima, nunca dentro dos repositórios filhos; o `stack.md` lista cada repositório; se a pasta de cima não for repositório git, o assistente oferece `git init` e põe cada filho no `.gitignore`. Com `--yes`, usa a detecção sem perguntar.

## Modelo do módulo

**Enxuto** (`ARQ-11`): página em `internal/survey`; campos do `.sddrc` em `internal/config`; gravação em `internal/scaffold`; `cmd/forge-sdd` só liga (`ARQ-01`). A regra "nunca dentro dos filhos" fica no `scaffold`, não no handler (`ARQ-10`).

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/survey/survey.go` | página "Organização" (antes da linguagem), opção detectada marcada |
| `internal/config/config.go` | `Sddrc.Organizacao`, `Sddrc.Projetos` (opcionais; `.sddrc` antigo segue válido) |
| `internal/scaffold/` (gravação do `stack.md` e checagem de destino) | lista de projetos no `stack.md`; recusa destino dentro de repositório filho; `git init` com argumentos explícitos e filhos no `.gitignore` |
| `cmd/forge-sdd/main.go` (`runInitFlow`) | chama `workspace.Detectar` e passa ao assistente |
| testes de `cmd/forge-sdd`, `internal/scaffold`, `internal/config` | testes nomeados abaixo |

## Decisões do projeto aplicadas

- **130 D4 e ADR-0040 D-2 (rascunho):** em vários repositórios, grava só na pasta de cima; restringe a decisão 3 da ADR-0025, com nota na ADR no mesmo PR (lição da 97).
- **ADR-0025:** o "hub" (ancestral com `sdd/.sddrc`) é a pasta de cima; `DisponivelViaHub` reusado.
- **ADR-0018:** `WriteFileSafe` e `checkSafeTarget` nos destinos.
- **130 D3:** só prepara cada repositório; esteira em vários repositórios é outra iniciativa.
- **Colisão com a 131-01/131-02:** se mexer em `internal/scaffold/scaffold.go` ou nos goldens, rebasear e rodar `go test ./internal/scaffold` inteiro antes do push (lição da 97).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Hub com `sdd/.sddrc` | `internal/scaffold/instalar_skill.go:74` (`DisponivelViaHub`) | ancestral com `.sddrc` | **reusar** | pasta de cima |
| Campos do `.sddrc` | `internal/config/config.go:34` (`Sddrc`) | `project`, `version`, `lang`, `stack`… | **estender** | dois campos opcionais |
| Detecção | `internal/workspace` (130-04) | `Detectar` | **reusar** | sem segunda lógica (`DUP-01`) |
| Plano e resumo | 130-02 (`runInitFlow`, resumo do `--dry-run`) | resumo antes de gravar | **reusar** | o resumo lista os projetos |

## Dependências novas

`Nenhuma` (`SEG-07`): `git` por subprocesso, já usado.

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-10`, `SEG-01`, `SEG-02`, `SEG-03`, `TST-03`, `TST-04`.

Rules: `sdd-arquitetura`, `sdd-seguranca`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go test ./cmd/forge-sdd ./internal/scaffold -run '^(TestInitPerguntaOrganizacaoComDetectado|TestMonorepoListaProjetosNoStackMd|TestVariosRepositoriosInstalaNaPastaDeCima|TestNaoGravaDentroDosRepositoriosFilhos|TestPastaDeCimaSemGitOfereceGitInit)$' -count=1
go test ./internal/config -run '^TestSddrcSemOrganizacaoSegueValido$' -count=1
# negativo: nada é gravado dentro dos repositórios filhos
go test ./internal/scaffold -list '^TestNaoGravaDentroDosRepositoriosFilhos$' | grep -x TestNaoGravaDentroDosRepositoriosFilhos >/dev/null
go test ./internal/scaffold -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestNaoGravaDentroDosRepositoriosFilhos` falha se qualquer arquivo for criado ou alterado dentro de uma subpasta com `.git` própria; `TestSddrcSemOrganizacaoSegueValido` falha se um `.sddrc` antigo deixar de carregar.

## Fica para depois

Esteira em vários repositórios (D3). Referências: onda 3.
