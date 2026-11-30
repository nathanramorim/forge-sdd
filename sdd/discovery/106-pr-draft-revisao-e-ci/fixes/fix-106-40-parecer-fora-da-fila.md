# fix-106-40: não há como registrar o parecer que a barreira de PR exige fora do pipeline

**Branch da spec:** `fix/106-40-parecer-fora-da-fila`; **da correção:** uma branch própria, a partir da principal
**Origem:** iniciativa 106, barreira de PR (feat-106-11, 106-14 e 106-21)
**Tamanho:** `M`
**Aprovação da spec:** aprovada pelo dono em 30/11/2026, com G6, G7 e G8 como propostas; entra na 5.3.1-beta. Ajustada depois por achados do Reviewer, sem mudar G6 a G8; o dono aceitou as definições posteriores em 30/11/2026

## Sintoma

Relato de outro projeto (forge 5.3.0-beta, sem `forge.json`): o `pr_guard.py` exige parecer `conforme` do HEAD para `gh pr ready` e `gh pr merge`, mas não há comando que registre o parecer de uma spec ou de uma entrega fora da fila. `forge queue review` responde `task não encontrada na fila`, e enfileirar a spec pode iniciar a construção.

## Feature Correlacionada

- **Arquivo de origem:** `scripts/pr_guard.py` (e o template), `internal/pipeline/review.go`, `internal/queue/queue.go`, `internal/queue/pr_ready.go`.
- **Causa-raiz:** o leitor e o escritor do parecer não se encontram fora do pipeline.
  - O guard só lê `sdd/discovery/*/verdicts/*.json` (`tem_veredito_conforme`).
  - O único escritor é `persistVerdict`, chamado por `ApplyVerdict` e `ApplySpecVerdict`: exigem `forge.json` e um job em `processing` no barramento (`forge bus review`).
  - `queue.Review` grava o parecer no `queue.json` ou, na iniciativa com estado por feature, em `state/<sid>.json` (`saveItem`), sem `head_sha` no parecer e nunca em `verdicts/`. Logo, sem `forge.json`, nem a task **enfileirada** destrava o guard.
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

1. Grava só `sdd/discovery/<id>-<nome>/verdicts/fora-da-fila-<ponto>-<alvo>-<sha12>.json`, no contrato `Parecer` atual. O Go preenche `head_sha`, `ponto` (de `--ponto`), `modo` (`autonomy` do `forge.json`, ou o normal) e `feature` (o `<alvo>`) e descarta o que o JSON trouxer em `ponto`, `modo` e `feature`; o `head_sha` do JSON só é conferido (item 3). Nenhum campo novo no contrato.
2. Não cria nem altera `queue.json`, job, `status.md` ou card; não notifica, não faz push, não abre PR, não marca pronto e não libera build.
3. Recusa, sem gravar nada:
   - `--head` ausente, abreviado ou diferente do HEAD de `--dir`;
   - `head_sha` presente no JSON e diferente do HEAD (parecer reaproveitado);
   - arquivo rastreado com mudança sem commit, salvo o estado do próprio Forge (`queue.json`, `state/` e `sdd/.metrics/`);
   - parecer fora do contrato estrito, inclusive `conforme` com achado `violacao`, e `violacao` ou `duvida` sem achado (as regras do pipeline, movidas para uma função de `internal/harness` chamada só na gravação);
   - `--ponto` fora do enum; `<alvo>` fora de `^[a-z0-9][a-z0-9.-]{0,79}$` ou com `..`;
   - iniciativa inexistente (nunca cria a pasta dela); pasta ou arquivo de destino que seja link simbólico;
   - `<alvo>` que casa (`matchesTask`, que ignora `feat-`) com task do `queue.json` da iniciativa de destino ou da fila antiga `sdd/.queue/queue.json`: o caminho dela é o `queue review` sem a flag; fila ilegível também recusa;
   - `conforme` barrado por uma violação (ver "Violação anterior").
