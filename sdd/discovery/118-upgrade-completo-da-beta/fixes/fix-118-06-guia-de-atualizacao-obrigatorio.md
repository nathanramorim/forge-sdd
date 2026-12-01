# fix-118-06 — O guia de atualização vira regra: o gate exige a seção da versão e o `forge update` mostra os passos

**Branch da spec:** `fix/118-06-guia-de-atualizacao-obrigatorio`; **da correção:** uma branch por feature do split, a partir da principal
**Origem:** iniciativa 118 (dona do `forge update` e da skill `release-beta-forge-sdd`, proposta no `/archive` dela). Alvo: **5.3.5-beta**.
**Tamanho:** `M` (três features `S`)
**Depende de:** PR #360 (`docs/atualizar.md`), já na `main` (`8643e9a`)
**Status:** `spec` para revisão

**Decisão do dono (01/12/2026):** "essas informações do que rodar na nova versão é importante ter em um guia, pelo menos da versão". O guia existe (`docs/atualizar.md`, #360) e passa a ser **regra do processo, no gate e no `forge update`**.

## Sintoma

O guia `docs/atualizar.md` foi escrito à mão depois da 5.3.4-beta, quando o dono perguntou o que rodar. Nada obriga a escrever a seção da próxima versão: o commit `release: 5.3.5-beta` passa no `forge gate` sem ela. E quem roda `forge update` não vê os passos: precisa saber que o guia existe e abrir o arquivo.

## Feature Correlacionada

- **Arquivos de origem:** `../features/` da 118 (update completo, 118-01 a 118-07) e a skill `.agents/skills/release-beta-forge-sdd/SKILL.md`, proposta no `/archive` da 118 (#285). O gate de release é o P-28 da feat-106-41c (`internal/gate/p28_history.go`).
- **Causa-raiz:** o processo de release tem três pontos de verdade (notas no `history.md`, P-28 no gate, skill de release) e nenhum cita o guia. O `forge update` (`updateFlow` em `cmd/forge-sdd/main.go`) termina no `printSummaryReport` sem ler nada do que mudou entre a versão do projeto e a nova.
- **Evidência:** `grep -rn "atualizar.md" internal cmd .agents/skills` vazio em `8643e9a`; a skill de release tem 7 passos e nenhum é o guia; os passos da 5.3.4-beta (`forge queue reconcile`) só existem no `history.md` e no guia, e o `forge update` da 5.3.4 não os mostra.

## Comportamento esperado

1. **Gate (P-30):** se o intervalo `merge-base(base, HEAD)..HEAD` tem um commit `release: X.Y.Z` (o mesmo critério do P-28), o `docs/atualizar.md` do HEAD precisa ter a seção `## X.Y.Z` ou `## X.Y.Z-<sufixo>` com pelo menos um passo. Sem a seção, ou com a seção vazia, **reprova**. Sem commit de release no intervalo, o P-30 passa sem olhar o guia.
2. **Passo** é um item de lista (`- `, `* ` ou `N. `) ou um bloco de código cercado por crases, entre o título da seção e o próximo `## `.
3. **Projeto sem guia:** se o `docs/atualizar.md` não existe nem no merge-base nem no HEAD, o P-30 passa com a evidência "projeto sem guia de atualização" (o gate roda também nos projetos dos usuários). Se o guia existia no merge-base e a branch o apaga num commit de release, reprova.
4. **`forge update`:** depois do resumo de uma troca de versão, mostra as seções do guia com versão `V` tal que `anterior < V <= nova` (comparação de `config.CompareVersions`, que ignora o sufixo), da mais antiga para a mais nova, e por último o link do guia. `anterior` é a de `sdd/.sdd-version` (ou do `.sddrc`, como já é hoje).
5. **Intervalo vazio** (projeto já na versão nova, downgrade ou só troca de sufixo, por exemplo `5.3.4-beta` para `5.3.4`): nada é impresso.
6. **Versão desconhecida:** versão anterior que não é `X.Y.Z` (vazia, `dev`) ou versão nova acima da maior seção do guia embutido (por exemplo `--upgrade` para uma versão do NPM mais nova que o binário): imprime as seções conhecidas do intervalo, se houver, e o link do guia.
7. **`--dry-run`:** mostra o mesmo bloco, com a versão do plano como nova, e não grava nada (`ARQ-05`).
8. **Guia no binário:** o texto chega ao binário por `embed` a partir do próprio `docs/atualizar.md`, uma fonte só (`DUP-01`, `ARQ-03`). Nenhum template, string ou cópia repete o texto.
9. **Skill de release:** a `release-beta-forge-sdd` ganha o passo "escreva a seção `## X.Y.Z-beta` em `docs/atualizar.md` (o que rodar antes, depois e os cuidados)", junto das notas do `history.md`.

## Modelo do módulo

**Enxuto** (`ARQ-11`): um pacote pequeno de domínio (`internal/guia`: ler seções e filtrar o intervalo), um arquivo `embed` sem lógica, um check novo em `internal/gate` e uma chamada no fim do `updateFlow`. Sem comando, flag, estado ou arquivo gravado novo.

## Decisões do projeto aplicadas

- **ADR-0002 (layout por iniciativa):** a spec fica em `sdd/discovery/118-upgrade-completo-da-beta/fixes/`.
- **ADR-0022 (branch da spec primeiro):** esta branch leva só a spec; o código vai numa branch por feature.
- **feat-106-41c (P-27, P-28, P-29):** o P-30 segue o mesmo formato (`CheckResult`, `--base`, `branchMergeBase`, `layout.Git` com argv explícito) e reusa a detecção de `release: X.Y.Z`, extraída para uma função comum (`DUP-01`). O P-28 não muda de comportamento.
- **feat-118-06b (update `--dry-run` completo):** o bloco do guia entra no dry-run sem efeito no disco (`ARQ-05`).
- **ARQ-01/ARQ-02:** `cmd/forge-sdd` só chama `guia` e imprime; o filtro e a leitura das seções ficam em `internal/guia`, que o gate também usa.
- **ARQ-03:** o guia é asset embutido, com fonte única no repositório.
- **FLX-07:** release com notas reais; o guia completa as notas com os passos.
- Nenhuma mudança na Constituição; sem ADR nova (`GOV-01`).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| detecção do commit de release | `internal/gate/p28_history.go` (`releaseRe`, laço do `git log`) | `release: X.Y.Z` no intervalo | **estender**: extrair `releaseVersions(dir, mb)` e usar no P-28 e no P-30 | `DUP-01` |
| merge-base e git seguro | `p28_history.go` (`branchMergeBase`), `layout.Git` | refs validadas, argv explícito | **reusar** | `SEG-03` |
| comparação de versões | `internal/config` (`CompareVersions`, `parseSemver`) | `X.Y.Z`, ignora sufixo | **reusar**; acrescentar `config.ValidaVersao` só se faltar como saber que a versão é `X.Y.Z` | `DUP-01` |
| versão do projeto | `config.ReadProjectVersion`, já lida no `updateFlow` | `projectVersion` | **reusar** | sem segunda leitura |
| texto do guia | `docs/atualizar.md` (#360) | uma seção por versão | **reusar** como fonte única, via `embed` | `ARQ-03`, `DUP-01` |
| `embed` de assets | `internal/scaffold/scaffold.go` (`templatesFS`), `instrucao.go` (`v50`) | `//go:embed` em pacote ao lado dos arquivos | **criar** `docs/atualizar.go` (pacote `docs`, só a variável embutida) | o `go:embed` não sobe diretório; mover o guia quebraria os links do README, do `npm/README.md` e do `history.md` |
| fim do update e dry-run | `cmd/forge-sdd/main.go` (`updateFlow`, `printSummaryReport`, `printPlanoCompleto`) | ponto final das duas rotas | **estender** | sem rota nova |
| passos do release | `.agents/skills/release-beta-forge-sdd/SKILL.md` | 7 passos, nenhum do guia | **estender** | é a skill que o release usa |
| conceito "guia de atualização" | `sdd/spec/concepts.md` | ausente | **criar** a linha (`internal/guia`) | `DUP-01` |

## Split proposto

| Feature | Escopo | Depende de | Tamanho |
|---|---|---|---|
| `fix-118-06a` gate P-30 | `internal/guia` (`Secoes`, `Secao`, `TemPasso`), `releaseVersions` comum, `checkP30Guia`, ligação no `RunChecks` junto do P-28, linha em `concepts.md` | — | `S` |
| `fix-118-06b` guia no `forge update` | `docs/atualizar.go` (`embed`), `guia.Intervalo(texto, anterior, nova)`, impressão no fim do update e do dry-run | 06a (`internal/guia`) | `S` |
| `fix-118-06c` skill do release | passo novo na `release-beta-forge-sdd` | — | `S` |

O release 5.3.5-beta é o primeiro sob o P-30: o seu commit de release precisa da seção `## 5.3.5-beta`.

## Arquivos que toca

- 06a: `internal/guia/guia.go` e teste (novos); `internal/gate/p28_history.go` (extração), `internal/gate/p30_guia.go` e teste (novos), `internal/gate/gate.go` (uma linha); `sdd/spec/concepts.md`.
- 06b: `docs/atualizar.go` (novo, só `//go:embed atualizar.md`); `internal/guia/intervalo.go` e teste; `cmd/forge-sdd/main.go` e um teste novo em `cmd/forge-sdd`.
- 06c: `.agents/skills/release-beta-forge-sdd/SKILL.md`.

## Impacto e riscos

- Release sem a seção para no gate do CI (`--mode bloqueio`). O custo é pequeno: o guia é curto e o release é raro.
- Release sem nada a rodar ainda precisa de um passo; a seção pode dizer só "Nada a rodar além de 'Em toda atualização'" como item de lista.
- Um arquivo `.go` em `docs/` entra no deploy da LP (que publica `docs/`) e marca a LP como desatualizada quando muda. Inofensivo, mas visível (ver A confirmar 1).
- O binário fica alguns KB maior.
- O guia mostrado é o do binário: um `--upgrade` para uma versão mais nova que o binário cai no link (item 6).
- Mudança de texto do guia depois do release só chega a quem instalar o binário seguinte.

## Dependências novas

Nenhuma (`SEG-07`): `embed`, `regexp` e `strings` da stdlib.

## Rules e IDs da Constituição Aplicáveis

Rules `sdd-arquitetura.md`, `sdd-codigo-e-testes.md`, `sdd-fluxo-e-portao.md`, `sdd-reuso-e-duplicacao.md`, `sdd-seguranca.md`.
IDs: `ARQ-01`, `ARQ-02`, `ARQ-03`, `ARQ-05`, `ARQ-11`, `COD-01`, `COD-03`, `COD-05`, `DUP-01`, `DUP-02`, `SEG-03`, `SEG-07`, `TST-01`, `TST-02`, `TST-05`, `FLX-01`, `FLX-07`, `GOV-01`.

## Critérios de Aceitação Executáveis

### fix-118-06a — gate P-30

```bash
set -o pipefail
T='^(TestP30_ReleaseComSecaoPassa|TestP30_ReleaseComSecaoBetaPassa|TestGuia_SecoesEPassos)$'
[ "$(go test ./internal/gate ./internal/guia -list "$T" | grep -o '^Test' | wc -l)" -eq 3 ]
go test ./internal/gate ./internal/guia -run "$T" -count=1
# negativo: release sem seção ou com seção vazia reprova; sem commit de release não exige seção; guia apagado no release reprova
N='^(TestP30_ReleaseSemSecaoReprova|TestP30_SecaoSemPassoReprova|TestP30_SemCommitDeReleaseNaoExigeSecao|TestP30_GuiaApagadoNoReleaseReprova|TestP30_ProjetoSemGuiaPassa)$'
[ "$(go test ./internal/gate -list "$N" | grep -o '^Test' | wc -l)" -eq 5 ]
go test ./internal/gate -run "$N" -count=1
go test ./internal/gate -run '^TestP28_' -count=1   # o P-28 segue igual depois da extração
grep -q 'internal/guia' sdd/spec/concepts.md
go vet ./... && go test ./...
```

- `TestP30_ReleaseComSecaoPassa`: branch com `release: 9.9.9` e `## 9.9.9` com um item de lista passa.
- `TestP30_ReleaseComSecaoBetaPassa`: `release: 9.9.9-beta (...)` com `## 9.9.9-beta` e só um bloco de código passa.
- `TestGuia_SecoesEPassos`: `internal/guia` lê o `docs/atualizar.md` real, acha as seções `5.3.2-beta` a `5.3.4-beta`, cada uma com passo, e ignora "Em toda atualização".
- `TestP30_SemCommitDeReleaseNaoExigeSecao`: branch com `feat(x): ...` e guia sem a seção da versão do binário passa.

### fix-118-06b — guia no `forge update`

```bash
set -o pipefail
T='^(TestGuiaEmbutidoIgualAoArquivo|TestUpdateMostraPassosDoIntervaloEmOrdem|TestUpdateDryRunMostraPassosSemGravar)$'
[ "$(go test ./internal/guia ./cmd/forge-sdd -list "$T" | grep -o '^Test' | wc -l)" -eq 3 ]
go test ./internal/guia ./cmd/forge-sdd -run "$T" -count=1
# negativo: projeto já na versão nova não mostra nada; versão desconhecida mostra só o link; nenhuma cópia do texto do guia
N='^(TestUpdateNaVersaoNovaNaoMostraGuia|TestUpdateVersaoDesconhecidaMostraLink|TestIntervaloSoSufixoNaoMostraNada)$'
[ "$(go test ./internal/guia ./cmd/forge-sdd -list "$N" | grep -o '^Test' | wc -l)" -eq 3 ]
go test ./internal/guia ./cmd/forge-sdd -run "$N" -count=1
[ "$(grep -rl 'forge queue reconcile --dry-run   # mostra' --include='*.go' --include='*.tmpl' . | wc -l)" -eq 0 ]
go vet ./... && go test ./...
```

- `TestGuiaEmbutidoIgualAoArquivo`: os bytes embutidos são iguais a `docs/atualizar.md`.
- `TestUpdateMostraPassosDoIntervaloEmOrdem`: de `5.3.2-beta` para `5.3.4-beta`, a saída tem `5.3.3-beta` antes de `5.3.4-beta`, não tem `## 5.3.2-beta` e termina com o link.
- `TestUpdateDryRunMostraPassosSemGravar`: o mesmo no `--dry-run`, com o hash da árvore do projeto igual antes e depois.
- `TestUpdateNaVersaoNovaNaoMostraGuia`: projeto em `5.3.4-beta` para `5.3.4-beta`: nenhuma linha do guia nem o link.
- `TestUpdateVersaoDesconhecidaMostraLink`: versão anterior `dev` mostra o link; versão nova acima da maior seção mostra as seções do intervalo e o link.
- `TestIntervaloSoSufixoNaoMostraNada`: `5.3.4-beta` para `5.3.4` devolve intervalo vazio.

### fix-118-06c — skill do release

```bash
grep -q 'docs/atualizar.md' .agents/skills/release-beta-forge-sdd/SKILL.md
# negativo: a skill não ganha passo sem o guia nem perde os 7 passos de hoje
[ "$(grep -cE '^[0-9]+\. ' .agents/skills/release-beta-forge-sdd/SKILL.md)" -ge 8 ]
go test ./... -count=1
```

## A confirmar

1. **Onde fica o `embed`:** recomendo `docs/atualizar.go` (pacote `docs`, uma variável, ao lado da fonte). A alternativa é um arquivo na raiz do módulo (`//go:embed docs/atualizar.md`), que não entra no deploy da LP mas cria um pacote raiz que hoje não existe.
2. **Reprovar ou avisar:** recomendo **reprovar** no commit de release (o P-27 só avisa; aqui o custo é pequeno e o release é raro).
3. **P-30 novo ou P-28 estendido:** recomendo **P-30 novo**, com a detecção comum. O P-28 confere o `history.md` (`FLX-07`), o P-30 confere o guia, e um ID por checagem deixa a evidência clara.
4. **Seção "Em toda atualização" no `forge update`:** recomendo não imprimir (o usuário já fechou as sessões e instalou para chegar ali) e deixar só o link. Imprimir os passos 3 e 5 (cache e `forge doctor`) é a alternativa.
5. **Aviso de binário com versão diferente entre a sessão e os workers** (proposto na 5.3.4, sem decisão): **não entra aqui**. O aviso é do `forge up`, do worker e do `doctor --harness` (que já lê a versão do binário), não do guia. Se o dono quiser, vira um fix próprio da iniciativa dona do pipeline, com o guia citando o aviso depois.
6. **Rule `sdd-fluxo-e-portao`:** não é alterada (o P-28 também não está listado nela, e ela é publicada nos projetos dos usuários). Citar o P-30 nela fica para quando a lista dos P for revisada.

## Fora do escopo

- Escrever a seção da 5.3.5-beta (é do commit de release).
- Gerar o guia a partir do `history.md` ou o contrário.
- Mostrar o guia no `forge doctor` ou no menu.
- Guia para projetos dos usuários (o P-30 só se aplica onde o `docs/atualizar.md` existe).
- Aviso de binário com versão diferente (A confirmar 5).
