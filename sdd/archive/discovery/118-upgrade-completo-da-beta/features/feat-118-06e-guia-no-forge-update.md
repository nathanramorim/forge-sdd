# feat-118-06e: o `forge update` mostra os passos do guia entre a versão do projeto e a nova

**Iniciativa:** 118-upgrade-completo-da-beta
**Origem:** `fix-118-06` (`fixes/fix-118-06-guia-de-atualizacao-obrigatorio.md`), itens 4 a 8 do Comportamento esperado
**Versão alvo:** 5.3.5-beta
**Status:** spec aprovada (split do fix-118-06, 01/12/2026)
**Tamanho:** S
**Depende de:** feat-118-06d

## Objetivo

Quem roda `forge update` não via o que rodar na versão nova. Depois do resumo de uma troca de versão (e no `--dry-run`), o update imprime as seções do guia com versão `V` tal que `anterior < V <= nova`, da mais antiga para a mais nova, e por último o link do guia. O texto vem do próprio `docs/atualizar.md`, embutido no binário.

## Modelo do módulo

**Enxuto** (`ARQ-11`): `docs/atualizar.go` só com a variável embutida; `guia.Intervalo` em `internal/guia` (criado na feat-118-06d); uma função de impressão chamada no fim das duas rotas do `updateFlow`. Sem comando, flag, estado ou arquivo gravado novo.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `docs/atualizar.go` (novo) | `package docs`; `//go:embed atualizar.md` em `var Atualizar string`; nenhuma lógica |
| `internal/guia/intervalo.go` (novo) | `Intervalo(texto, anterior, nova string) (secoes []Secao, link bool)` |
| `internal/guia/intervalo_test.go` (novo) | `TestGuiaEmbutidoIgualAoArquivo`, `TestIntervaloSoSufixoNaoMostraNada` |
| `cmd/forge-sdd/main.go` | `updateFlow` (`:228`): depois do `printSummaryReport` (`:425`) e antes do `return printPlanoCompleto` (`:283`), chama `imprimirGuia(w, projectVersion, nova)` |
| `cmd/forge-sdd/update_guia_test.go` (novo) | testes de saída do update e do dry-run |

### Regras do `Intervalo`

1. `anterior` e `nova` válidas (`X.Y.Z[-sufixo]`): seções com `Versao` tal que `config.CompareVersions(anterior, V) < 0` e `config.CompareVersions(V, nova) <= 0`, em ordem crescente; `link = true` se houver seção.
2. Intervalo vazio (mesma versão, downgrade, só troca de sufixo como `5.3.4-beta` para `5.3.4`): nenhuma seção e `link = false`; nada é impresso.
3. Versão desconhecida (`anterior` vazia ou `dev`, ou `nova` acima da maior seção embutida): devolve as seções conhecidas do intervalo, se houver, e `link = true`.
4. A seção "Em toda atualização" nunca é impressa; só o link do guia a cobre (decisão do dono, A confirmar 4).
5. Link: `https://github.com/nathanramorim/forge-sdd/blob/main/docs/atualizar.md` (o Builder confere o remoto do README e usa o mesmo).

## Decisões do projeto aplicadas