4. A gravação é atômica e por criação exclusiva, o que pede código novo ao lado de `queue.WriteFileAtomic` (que substitui o destino): temporário na mesma pasta, publicado com `os.Link`, que falha se o destino existe; sem suporte a hard link, é erro de escrita. A saída mostra o caminho, o SHA e o veredito; ela e as mensagens de erro são saneadas.
5. Falha de escrita em qualquer destino termina com erro: não sobra `conforme` novo em `verdicts/`, a task não passa a `approved` e nenhum PR é aberto.
6. O registro vale para o commit: um commit novo o invalida. Ele não é commitado antes do `ready` ou do merge, e é gravado na mesma cópia de trabalho em que o hook roda.

### Violação anterior impede `conforme` (G6, aprovada)

Vale para as duas formas com `--head`. São consultados, em todas as iniciativas e na fila antiga, com qualquer alvo: `verdicts/*.json`, `verdicts/historico/*.json`, `queue.json`, `state/*.json` e, da fila antiga, `sdd/.queue/queue.json` e `sdd/.queue/historico/*.json`. Em cada task, o parecer vigente é o do `state/`; sem parecer ali, o do `queue.json`. O SHA da violação é o `head_sha` do parecer, não o do estado da feature.

| Violação encontrada | Efeito sobre um `conforme` |
|---|---|
| `head_sha` do HEAD (prefixo de 7 ou mais, como o guard lê), em qualquer um desses lugares | recusado; só um commit novo libera |
| `head_sha` de outro commit | não barra |
| sem `head_sha` válido, vigente em `queue.json` ou `state/` | pode ser deste HEAD, então barra; só a revisão da própria task, depois do retrabalho, a supera |
| sem `head_sha`, em `verdicts/` ou no histórico (registro antigo ou superado) | não barra |

- **Superar violação sem SHA:** com ela vigente, `queue review` da própria task, com ou sem `--head`, só aceita outro veredito com a task em `review_pending` (passou por `queue next` e `queue complete`). Em outro estado, só entra nova `violacao`; `conforme` e `duvida` são recusados. A anterior vai para o histórico antes da troca. Limite: o Go não prova que o retrabalho mudou o código.
- Com ela vigente e a task fora de `review_pending`, a `violacao` nova entra, mas o vigente em `queue.json` ou `state/` fica **sem `head_sha`**, mesmo com `--head` (a cópia de `verdicts/` leva o SHA): trocar de parecer não tira a barreira.
- **`head_sha` do JSON sem `--head`** é descartado antes de gravar, e o comando avisa. Sem isso, um SHA de outro commit trocaria a violação sem SHA por uma que não barra.

**Leitura tolerante na consulta.** Ela não usa `harness.DecodeParecer`, que recusa campo extra (os 5 registros de `sdd/discovery/97-*/verdicts/` têm `task_id`). De cada registro lê só `veredito` e `head_sha` (na fila e no estado, `task_id` e o `governance_verdict` com esses dois) e ignora o resto. O `conforme` é recusado, dizendo o arquivo, só quando:

- o arquivo não pode ser lido ou não é um único objeto JSON, ou `veredito`, `head_sha`, `items` ou `governance_verdict` vem com tipo errado (`null` conta como ausente); ou
- há `violacao` que a tabela acima manda barrar.

O `head_sha` é comparado em minúsculas e sem espaços nas pontas; fora de `^[0-9a-f]{7,64}$` conta como ausente.

### Histórico do mesmo HEAD (G7 e G8, aprovadas)

