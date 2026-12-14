# fix-126-22: linha da Aprovação da spec que não aprova passa a vetar

**Iniciativa:** 126-sessoes-sob-demanda-e-orquestrador
**Branch da spec:** `fix/126-22-marcador-que-nao-aprova-veta` (só a spec; o código vai na branch da feature do split, pelo Builder)
**Origem:** fix-125-01 (PR #323), reescrito na 126 por decisão do dono em 14/12/2026
**Status:** `spec-para-revisao`
**Tamanho:** P, uma feature (`feat-126-22a`)
**Aprovação da spec:** aprovada (vale com o merge deste PR pelo dono)
**Próximo passo:** o dono revisa e mescla; depois o split

## Descrição de negócio (release notes)

Um `status.md` ou um fix com `reprovado` numa linha da Aprovação da spec e `aprovada` em outra deixa de contar como aprovado. Qualquer linha do marcador que não aprove segura o build até ser corrigida ou apagada.

## Sintoma

Vale a primeira linha de marcador **reconhecida**. Linha com valor fora da lista (`reprovado`, `ajustar o plano`) é invisível, e nada depois da primeira reconhecida é lido.

## Feature Correlacionada

- **Origem:** feat-126-05 (leitura da principal, #394) e feat-126-19 e 126-20 do plano, sobre a leitura de `internal/gate/aprovacao.go` (feat-106-22b, ADR-0033).
- **Causa-raiz:** `LeGate1DoStatus` usa `FindStringSubmatch` de `gate1LinhaRe`, que só casa `aprovada`, `aprovado`, `ajustar` e `pendente`.
- **Evidência** (`main` `ad1205b`, teste descartável sobre `LeGate1DoStatus(...).Aprovado()`):

| Linhas, na ordem | Hoje | Depois |
|---|---|---|
| `reprovado`, `aprovada` | **aprovada** | não aprovada |
| `ajustar o plano`, `aprovada` | **aprovada** | não aprovada |
| `aprovada`, `ajustar` | **aprovada** | não aprovada |
| `ajustar`, `aprovada` | não aprovada | não aprovada |
| `reprovado` | não aprovada | não aprovada |

- **Alcance:** a mesma função serve a leitura da principal (`gate/aprovacao_principal.go`: `Dispatch`, fila, `/toca-ai`, fix pelo próprio arquivo), a liberação de mescla, o condutor da esteira, o split, a `P-26` e a classificação de fixes.

## Comportamento esperado

1. **Linha de marcador:** começa (espaços e `**` opcionais) por `Aprovação da spec` ou `Gate 1`, seguido de dois-pontos, com `**` opcional antes deles, sem distinção de maiúsculas. BOM no início do arquivo é ignorado.
2. **Cada linha é classificada sozinha:** aprova só se o `gate1LinhaRe` atual a reconhece como `aprovada` ou `aprovado`. Qualquer outra veta (`ajustar`, `pendente` ou valor não reconhecido, inclusive vazio).
3. **Aprovada** é ter ao menos uma linha de marcador e nenhuma que vete. A posição não importa.
4. Prosa, item de lista, citação ou tabela que cite o rótulo não aprova nem veta, como hoje. Linha de marcador dentro de bloco de código conta.
5. Nada que hoje não aprova passa a aprovar: o regex das escritas de aprovação não muda.

**Contrato:** `EstadoDoGate1.Encontrado` passa a significar "há linha de marcador". `Marcador` é `aprovado` ou o da primeira linha que veta (`ajustar`, `pendente` ou `nao_reconhecido`), com o número dela num campo novo. O texto da linha não vai para mensagens (`SEG-05`).

**Chamadores:** herdam a regra pela leitura única. `LiberaOBuilder` ganha o caso `nao_reconhecido` e cita o número da linha. `substituirLinhaGate1` troca a primeira linha de marcador pela nova, remove as outras que vetam e mantém as que aprovam.

## Impacto e riscos

- **Medição** (`main` `ad1205b`, 105 arquivos: `status.md` e fixes, ativos e arquivados): 24 têm linha de marcador; 23 aprovados hoje e os mesmos 23 com a regra nova.
- **Bloqueio novo:** valor fora das formas aceitas numa segunda linha passa a segurar a iniciativa. Saída: corrigir ou apagar a linha.
- **Continua aceito:** texto contrário depois de separador (`aprovada, mas rever`).
- **Fora:** a linha `**Status:**` do fix (`aprovadoNoStatus`, em `internal/queue/estado_do_fix.go`) só classifica o fix e não muda.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| leitura do marcador | `internal/gate/aprovacao.go` | `gate1LinhaRe`, `LeGate1DoStatus` | **estender**: classificar todas as linhas |
| leitura da principal | `internal/gate/aprovacao_principal.go` | chama `LeGate1DoStatus` | **reusar**, sem mudança |
| escrita do marcador | `internal/pipeline/gate1_marcador.go` | `substituirLinhaGate1` troca só a primeira | **estender** |
| motivo do bloqueio | `LiberaOBuilder` | casos `ajustar` e `pendente` | **estender** |
| testes do marcador | `internal/gate/aprovacao_test.go` | escritas aceitas e linhas reais | **estender**, sem enfraquecer (`TST-04`) |

## Arquivos que toca

`internal/gate/aprovacao.go` e `aprovacao_test.go`; `internal/pipeline/gate1_marcador.go` e o teste. Sem mudança em templates, golden, rules, skills ou `cmd/`.

## Modelo do módulo

**Enxuto** (`ARQ-11`): muda uma leitura que já é a única casa; sem pacote, comando, flag ou estado novo.

## Decisões do projeto aplicadas

- ADR-0033: os dois rótulos e `aprovado`/`aprovada` seguem lidos; nada é regravado.
- ADR-0035 (D-8, D-11): a aprovação continua lida só da principal.
- `DUP-01`: uma leitura, no `gate`. `ARQ-02`: `pipeline` importa `gate`, nunca o contrário. `FLX-01`: na dúvida, o portão não libera.

## Decisões para o dono

O merge deste PR aceita as recomendações.

| # | Pergunta | Recomendação |
|---|---|---|
| D1 | `ajustar` ou `pendente` de um fix no `status.md` segura a iniciativa inteira? | **Sim**: o marcador do `status.md` vale para a iniciativa; o fix tem a linha no próprio arquivo |
| D2 | Valor não reconhecido veta mesmo havendo uma aprovação válida? | **Sim** (`FLX-01`) |

## Dependências novas

Nenhuma (`SEG-07`, `ARQ-04`).

## Rules e IDs da Constituição Aplicáveis

Rules `sdd-arquitetura.md`, `sdd-codigo-e-testes.md`, `sdd-fluxo-e-portao.md`, `sdd-reuso-e-duplicacao.md`, `sdd-seguranca.md`.
IDs: `FLX-01`, `ARQ-02`, `ARQ-11`, `DUP-01`, `SEG-02`, `SEG-05`, `COD-02`, `TST-01`, `TST-03`, `TST-04`.

## Critérios de Aceitação Executáveis

Os nomes de teste são o contrato da implementação. Antes dela, as linhas de contagem falham de propósito.

```bash
set -o pipefail
go build ./... && go vet ./...
# negativo: linha não reconhecida ou veto em qualquer posição não aprova
G='^(TestMarcadorLinhaNaoReconhecidaVeta|TestMarcadorVetoValeEmQualquerPosicao|TestMarcadorVariasAprovacoesSeguemAprovando)$'
[ "$(go test ./internal/gate -list "$G" | grep -o '^Test' | wc -l)" -eq 3 ]
go test ./internal/gate -run "$G" -count=1
P='^(TestGravacaoResolveVetos|TestLiberaOBuilderApontaALinha)$'
[ "$(go test ./internal/pipeline -list "$P" | grep -o '^Test' | wc -l)" -eq 2 ]
go test ./internal/pipeline -run "$P" -count=1
# sem regressão
go test ./...
```