- **Decisão do dono (fix-118-06, A confirmar 1):** o `embed` fica em `docs/atualizar.go` (pacote `docs`, ao lado da fonte); o guia não muda de lugar, para não quebrar os links do README, do `npm/README.md` e do `history.md`.
- **A confirmar 4:** só o link para "Em toda atualização".
- **A confirmar 5:** o aviso de binário com versão diferente entre sessão e workers fica fora desta feature.
- `ARQ-03`, `DUP-01`: fonte única; nenhum template, string ou cópia repete o texto do guia.
- `ARQ-05`: o bloco entra no `--dry-run` sem gravar nada (feat-118-06b, update `--dry-run` completo).
- `ARQ-01`, `ARQ-02`: `cmd/forge-sdd` só chama `guia` e imprime; filtro e leitura ficam em `internal/guia`.
- `GOV-01`: sem mudança na Constituição; sem ADR nova.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Leitura das seções do guia | `internal/guia/guia.go` (feat-118-06d) | `Secoes`, `Secao.Versao` | reusar | `DUP-01` |
| Comparação de versões | `internal/config/config.go:120` `CompareVersions`, `:134` `parseSemver` | `X.Y.Z`, ignora sufixo | reusar | Sem segunda comparação |
| Versão do projeto | `cmd/forge-sdd/main.go:251-254` `config.ReadProjectVersion`, com `rc.Version` de reserva | `projectVersion` | reusar | Sem segunda leitura |
| Fim do update e do dry-run | `cmd/forge-sdd/main.go:425` `printSummaryReport`, `:283` `printPlanoCompleto` | ponto final das duas rotas | estender | Sem rota nova |
| Texto do guia | `docs/atualizar.md` (#360) | uma seção por versão | reusar | Fonte única, via `embed` (`ARQ-03`) |
| `embed` ao lado dos arquivos | `internal/scaffold/scaffold.go:21`, `instrucao.go:23` | `//go:embed` em pacote vizinho | criar | `docs/atualizar.go`: o `go:embed` não sobe diretório |

## Dependências novas

`Nenhuma` (`SEG-07`): `embed` e `strings` da stdlib.

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-03`, `ARQ-05`, `ARQ-11`, `COD-01`, `COD-03`, `COD-05`, `DUP-01`, `DUP-02`, `SEG-07`, `TST-01`, `TST-02`, `TST-03`, `TST-05`, `GOV-01`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`, `sdd-seguranca`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
T='^(TestGuiaEmbutidoIgualAoArquivo|TestUpdateMostraPassosDoIntervaloEmOrdem|TestUpdateDryRunMostraPassosSemGravar)$'
[ "$(go test ./internal/guia ./cmd/forge-sdd -list "$T" | grep -o '^Test' | wc -l)" -eq 3 ]
go test ./internal/guia ./cmd/forge-sdd -run "$T" -count=1
# negativo: projeto já na versão nova não mostra nada; versão desconhecida mostra o link; só sufixo não mostra nada
N='^(TestUpdateNaVersaoNovaNaoMostraGuia|TestUpdateVersaoDesconhecidaMostraLink|TestIntervaloSoSufixoNaoMostraNada)$'
[ "$(go test ./internal/guia ./cmd/forge-sdd -list "$N" | grep -o '^Test' | wc -l)" -eq 3 ]
go test ./internal/guia ./cmd/forge-sdd -run "$N" -count=1
# negativo: nenhuma cópia do texto do guia em código ou template
[ "$(grep -rl 'forge queue reconcile --dry-run   # mostra' --include='*.go' --include='*.tmpl' . | wc -l)" -eq 0 ]
go vet ./... && go test ./... -count=1
```

- `TestGuiaEmbutidoIgualAoArquivo`: os bytes de `docs.Atualizar` são iguais aos de `docs/atualizar.md`.
- `TestUpdateMostraPassosDoIntervaloEmOrdem`: de `5.3.2-beta` para `5.3.4-beta`, a saída tem `5.3.3-beta` antes de `5.3.4-beta`, não tem `## 5.3.2-beta` e termina com o link.
- `TestUpdateDryRunMostraPassosSemGravar`: o mesmo no `--dry-run`, com o hash da árvore do projeto igual antes e depois.
- `TestUpdateNaVersaoNovaNaoMostraGuia`: projeto em `5.3.4-beta` para `5.3.4-beta`: nenhuma linha do guia nem o link.
- `TestUpdateVersaoDesconhecidaMostraLink`: anterior `dev` mostra o link; nova acima da maior seção mostra as seções do intervalo e o link.
- `TestIntervaloSoSufixoNaoMostraNada`: `5.3.4-beta` para `5.3.4` devolve intervalo vazio e `link = false`.

**Teste negativo obrigatório (`TST-03`):** `TestUpdateDryRunMostraPassosSemGravar` falha se qualquer arquivo do projeto mudar; `TestUpdateNaVersaoNovaNaoMostraGuia` falha se aparecer o link ou uma seção.