- Nada é apagado nem sobrescrito. Cada parecer novo é um arquivo, com sufixo sequencial (`...-<sha12>-<n>.json`); repetir conteúdo idêntico ao de um arquivo de `verdicts/` não cria outro.
- **Duas violações diferentes** do mesmo HEAD ficam as duas, mesmo com alvo, ponto ou achados distintos, e cada uma barra o `conforme`. Nenhuma substitui a outra.
- `duvida` e `violacao` anteriores continuam gravadas. Uma `duvida` aceita um `conforme` de nova revisão; uma `violacao` do mesmo HEAD, não.
- Uma `violacao` ou `duvida` nova move os `conforme` do mesmo HEAD de `verdicts/` para `verdicts/historico/`, que o guard não lê. Assim o negativo vale sem mudar o guard e sem perder o registro.
  - Vale com e sem `--head`; sem a flag, o HEAD é o de `--dir`.
  - Alcança `verdicts/*.json` de **todas as iniciativas** (leitura tolerante, mesmo prefixo); cada arquivo vai para o `historico/` da própria iniciativa, sem sobrescrever.
  - O negativo é gravado antes da movida. Se não der para ler o HEAD, ler um registro de `verdicts/` ou mover, o comando termina com erro que diz o que o guard ainda pode aceitar; o negativo e o que já foi movido ficam, e repetir o comando completa a movida.
  - O HEAD só é exigido quando há em `verdicts/` algum `conforme` com `head_sha` válido: sem nenhum não há o que tirar, e o `queue review` sem `--head` segue funcionando fora de um repositório git.
- Na task da fila, o parecer vigente que for substituído é antes copiado para `verdicts/historico/`.

### Task na fila

`forge queue review <task> --head <sha>` (sem `--fora-da-fila`) aplica as recusas de HEAD, árvore, contrato, destino e violação, grava o parecer carimbado no `queue.json` ou `state/` (salvo a barreira sem SHA acima) e em `verdicts/` e segue o fluxo atual. `--ponto` é opcional (padrão `entrega`); `ponto`, `modo` e `feature` do JSON são descartados como no registro fora da fila, e `head_sha` divergente é recusa. Sem `--head`, o fluxo é o de hoje, salvo a regra de violação sem SHA, o descarte do `head_sha` do JSON, o histórico e a retirada dos `conforme` do HEAD por um negativo; um `conforme` avisa que a barreira de PR não vê esse registro.

Sem `--fora-da-fila`, alvo fora da fila continua recusado. A mensagem aponta a flag para o que não vai à construção, além de dizer como enfileirar o que vai (feat-126-07).

### Fila antiga (`sdd/.queue`, sem iniciativa ativa)

- **`queue review` sem `--head`:** continua funcionando, com as regras acima. O parecer substituído é antes copiado para `sdd/.queue/historico/`, que o guard não lê; se a cópia falha, ele não é substituído.
- **Com `--head`:** recusado sem gravar nada, porque não há iniciativa dona do `verdicts/`. A mensagem manda usar `--iniciativa` ou a branch da iniciativa; para o guard ver o registro, a task precisa estar na fila dela.

### Escritores serializados (emenda de 30/11/2026)

**Decisão do dono (30/11/2026):** corrigir antes do merge a falha de concorrência achada na revisão. O Reviewer reproduziu: `conforme` e `violacao` fora da fila gravados ao mesmo tempo no mesmo HEAD deixavam o guard aberto (15 de 40); reviews paralelos sem `--head` perdiam a violação no `queue.json` (11 de 20, também na `main`, mas a G6 depende dele); dois negativos simultâneos terminavam em erro (23 de 50).

