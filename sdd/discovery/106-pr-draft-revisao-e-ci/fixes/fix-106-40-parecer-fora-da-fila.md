# fix-106-40: não há como registrar o parecer que a barreira de PR exige fora do pipeline

**Branch da spec:** `fix/106-40-parecer-fora-da-fila`; **da correção:** uma branch própria, a partir da principal
**Origem:** iniciativa 106, barreira de PR (feat-106-11, 106-14 e 106-21)
**Tamanho:** `M`
**Aprovação da spec:** pendente de merge do dono

## Sintoma

Relato de outro projeto (forge 5.3.0-beta, sem `forge.json`): o `pr_guard.py` exige parecer `conforme` do HEAD para `gh pr ready` e `gh pr merge`, mas não há comando que registre o parecer de uma spec ou de uma entrega fora da fila. `forge queue review` responde `task não encontrada na fila`, e enfileirar a spec pode iniciar a construção.

## Feature Correlacionada

- **Arquivo de origem:** `scripts/pr_guard.py` (e o template), `internal/pipeline/review.go`, `internal/queue/queue.go`, `internal/queue/pr_ready.go`.
- **Causa-raiz:** o leitor e o escritor do parecer não se encontram fora do pipeline.
  - O guard só lê `sdd/discovery/*/verdicts/*.json` (`tem_veredito_conforme`).
  - O único escritor é `persistVerdict`, chamado por `ApplyVerdict` e `ApplySpecVerdict`: exigem `forge.json` e um job em `processing` no barramento (`forge bus review`).
  - `queue.Review` grava o parecer só no `queue.json`, sem `head_sha`, e nunca em `verdicts/`. Logo, sem `forge.json`, nem a task **enfileirada** destrava o guard.
- **Evidência** (29/11/2026, projeto gerado por `forge init` 5.3.0-beta em diretório temporário, sem `forge.json`):

| Passo | Resultado |
|---|---|
| `pr_guard.py --check 'gh pr ready 1'` e `'gh pr merge 1'` | saída 2, bloqueado |
| `forge queue review <spec> --verdict-file v.json` (também no binário da `main` `a6df0d8`) | `task "..." não encontrada na fila` |
| `forge bus review --id x --verdict-file v.json` | `modo pipeline não ativo` |
| `queue enqueue` da spec e `queue review` `conforme --no-pr` | task `approved`, nenhum `verdicts/`, `queue.json` sem `head_sha`, guard continua em 2 |
| `queue enqueue` de outra spec e `queue next` | `Status: building`: a spec entra em construção |
| arquivo escrito à mão em outra pasta, só com `veredito` e `head_sha` de 7 caracteres | guard saída 0 em `ready` e em `merge` |

A última linha é a régua: hoje forjar custa escrever um JSON de dois campos. O comando novo precisa exigir mais do que isso.

## Comportamento esperado

### Registro fora da fila

`forge queue review <alvo> --fora-da-fila --ponto spec|entrega --head <sha> --verdict-file <arquivo>` (ou `--verdict-json`), com a iniciativa por `--iniciativa` ou pela branch.

1. Grava só `sdd/discovery/<id>-<nome>/verdicts/fora-da-fila-<ponto>-<alvo>-<sha12>.json`, no contrato `Parecer` atual. O Go preenche `head_sha`, `ponto`, `modo` e `feature` (o `<alvo>`). Nenhum campo novo no contrato.
2. Não cria nem altera `queue.json`, job, `status.md` ou card; não notifica, não faz push, não abre PR, não marca pronto e não libera build.
3. Recusa, sem gravar nada:
   - `--head` ausente, abreviado ou diferente do HEAD de `--dir`;
   - `head_sha` presente no JSON e diferente do HEAD (parecer reaproveitado);
   - arquivo rastreado com mudança sem commit, salvo o estado do próprio Forge (`queue.json`, `state/` e `sdd/.metrics/`);
   - parecer fora do contrato estrito, inclusive `conforme` com achado `violacao`, e `violacao` ou `duvida` sem achado (as mesmas regras do pipeline, movidas para `internal/harness`);
   - `--ponto` fora do enum; `<alvo>` fora de `^[a-z0-9][a-z0-9.-]{0,79}$` ou com `..`;
   - iniciativa inexistente (nunca cria a pasta dela); pasta ou arquivo de destino que seja link simbólico;
   - `<alvo>` que casa com task da fila: o caminho dela é o `queue review` sem a flag.
4. **Violação não é apagada.** Havendo `violacao` gravada para o mesmo HEAD em qualquer `verdicts/`, um `conforme` é recusado: é preciso commit novo. No mesmo arquivo, repetir o conteúdo não muda nada; `violacao` não é substituída por outro veredito; `conforme` pode virar `violacao` ou `duvida`; `duvida` aceita novo veredito.
5. A gravação é atômica. A saída mostra o caminho, o SHA e o veredito, saneados.
6. O registro vale para o commit: um commit novo o invalida. Ele não é commitado antes do `ready` ou do merge, e é gravado na mesma cópia de trabalho em que o hook roda.

### Task na fila

