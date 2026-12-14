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

1. **Linha de marcador:** começa (espaços e `**` opcionais) por `Aprovação da spec` ou `Gate 1`, seguido de dois-pontos, com `**` opcional antes deles, sem distinção de maiúsculas. Para achar essas linhas, um BOM no início do arquivo é ignorado.
2. **Cada linha é classificada sozinha:** aprova só se o `gate1LinhaRe` atual a reconhece como `aprovada` ou `aprovado`. Qualquer outra veta (`ajustar`, `pendente` ou valor não reconhecido, inclusive vazio).
3. **Aprovada** é ter ao menos uma linha que o `gate1LinhaRe` reconhece e nenhuma linha de marcador que vete. A posição não importa.
4. Prosa, item de lista, citação ou tabela que cite o rótulo não aprova nem veta, como hoje. Linha de marcador dentro de bloco de código conta.
5. **Nada que hoje não aprova passa a aprovar.** O regex das aprovações não muda. O BOM só serve para o veto: `BOM` + `aprovada` na primeira linha continua não aprovando, e `BOM` + `reprovado` seguido de `aprovada` passa a não aprovar (ver D3).
6. **Tamanho:** `status.md` ou fix maior que 64 KiB (`maxStatusBytes`) não aprova. Hoje a leitura corta o excesso, e um veto depois do corte some.

**Contrato (`internal/gate`):** `LeGate1DoStatus` continua devolvendo `EstadoDoGate1` com os mesmos campos. `Encontrado` segue significando "há linha reconhecida". Quando há veto, `Marcador` deixa de ser `aprovado` e passa ao valor da primeira linha que veta (`ajustar`, `pendente` ou `nao_reconhecido`), então `Aprovado()` e os chamadores não mudam. Os dois leitores (`AprovacaoMarcada` e `Principal.Arquivo`) passam a ler até `maxStatusBytes+1`, para o excesso ser visto.

## Impacto e riscos

- **Medição** (`main` `ad1205b`, 105 arquivos: `status.md` e fixes, ativos e arquivados): 24 têm linha de marcador; 23 aprovados hoje e os mesmos 23 com a regra nova.
- **Bloqueio novo:** valor fora das formas aceitas numa segunda linha passa a segurar a iniciativa. Saída: corrigir ou apagar a linha.
- **Continua aceito:** texto contrário depois de separador (`aprovada, mas rever`).
- **Mensagem:** o bloqueio não aponta a linha que vetou. `LiberaOBuilder` e `GravaMarcadorDoGate1` só são chamados por testes, então não mudam; levar o número da linha às mensagens do `Dispatch` e do `/toca-ai` fica fora deste fix.
- **Fora:** a linha `**Status:**` do fix (`aprovadoNoStatus`, em `internal/queue/estado_do_fix.go`) só classifica o fix e não muda.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| leitura do marcador | `internal/gate/aprovacao.go` | `gate1LinhaRe`, `LeGate1DoStatus` | **estender**: classificar todas as linhas |
| leitura da principal | `internal/gate/aprovacao_principal.go` | `Principal.Arquivo` corta em `maxStatusBytes` | **estender**: ler um byte a mais |
| escrita e motivo do bloqueio | `internal/pipeline/gate1_marcador.go` | só testes chamam `LiberaOBuilder` e `GravaMarcadorDoGate1` | **reusar** sem mudança |
| testes do marcador | `internal/gate/aprovacao_test.go` | escritas aceitas, lixo com `Encontrado` falso e linhas reais | **estender** sem editar os asserts (`TST-04`) |

## Arquivos que toca

`internal/gate/aprovacao.go`, `aprovacao_principal.go`, `aprovacao_test.go` e `aprovacao_principal_test.go`. Sem mudança em `internal/pipeline`, templates, golden, rules, skills ou `cmd/`.

## Modelo do módulo

**Enxuto** (`ARQ-11`): muda uma leitura que já é a única casa; sem pacote, comando, flag ou estado novo.

## Decisões do projeto aplicadas

- ADR-0033: os dois rótulos e `aprovado`/`aprovada` seguem lidos; nada é regravado.
- ADR-0035 (D-8, D-11): a aprovação continua lida só da principal.
- `DUP-01`: uma leitura, no `gate`. `ARQ-02`: `pipeline` importa `gate`, nunca o contrário. `FLX-01`: na dúvida, o portão não libera.

## Decisões para o dono

**Aprovado pelo dono em 2026-12-14:** D1 sim, D2 sim, D3 não, ou seja, a coluna **Recomendada** nas três. A decisão foi transmitida pelo coordenador das sessões; a coluna Alternativa fica como registro do que foi descartado.

| # | Pergunta | Recomendada | Alternativa |
|---|---|---|---|
| D1 | Uma linha `ajustar` ou `pendente` no `status.md` sobre um fix segura a iniciativa inteira? | **Sim.** O marcador do `status.md` vale para a iniciativa; o fix tem a linha no próprio arquivo. Efeito: para seguir com a iniciativa, essa anotação não pode começar pelo rótulo | **Não.** Linha que cita `fix-<id>` não veta a iniciativa. Efeito: uma exceção por texto livre no portão, mais um teste |
| D2 | Valor não reconhecido (`reprovado`) veta mesmo havendo uma aprovação válida? | **Sim** (`FLX-01`). É o que fecha o defeito relatado | **Não.** Só `ajustar` e `pendente` vetam. Efeito: `reprovado` seguido de `aprovada` continua aprovado |
| D3 | `BOM` + `aprovada` na primeira linha passa a aprovar? | **Não.** Fica como hoje; a saída é gravar o arquivo sem BOM | **Sim.** Ignora o BOM também na aprovação. Efeito: afrouxa o portão e revoga o item 5 para esse caso |

## Dependências novas

Nenhuma (`SEG-07`, `ARQ-04`).

## Rules e IDs da Constituição Aplicáveis

Rules `sdd-arquitetura.md`, `sdd-codigo-e-testes.md`, `sdd-fluxo-e-portao.md`, `sdd-reuso-e-duplicacao.md`, `sdd-seguranca.md`.
IDs: `FLX-01`, `ARQ-02`, `ARQ-11`, `DUP-01`, `SEG-02`, `SEG-05`, `COD-02`, `TST-01`, `TST-03`, `TST-04`.

## Critérios de Aceitação Executáveis

Os nomes de teste são o contrato da implementação. Antes dela, as linhas de contagem falham de propósito. Eles seguem as decisões D1 a D3 aprovadas.

```bash
set -o pipefail
go build ./... && go vet ./...
# negativo: linha não reconhecida, veto em qualquer posição, BOM e arquivo acima de 64 KiB não aprovam
G='^(TestMarcadorLinhaNaoReconhecidaVeta|TestMarcadorVetoValeEmQualquerPosicao|TestMarcadorBOMNaoAprovaEVeta|TestMarcadorAcimaDe64KiBNaoAprova|TestAprovacaoNaPrincipalAcimaDe64KiBNaoAprova)$'
[ "$(go test ./internal/gate -list "$G" | grep -o '^Test' | wc -l)" -eq 5 ]
go test ./internal/gate -run "$G" -count=1
# controle: várias aprovações seguem aprovando
C='^TestMarcadorVariasAprovacoesSeguemAprovando$'
[ "$(go test ./internal/gate -list "$C" | grep -o '^Test' | wc -l)" -eq 1 ]
go test ./internal/gate -run "$C" -count=1
# sem regressão
go test ./...
```