- **Uma trava por cópia de trabalho**, `sdd/.runtime/queue.lock`, vale entre processos e entre iniciativas, porque a consulta de violação é global. Cada worktree tem a sua, como o registro e o guard.
- **Rodam inteiros com a trava:** `queue review` (com e sem `--head`, fora da fila, fila antiga, `state/`, cópia e movida para o histórico) e os outros que leem e regravam `queue.json` ou `state/`: `queue enqueue` (e `--base`), `queue next`, `queue complete`, a mudança de status e o bloqueio de tasks pelo pipeline, a origem e a inclusão de item pelo pipeline. Leitura (`list`, `panel`, `status`) não usa a trava. A abertura do PR depois do `conforme` fica fora dela.
- **Criação exclusiva** (`O_EXCL`), só biblioteca padrão, em Linux, macOS e Windows. O comando espera até 30 segundos; sem a trava, termina com erro e **não grava nada**. No negativo, o erro avisa que o guard ainda pode aceitar um `conforme` anterior.
- **Sem tomada automática de órfã**, nem por idade nem por processo morto. A mensagem mostra o caminho, o processo e a data da trava e manda apagar o arquivo quando nenhum comando forge estiver rodando. `harness.AdquirirLock` não é reusado: a recuperação dele admite dois donos (fix-104-18).
- Link simbólico ou pasta no lugar da trava, e `sdd/.runtime` que seja link, são recusados na hora, sem seguir. O conteúdo da trava é dado não confiável: só o número do processo e a data entram na mensagem.
- A trava é solta em sucesso, erro e pânico, e só por quem a criou. `SIGINT`, `SIGTERM` e `SIGHUP` durante a espera encerram na hora; com a trava, são repassados depois de soltá-la (no Windows, onde o sinal não pode ser reenviado, o comando sai com código 130). Encerramento forçado deixa a trava para trás.
- **Fora da garantia:** o `pr_guard.py` lê sem a trava e pode ver o estado intermediário de um negativo em andamento (ou interrompido, até o comando ser repetido); a cópia do parecer pelo pipeline em `verdicts/` (uma única escrita atômica, sem leitura antes, que a trava só poderia fazer perder); `forge archive` e o arquivamento automático, `forge update`, edição à mão, operações do git e binário antigo; sistemas de arquivos sem criação exclusiva confiável. A `duvida` simultânea a um `conforme` pode terminar com o `conforme` valendo, quando ele entra depois: é a G8.

**Reprodução sem a trava** (processos reais, 200 repetições por cenário, darwin/arm64, no HEAD anterior à emenda): `conforme` contra `violacao` falhou em 198; reviews sem `--head` em 200, na fila da iniciativa e na antiga; dois negativos em 195; demais escritores em 200. Os testes usam 20 repetições: mesmo com a taxa caindo a 50%, o código sem trava passaria com chance menor que um em um milhão.

### Aceite humano

Não existe comando, flag ou veredito de "aceite humano": um agente também o executaria. A saída é o dono marcar pronto e mesclar **fora da sessão do agente** (interface do GitHub ou terminal próprio), onde o hook não roda; não precisa de parecer. O agente não grava `conforme` em nome do dono nem converte `duvida` aceita em `conforme` sem nova revisão. Para spec e fix isso é o merge do dono (ADR-0035, D-8).

### Instrução

`sdd-governanca/references/revisar.md` (template, golden e cópia do repositório) passa a mostrar as duas formas, quem registra (o Reviewer, com o commit que revisou) e a saída do aceite humano, com a frase fixa `Aceite humano não se registra como parecer`.

## Modelo do módulo

**Enxuto** (`ARQ-11`): sem pacote, estado ou contrato novo. Conceito dono: o parecer (`internal/harness`, contrato e regras; `internal/queue`, registro em disco). `cmd/` só adapta flags. Um escritor único de `verdicts/`, usado também por `persistVerdict`, que mantém o nome por job e o comportamento atual.

## Decisões do projeto aplicadas

