# feat-130-07: referências no init, no update e nas sessões

**Iniciativa:** 130-instalacao-guiada-e-referencias
**Origem:** 130 jornada passos 4 e 5, RN-4, RN-6, RN-7, D2, D6 (`plan.md`, onda 3); assume a 128-21 e o resto da 128-17
**Status:** aprovada em 06/12/2026 (spec mesclada em 390ce24); **fora da fila** até a 130-06 e a 128-16 estarem na principal
**Tamanho:** G
**Depende de:** feat-130-02, feat-130-06 (externas: 128-16 com `catalogo.Opcoes` e 128-18 com a instalação do arsenal e o `doctor` mostrando a origem)
**Telas do protótipo:** repositórios de referência (lista com tipo, "+ Adicionar outro") e linguagem vinda do catálogo

## Objetivo

Liga as referências tipadas à pessoa: página "Repositórios de referência" (antes da linguagem) com "Não, usar o padrão do forge" ou uma lista com tipo por item e "+ Adicionar outro"; a lista de linguagens passa a vir de `catalogo.Opcoes("stack")` ("Outra" pede o nome); `internal/scaffold` grava cada destino com `WriteFileSafe` e preserva edição; origem privada põe o destino no `.gitignore` (D6) e o endereço privado fica em `.forge/config/`; flags `--referencia tipo=url` (repetível), `--sem-referencia` e `--sem-documentos` (fora do assistente); `update` troca o commit só com confirmação; a skill de cada sessão aponta o seu tipo (RN-7); `doctor` lista as referências.

## Modelo do módulo

**Enxuto** (`ARQ-11`): página em `internal/survey`; flags em `cmd/forge-sdd` (`ARQ-01`); endereço privado em `internal/config`; gravação em `internal/scaffold`; checagem em `internal/doctor`. Máximo de 7 tasks internas; se passar disso, quebra em duas features na hora de enfileirar.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/survey/` | página de referências; lista do catálogo |
| `cmd/forge-sdd/` (`init`, `update`) | flags e confirmação de troca de commit |
| `internal/config/` | endereço privado em `.forge/config/` |
| `internal/scaffold/` | destinos por tipo, `shouldPreserve` nos destinos novos, `.gitignore` |
| `internal/scaffold/templates/.agents/skills/` e `.agents/skills/` | cada skill aponta o seu tipo (RN-7), dentro do orçamento de bytes |
| `internal/doctor/` | lista de referências e origem do catálogo |

## Decisões do projeto aplicadas

- **Dependência externa:** `catalogo.Opcoes` (128-16) e o arsenal instalado com `doctor` mostrando a origem (128-18); a 128 está em backlog.
- **130 D2 e D6; RN-12 e RN-13 da 128.**
- **ADR-0018:** `WriteFileSafe` e preservação de edição.
- **Colisão com a 131-03:** a 131-03 enche a `sdd-concepcao/SKILL.md.tmpl` até 2.048 bytes; o ponteiro de tipo aqui precisa caber depois dela (rodar `go test ./internal/scaffold` e o `forge gate` inteiros depois do rebase).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Assistente em páginas | 130-02 (`internal/survey/survey.go`) | páginas e resumo | **reusar** | nova página |
| Referências tipadas | 130-06 (`internal/catalogo/referencias.go`) | tipos e destinos | **reusar** | sem segunda lógica (`DUP-01`) |
| Preservação de edição | `internal/scaffold` (`shouldPreserve`) | preserva arquivo editado | **estender** | destinos novos |
| Checagens do doctor | `internal/doctor` | lista de checagens | **estender** | referências |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-06`, `DUP-01`, `SEG-02`, `SEG-04`, `TST-03`, `TST-04`.

Rules: `sdd-arquitetura`, `sdd-seguranca`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go test ./cmd/forge-sdd ./internal/doctor ./internal/scaffold -run '^(TestInitAdicionaVariasReferencias|TestUpdateTrocaCommitSoComConfirmacao|TestSkillsApontamOTipoCerto|TestDoctorListaReferencias|TestEnderecoPrivadoFicaForaDoGit|TestInitSemReferenciaNaoUsaRede|TestDoctorMostraOrigemDoCatalogo|TestListaDoAssistenteVemDoCatalogo|TestOutroPedeNome|TestDestinoDeOrigemPrivadaNoGitignore|TestDestinosNovosPreservamEdicao|TestInitPerguntaReferenciasAntesDaLinguagem|TestFlagSemDocumentosNaoInstalaCatalogo)$' -count=1
# negativo: endereço privado nunca vai para arquivo versionado
go test ./cmd/forge-sdd ./internal/doctor ./internal/scaffold -list '^TestEnderecoPrivadoFicaForaDoGit$' | grep -x TestEnderecoPrivadoFicaForaDoGit >/dev/null
scripts/sandbox-instalacao.sh todos --sem-interacao
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestEnderecoPrivadoFicaForaDoGit` falha se o endereço de uma referência privada aparecer em arquivo fora de `.forge/config/` ou fora do `.gitignore`; `TestInitSemReferenciaNaoUsaRede` falha se o `init` sem referência abrir conexão.

## Fica para depois

Editar referências depois do `init` (fora do plano).