`forge queue review <task> --head <sha>` (sem `--fora-da-fila`) aplica as mesmas recusas, grava o parecer carimbado no `queue.json` e em `verdicts/` (`ponto` padrão `entrega`) e segue o fluxo atual. Sem `--head`, nada muda, e um `conforme` avisa que a barreira de PR não vê esse registro.

Sem `--fora-da-fila`, alvo fora da fila continua recusado. A mensagem aponta a flag para o que não vai à construção, além de dizer como enfileirar o que vai (feat-126-07).

### Aceite humano

Não existe comando, flag ou veredito de "aceite humano": um agente também o executaria. A saída é o dono marcar pronto e mesclar **fora da sessão do agente** (interface do GitHub ou terminal próprio), onde o hook não roda; não precisa de parecer. O agente não grava `conforme` em nome do dono nem converte `duvida` aceita em `conforme` sem nova revisão. Para spec e fix isso é o merge do dono (ADR-0035, D-8).

### Instrução

`sdd-governanca/references/revisar.md` (template, golden e cópia do repositório) passa a mostrar as duas formas, quem registra (o Reviewer, com o commit que revisou) e a saída do aceite humano.

## Modelo do módulo

**Enxuto** (`ARQ-11`): sem pacote, estado ou contrato novo. Conceito dono: o parecer (`internal/harness`, contrato e regras; `internal/queue`, registro em disco). `cmd/` só adapta flags. Um escritor único de `verdicts/`, usado também por `persistVerdict`, que mantém o nome por job e o comportamento atual.

## Decisões do projeto aplicadas

- **ADR-0004:** o Go carimba a proveniência e decide a recusa; o barramento não muda.
- **ADR-0015:** o modo chat ganha o caminho que só o pipeline tinha.
- **ADR-0022 e 0023:** parecer preso ao `head_sha`; PR nasce em draft.
- **ADR-0027:** o guard segue igual, com a mesma leitura e o mesmo fail-open.
- **ADR-0035, D-4, D-8 e D-10:** o registro não aprova spec ou fix, não libera a fila e não autoriza merge que a ADR reserva ao dono. Ele só fornece o parecer com `head_sha`.
- **106, RN-7** e **`FLX-06`:** a Camada B passa a ter registro verificável no chat.
- **`ARQ-06` e Regra 10:** flags em `queue review`; nenhum subcomando novo.
- **`SEG-06`:** o Reviewer segue somente leitura sobre código; quem escreve é o CLI.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| comando de parecer | `cmd/forge-sdd/queue.go`, `review.go` | `queue review` (fila) e `bus review` (job) | **estender** `queue review` | mesmo contrato e mesma instrução do Reviewer |
| escritor de `verdicts/` | `internal/pipeline/review.go` (`persistVerdict`) | só pipeline, falha de escrita ignorada | **estender** | escritor único (`DUP-01`); no registro manual a falha é erro |
| proveniência | `internal/harness/parecer.go` (`ComProveniencia`) | valida SHA e ponto | **reusar** | sem campo novo |
| regras extras do veredito | `internal/pipeline/review.go` (`validateVerdict`) | só no pipeline | **estender** em `harness` | uma casa (`DUP-06`) |
| gravação atômica | `queue.WriteJSONAtomic` | pronta | **reusar** | `SEG-02` |
| leitura do HEAD | `layout.Git` | pronta | **reusar** | argumentos explícitos (`SEG-03`) |
| leitor | `scripts/pr_guard.py` | glob em `verdicts/` | **reusar sem mudar** | o arquivo novo já é lido |
| mensagem de task fora da fila | spec 126, feat-126-07 | só orientação de enfileirar, ainda sem código | **estender** | as duas orientações convivem |

## Arquivos que toca

`cmd/forge-sdd/queue.go`, `internal/queue/` (registro em arquivo próprio e `Review`), `internal/harness/parecer.go`, `internal/pipeline/review.go`, `scripts/pr_guard_test.go` (só teste), `revisar.md.tmpl`, golden e `.agents/skills/sdd-governanca/references/revisar.md`.

Não toca: `pr_guard.py` e seu template, `veredito.md`, Constituição, rules, references da `sdd-concepcao` e artefatos da 126.

## Ordem em relação à 126

- **Antes da feat-126-19.** Ela cobra, na exceção `sem-humano`, a Conferência 1 com `head_sha`, que no chat hoje não tem como ser gravada; e muda o que o guard permite mesclar, sem criar registro.
- **feat-126-20:** independente. Ela decide o que libera build pela principal; este registro não libera nada.
- **feat-126-07:** em qualquer ordem; quem entrar por segundo mantém as duas orientações na mensagem, e `TestReviewForaDaFilaOrienta` continua valendo.
- **RN-10 (126):** na esteira, tudo o que ela revisa segue na fila. O prefixo `fora-da-fila-` permite distinguir a origem; restringir o uso na 126-13 ou na 126-19 é decisão do dono e mudança daquela spec.

## Impacto e riscos