- **ADR-0004:** o Go carimba a proveniência e decide a recusa; o barramento não muda.
- **ADR-0015:** o modo chat ganha o caminho que só o pipeline tinha.
- **ADR-0022 e 0023:** parecer preso ao `head_sha`; PR nasce em draft.
- **ADR-0027:** o guard segue igual, com a mesma leitura e o mesmo fail-open.
- **ADR-0035, D-4, D-8 e D-10, e RN-20 da 126:** o registro não aprova spec ou fix, não libera a fila e não autoriza merge que a ADR reserva ao dono. Ele grava um parecer com `head_sha`; as condições da exceção `sem-humano` e da integração são as da 126.
- **126, RN-10:** toda entrega que a esteira revisa segue na fila antes do parecer, inclusive fix. `--fora-da-fila` é para o que está fora da esteira (spec e entrega avulsa) e não cumpre a RN-10; como a 126 cobra isso fica com ela (G3).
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
| diagnóstico dos pareceres gravados | `internal/doctor/harness.go` (`checaPareceres`) | decodifica `verdicts/*.json` com `DecodeParecer` | **reusar** | `DecodeParecer` não passa a recusar registros antigos: as regras novas ficam fora dele |
| estado por feature | `internal/queue/state.go` (`state/<sid>.json`) | guarda o parecer da task | **reusar** | a consulta de violação lê o mesmo estado |
| gravação atômica | `queue.WriteFileAtomic`, `WriteJSONAtomic` | prontas, mas substituem o destino | **reusar** na fila e no estado; **criar** a publicação exclusiva ao lado | `SEG-02`; histórico não se sobrescreve |
| leitura de registro antigo | `harness.DecodeParecer` | recusa campo extra (5 registros da 97) | **criar** em `harness` a leitura mínima da consulta | `DecodeParecer` não muda |
| leitura do HEAD | `layout.Git` | pronta | **reusar** | argumentos explícitos (`SEG-03`) |
| leitor | `scripts/pr_guard.py` | glob em `verdicts/` | **reusar sem mudar** | o arquivo novo já é lido |
| mensagem de task fora da fila | spec 126, feat-126-07 | só orientação de enfileirar, ainda sem código | **estender** | as duas orientações convivem |
| trava entre processos (emenda) | `internal/harness/lock.go` (`AdquirirLock`) | lease com tomada de órfã | **criar** `internal/queue/trava.go` | a tomada admite dois donos (fix-104-18, não corrigido); aqui não há tomada |
| pasta de execução fora do git (emenda) | `layout.Runtime` | `sdd/.runtime/`, já ignorada | **reusar** | a trava não entra no git |

## Arquivos que toca

`cmd/forge-sdd/queue.go`, `internal/queue/` (registro em arquivo próprio, `Review`, `atomic.go` e `testdata/` com cópia de um registro antigo real da 97; pela emenda, `trava.go`, `base.go` e `taskstatus.go`), `internal/layout/` (caminho da trava), `internal/config/forge.go` (modo da sessão), `internal/harness/parecer.go`, `internal/pipeline/review.go`, `scripts/pr_guard_test.go` (só teste), `revisar.md.tmpl`, golden, teste do texto em `internal/scaffold/` e `.agents/skills/sdd-governanca/references/revisar.md`.

Não toca: `pr_guard.py` e seu template, `veredito.md`, Constituição, rules, references da `sdd-concepcao` e artefatos da 126.

## Dependência e ordem em relação à 126

- **O que a 126-13 e a 126-19 aceitam** como parecer, inclusive pela origem do registro, **não é decidido aqui**. Fica para uma emenda própria da spec 126, aprovada pelo dono. A RN-20 e a D-10 valem como estão.
- **Ordem:** este fix, depois a emenda, antes da implementação da feat-126-19 (da qual a 126-13 depende).
- **feat-126-19:** a exceção `sem-humano` cobra a Conferência 1 com `head_sha`, que no chat hoje não tem como ser gravada; a task muda o que o guard permite mesclar, sem criar registro.
- **feat-126-20:** independente. Ela decide o que libera build pela principal; este registro não libera nada.
- **feat-126-07:** em qualquer ordem; quem entrar por segundo mantém as duas orientações na mensagem, e `TestReviewForaDaFilaOrienta` continua valendo.

## Impacto e riscos

- Sem as flags novas, muda só isto: violação sem SHA não é trocada fora de `review_pending`; o `head_sha` do JSON é descartado; o parecer substituído vai para o histórico; e `violacao` ou `duvida` retira os `conforme` do HEAD, podendo terminar em erro. Pareceres antigos continuam lidos.
- Por consequência, toda `violacao` registrada sem `--head` é sem SHA e barra todo `conforme` com `--head` até a revisão da própria task (G6).
- Uma violação sem SHA parada em outra iniciativa barra o `conforme`; a mensagem aponta a task a revisar.
- Um agente com shell pode registrar o próprio `conforme`. O comando não identifica o revisor. É mais exigente que o arquivo à mão, que continua aceito.
- Até a feat-126-19, um `conforme` de spec libera no guard o `ready` e o `merge` do agente, como o arquivo à mão já libera hoje. Isso não muda a ADR-0035: o merge de spec e fix é do dono.
- Fluxo em fila: o `queue review` altera o `queue.json`; commitá-lo depois muda o HEAD e invalida o registro, então o `ready` vem antes desse commit.
- O projeto que relatou precisa da versão nova do binário e de `forge update`.
- **Emenda (serialização):** os comandos que escrevem na fila podem esperar até 30 segundos e passam a falhar se a trava estiver ocupada ou esquecida; no pipeline o erro vem antes de o job ser concluído. Surge `sdd/.runtime/queue.lock` enquanto o comando roda (a pasta é criada se faltar). Projeto com `sdd/.runtime` por link simbólico passa a ser recusado. Binário antigo rodando ao mesmo tempo não respeita a trava. Formato dos arquivos, flags e saídas não mudam.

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
T='^(TestRegistroForaDaFilaGravaParecerDoHEAD|TestReviewNaFilaComHeadGravaVerdicts|TestReviewSemFlagsNovasMantemFluxo)$'
[ "$(go test ./internal/queue -list "$T" | grep -o '^Test' | wc -l)" -eq 3 ]
go test ./internal/queue -run "$T" -count=1
# negativo: HEAD ausente, abreviado, antigo ou árvore suja; contrato inválido; alvo, iniciativa ou link inválidos; alvo na fila
N='^(TestRegistroRecusaHeadDivergenteOuArvoreSuja|TestRegistroRecusaParecerForaDoContrato|TestRegistroRecusaAlvoIniciativaOuLink|TestRegistroRecusaAlvoQueEstaNaFila)$'
[ "$(go test ./internal/queue -list "$N" | grep -o '^Test' | wc -l)" -eq 4 ]
go test ./internal/queue -run "$N" -count=1
# negativo: queue review <task> --head recusa HEAD, árvore, contrato, destino e violação, sem mudar fila, state ou verdicts
[ "$(go test ./internal/queue -list '^TestReviewNaFilaComHeadRecusa$' | grep -o '^Test' | wc -l)" -eq 1 ]
go test ./internal/queue -run '^TestReviewNaFilaComHeadRecusa$' -count=1
# negativo: violação do mesmo HEAD ou sem head_sha, na fila ou em state/, com outro alvo, barra o conforme; ilegível também
V='^(TestRegistroRecusaConformeComViolacaoDeOutroAlvo|TestReviewNaoTrocaViolacaoSemHeadSemRetrabalho)$'
[ "$(go test ./internal/queue -list "$V" | grep -o '^Test' | wc -l)" -eq 2 ]
go test ./internal/queue -run "$V" -count=1
# negativo: duvida e duas violações diferentes ficam; conforme do HEAD vai ao histórico
[ "$(go test ./internal/queue -list '^TestRegistroPreservaHistoricoDoHEAD$' | grep -o '^Test' | wc -l)" -eq 1 ]
go test ./internal/queue -run '^TestRegistroPreservaHistoricoDoHEAD$' -count=1
# registro antigo real da 97 não trava a consulta; negativo: ilegível, tipo errado ou violação do HEAD com campo extra recusa
R='^(TestConsultaToleraRegistroAntigoReal|TestConsultaRecusaIlegivelOuViolacaoDoHEAD)$'
[ "$(go test ./internal/queue -list "$R" | grep -o '^Test' | wc -l)" -eq 2 ]
go test ./internal/queue -run "$R" -count=1
# negativo: head_sha do JSON sem --head é descartado, e violacao nova fora de review_pending não tira a barreira
S='^(TestReviewSemHeadDescartaHeadSHADoJSON|TestReviewNovaViolacaoForaDeRevisaoMantemBarreira)$'
[ "$(go test ./internal/queue -list "$S" | grep -o '^Test' | wc -l)" -eq 2 ]
go test ./internal/queue -run "$S" -count=1
# negativo: violacao ou duvida sem --head retira os conforme do HEAD em todas as iniciativas; sem HEAD ou sem mover, erro
M='^(TestNegativoRetiraConformeDoHEADEmTodasIniciativas|TestNegativoFalhaSemHeadLegivelOuSemMover|TestNegativoSemConformeFuncionaForaDeGit)$'
[ "$(go test ./internal/queue -list "$M" | grep -o '^Test' | wc -l)" -eq 3 ]
go test ./internal/queue -run "$M" -count=1
# fila antiga: sem --head funciona e guarda histórico; negativo: com --head recusa
L='^(TestReviewFilaAntigaSemHeadGuardaHistorico|TestReviewFilaAntigaComHeadRecusa)$'
[ "$(go test ./internal/queue -list "$L" | grep -o '^Test' | wc -l)" -eq 2 ]
go test ./internal/queue -run "$L" -count=1
# negativo: campos do JSON descartados, destino nunca sobrescrito, duvida e violação de outro commit não barram
P='^(TestRegistroDescartaPontoModoEFeatureDoJSON|TestRegistroNaoSobrescreveArquivo|TestRegistroAceitaConformeAposDuvidaOuOutroCommit)$'
[ "$(go test ./internal/queue -list "$P" | grep -o '^Test' | wc -l)" -eq 3 ]
go test ./internal/queue -run "$P" -count=1
# DecodeParecer continua aceitando registro antigo sem head_sha
[ "$(go test ./internal/harness -list '^TestDecodeParecerAceitaRegistroAntigo$' | grep -o '^Test' | wc -l)" -eq 1 ]
go test ./internal/harness -run '^TestDecodeParecerAceitaRegistroAntigo$' -count=1
# negativo: falha de escrita não deixa conforme nem aprova a task; fora da fila não toca fila nem VCS
E='^(TestRegistroFalhaDeEscritaNaoAprova|TestRegistroForaDaFilaNaoTocaFilaNemVCS)$'
[ "$(go test ./internal/queue -list "$E" | grep -o '^Test' | wc -l)" -eq 2 ]
go test ./internal/queue -run "$E" -count=1
# comando: flags, mensagem fora da fila, saída saneada e aviso sem --head
C='^(TestQueueReviewForaDaFilaExigePontoEHead|TestQueueReviewForaDaFilaOrientaAsDuasSaidas|TestQueueReviewSaidaSaneada|TestQueueReviewSemHeadAvisa)$'
[ "$(go test ./cmd/forge-sdd -list "$C" | grep -o '^Test' | wc -l)" -eq 4 ]
go test ./cmd/forge-sdd -run "$C" -count=1
# barreira: aceita o registro do HEAD e bloqueia após commit novo ou violação posterior
[ "$(go test ./scripts -list '^TestPRGuardLeRegistroForaDaFila$' | grep -o '^Test' | wc -l)" -eq 1 ]
go test ./scripts -run '^TestPRGuardLeRegistroForaDaFila$' -count=1
# emenda, negativo: trava ocupada, órfã, link ou sinal não grava, não é tomada e não é seguida
K='^(TestTravaOcupadaRecusaTodosOsEscritores|TestTravaEsperaSerLiberada|TestTravaNaoSegueLinkSimbolico|TestTravaLiberadaEmErroEPanico|TestTravaNaoApagaADeOutroDono|TestTravaSinalAdiadoLibera|TestTravaInterrompidaNaEsperaNaoToca|TestTravaDeProcessoMortoNaoETomada)$'
[ "$(go test ./internal/queue -list "$K" | grep -o '^Test' | wc -l)" -eq 8 ]
go test ./internal/queue -run "$K" -count=1
# emenda, negativo: processos simultâneos não deixam o guard aberto, não perdem violação nem falham
Y='^(TestConcorrenciaConformeEViolacaoDeixamGuardFechado|TestConcorrenciaReviewsSemHeadNaoPerdemViolacao|TestConcorrenciaNegativosSimultaneosNaoFalham|TestConcorrenciaOutrosEscritoresNaoApagamViolacao)$'
[ "$(go test ./internal/queue -list "$Y" | grep -o '^Test' | wc -l)" -eq 4 ]
go test ./internal/queue -run "$Y" -count=1
# instrução: texto do aceite humano no template e na cópia do repositório
[ "$(go test ./internal/scaffold -list '^TestRevisarDocumentaAceiteHumano$' | grep -o '^Test' | wc -l)" -eq 1 ]
go test ./internal/scaffold -run '^TestRevisarDocumentaAceiteHumano$' -count=1
grep -q 'Aceite humano não se registra como parecer' .agents/skills/sdd-governanca/references/revisar.md
grep -q -- '--fora-da-fila' .agents/skills/sdd-governanca/references/revisar.md
grep -q -- '--fora-da-fila' internal/scaffold/templates/.agents/skills/sdd-governanca/references/revisar.md.tmpl
```

## Decisões do dono

Spec aprovada em 30/11/2026; G6, G7 e G8 como propostas.

**Definições posteriores aceitas pelo dono em 30/11/2026:** violação sem `head_sha` trocada fora de `review_pending` continua sem `head_sha`; sem `--head`, o `head_sha` do JSON é descartado; `violacao` ou `duvida` sem `--head` retira os `conforme` do HEAD de `--dir`; a fila antiga recusa `--head`; o registro de entrega fora da fila continua permitido, com a cobrança da RN-10 deixada para a 126.

**Emenda aceita pelo dono em 30/11/2026:** corrigir a concorrência antes do merge, com a serialização de "Escritores serializados". G6, G7 e G8 não mudam.

| ID | Decisão | Recomendação |
|---|---|---|
| G1 | Flag em `queue review` ou comando próprio | flag: não mexe no `ARQ-06` e não pede ADR |
| G2 | Corrigir também a task na fila (`--head`) | sim: é a mesma causa |
| G3 | O que a 126-13 e a 126-19 aceitam como parecer | adiada para emenda própria da 126 |
| G4 | Ordem | este fix, a emenda da 126 e então a feat-126-19 |
| G5 | Sem ADR nova: contrato do parecer, guard e Constituição não mudam | sem ADR nova (spec aprovada) |
| G6 | Violação sem SHA barra todo `conforme` e só sai pela revisão da task em `review_pending` | aprovada como proposta |
| G7 | `conforme` do HEAD vai para `verdicts/historico/` quando chega `violacao` ou `duvida` | aprovada como proposta |
| G8 | `duvida` aceita `conforme` de nova revisão no mesmo HEAD | aprovada como proposta |

## Fora do escopo

- Endurecer o `pr_guard.py`: hoje aceita arquivo à mão, SHA de 7 caracteres, qualquer iniciativa e ponto, qualquer número de PR com o parecer do HEAD local, e um `conforme` mesmo com `violacao` do mesmo HEAD gravada depois por outro meio (à mão ou pelo pipeline). Pede fix próprio, coordenado com a feat-126-19.
- Mensagem do guard, assinatura ou identidade do revisor, proteção de branch.
- Qualquer comando que marque pronto, mescle ou registre aceite humano.
- Réplica na linha 6.0.