- Compatível: sem as flags novas, o comportamento não muda; pareceres antigos continuam lidos.
- Um agente com shell pode registrar o próprio `conforme`. O comando não identifica o revisor. É mais exigente que o arquivo à mão, que continua aceito.
- Até a feat-126-19, um `conforme` de spec libera no guard o `ready` e o `merge` do agente, como o arquivo à mão já libera hoje. Isso não muda a ADR-0035: o merge de spec e fix é do dono.
- Fluxo em fila: o `queue review` altera o `queue.json`; commitá-lo depois muda o HEAD e invalida o registro, então o `ready` vem antes desse commit.
- O projeto que relatou precisa da versão nova do binário e de `forge update`.

## Dependências novas

Nenhuma (`SEG-07`, `ARQ-04`).

## Rules e IDs da Constituição Aplicáveis

Rules `sdd-arquitetura.md`, `sdd-seguranca.md`, `sdd-reuso-e-duplicacao.md`, `sdd-codigo-e-testes.md`, `sdd-fluxo-e-portao.md`.
IDs: `ARQ-01`, `ARQ-06`, `ARQ-11`, `DUP-01`, `DUP-02`, `DUP-06`, `SEG-01`, `SEG-02`, `SEG-03`, `SEG-06`, `SEG-08`, `COD-01`, `TST-01`, `TST-02`, `TST-03`, `FLX-03`, `FLX-06`.

## Critérios de Aceitação Executáveis

Os nomes de teste são o contrato que a implementação cria; antes dela, as linhas de contagem falham de propósito.

```bash
set -o pipefail
go build ./... && go vet ./... && go test ./...
# conforme: grava fora da fila com a proveniência do HEAD, e na fila com --head
T='^(TestRegistroForaDaFilaGravaParecerDoHEAD|TestReviewNaFilaComHeadGravaVerdicts|TestReviewSemFlagsNovasNaoMuda)$'
[ "$(go test ./internal/queue -list "$T" | grep -o '^Test' | wc -l)" -eq 3 ]
go test ./internal/queue -run "$T" -count=1
# negativo: HEAD ausente, abreviado, antigo ou árvore suja; contrato inválido; alvo, iniciativa ou link inválidos; alvo na fila
N='^(TestRegistroRecusaHeadDivergenteOuArvoreSuja|TestRegistroRecusaParecerForaDoContrato|TestRegistroRecusaAlvoIniciativaOuLink|TestRegistroRecusaAlvoQueEstaNaFila)$'
[ "$(go test ./internal/queue -list "$N" | grep -o '^Test' | wc -l)" -eq 4 ]
go test ./internal/queue -run "$N" -count=1
# negativo: violação do HEAD impede conforme; fila, barramento, status e VCS ficam intactos
V='^(TestRegistroNaoApagaViolacaoDoHEAD|TestRegistroForaDaFilaNaoTocaFilaNemVCS)$'
[ "$(go test ./internal/queue -list "$V" | grep -o '^Test' | wc -l)" -eq 2 ]
go test ./internal/queue -run "$V" -count=1
# comando: flags, mensagem para alvo fora da fila e ausência de PR
C='^(TestQueueReviewForaDaFilaExigePontoEHead|TestQueueReviewForaDaFilaOrientaAsDuasSaidas)$'
[ "$(go test ./cmd/forge-sdd -list "$C" | grep -o '^Test' | wc -l)" -eq 2 ]
go test ./cmd/forge-sdd -run "$C" -count=1
# barreira: aceita o registro do HEAD e bloqueia depois de um commit novo
[ "$(go test ./scripts -list '^TestPRGuardLeRegistroForaDaFila$' | grep -o '^Test' | wc -l)" -eq 1 ]
go test ./scripts -run '^TestPRGuardLeRegistroForaDaFila$' -count=1
grep -q -- '--fora-da-fila' .agents/skills/sdd-governanca/references/revisar.md
grep -q -- '--fora-da-fila' internal/scaffold/templates/.agents/skills/sdd-governanca/references/revisar.md.tmpl
```

## Decisões para o dono (confirmar no merge)

| ID | Decisão | Recomendação |
|---|---|---|
| G1 | Flag em `queue review` ou comando próprio | flag: não mexe no `ARQ-06` e não pede ADR |
| G2 | Corrigir também a task na fila (`--head`) | sim: é a mesma causa |
| G3 | A integração (126-13) e a exceção `sem-humano` (126-19) aceitam registro `fora-da-fila-` | não; exige ajustar a spec da 126, que hoje pede só parecer com `head_sha` |
| G4 | Ordem | este fix antes da feat-126-19 |
| G5 | Sem ADR nova: contrato do parecer, guard e Constituição não mudam | confirmar |

## Fora do escopo

- Endurecer o `pr_guard.py`: hoje aceita arquivo à mão, SHA de 7 caracteres, qualquer iniciativa e ponto, qualquer número de PR com o parecer do HEAD local, e um `conforme` antigo mesmo havendo `violacao` posterior em outro arquivo. Pede fix próprio, coordenado com a feat-126-19.
- Mensagem do guard, assinatura ou identidade do revisor, proteção de branch.
- Qualquer comando que marque pronto, mescle ou registre aceite humano.
- Réplica na linha 6.0.
