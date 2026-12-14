# fix-106-42: o PR de arquivamento não tem onde gravar o parecer, e o P-24 barra o `pipeline pr` por arquivo fora do diff

**Branch da spec:** `fix/106-42-parecer-do-arquivamento-e-p24-fora-do-diff`. **Correção:** uma branch por item do split, a partir da principal.
**Origem:** iniciativa 106: barreira de PR (`scripts/pr_guard.py`, feat-106-14) e registro fora da fila (fix-106-40). Citadas: 104 (`forge pipeline pr` e o P-24 nele, ondas 2 e 3) e 69/v4.6.1 (P-24, `forge archive`).
**Tamanho:** `S`.
**Aprovação da spec:** aprovada (vale com o merge deste PR pelo dono).
**Próximo passo:** aguardando o dono priorizar (Conferência 1 e merge depois). Nada enfileirado.

## Sintoma

Um projeto consumidor (forge 5.3.6-beta, projeto em 5.3.4-beta) relatou cinco atritos:

1. **(bloqueia)** No PR de arquivamento, na branch `chore` sem iniciativa ativa, `forge queue review <alvo> --fora-da-fila --ponto entrega --head <sha> --verdict-file <arq>` responde `não há iniciativa dona do verdicts/: use --iniciativa <id> ou a branch da iniciativa (...)`. O guard exige `conforme` para `gh pr ready` e `gh pr merge`, que saíram à mão.
2. **(mensagem)** `forge queue review <task-id>` logo depois de o job concluir a task responde `task "feat-f1c9-01-api-do-quadro" não encontrada na fila. Para o que não vai à construção ... --fora-da-fila ...`, sem a iniciativa nem o SHA preenchidos.
3. **(bloqueia)** `forge pipeline pr` barra com `✗ [P-24] (DUP-10 / Orçamento de contexto): acima do orçamento: .claude/agents/orquestrador.md (4862/420 bytes)`. O arquivo não estava no diff, e o Builder não abriu o PR.
4. **(texto)** `forge queue review ... && gh pr ready N` na mesma linha é barrado: o hook avalia a linha antes de o parecer existir.
5. **(mensagem)** `forge archive` recusa rodar fora da principal ou da branch da iniciativa, e a mensagem não diz como seguir.

## Feature Correlacionada

- **Arquivos de origem:** `internal/queue/registro.go`, `internal/queue/consulta.go`, `internal/layout/resolve.go`, `scripts/pr_guard.py` (e o template), `internal/gate/gate.go`, `internal/pipeline/pr.go`, `internal/pipeline/archive.go`, `.agents/skills/sdd-governanca/references/revisar.md`.
- **Causa-raiz por item** (main `9e951a5`):
  1. `iniciativaDoRegistro` (`internal/queue/registro.go:280-290`) só aceita iniciativa resolvida por `layout.ResolveInitiative`. Com `--iniciativa`, `explicitInitiative` (`internal/layout/resolve.go:101-110`) exige a pasta em `sdd/discovery`. O `forge archive` move a pasta para `sdd/archive/discovery/<id>` (`internal/pipeline/archive.go:109-127`), então no PR de arquivamento não sobra dona. Do outro lado, o guard só lê `sdd/discovery/*/verdicts/*.json` (`scripts/pr_guard.py:242`, template `:242`), e a consulta de violação só lista `sdd/discovery` (`pastasDeIniciativa`, `internal/queue/consulta.go:158-175`).
  2. `Review` procura o alvo só nos itens de `Load(dir)` (`internal/queue/registro.go:148-163`). Sem item, a mensagem traz `<sha>` e nenhuma iniciativa, embora o Go já tenha os dois.
  3. `checkP24ContextBudgets` (`internal/gate/gate.go:858-901`) mede a árvore inteira, sem olhar o diff. Um arquivo com nome da lista `managedAdapterNames` (`gate.go:826-832`, onde está `orquestrador`, que o scaffold do Claude não gera mais) reprova. `runGateA` (`internal/pipeline/pr.go:229-241`) trata toda reprovação como bloqueio. O P-29 (`internal/gate/p29_instrucoes.go:23-24`) já segue a regra "a branch não tocou, só aviso", mas só para a instrução raiz.
  4. `avaliar_comando` (`scripts/pr_guard.py:862-892`) avalia todos os segmentos antes de qualquer um rodar, e o parecer é lido uma vez (`:884-887`). Na mesma linha o `conforme` ainda não existe. É o desenho (fail-closed), e `revisar.md:15-17` não avisa.
  5. `branchGuard` (`internal/pipeline/archive.go:181-198`) devolve `troque de branch antes de arquivar` sem o comando. Uma branch `chore/...` nunca passa.
- **Evidência:** saídas do relato acima (texto literal do projeto consumidor). O código citado reproduz as mensagens dos itens 1, 2, 3 e 5 palavra por palavra (`registro.go:160` e `:286`, `gate.go:890-893`, `archive.go:197`).

## Comportamento esperado

### Item 1: o parecer do PR de arquivamento (corrige)

Com `--iniciativa <id>` (ou `FORGE_INICIATIVA`), `forge queue review <alvo> --fora-da-fila ... --head <sha>` aceita iniciativa **arquivada** quando ela não existe em `sdd/discovery`. Nesse caso grava em `sdd/archive/discovery/<id>/verdicts/`, com as mesmas recusas, a mesma trava e o mesmo contrato do fix-106-40.

- A resolução para arquivada vale **só** em `iniciativaDoRegistro`. `ResolveInitiative` e os demais comandos não mudam.
- **Guard do CLI (`cmd/forge-sdd/main.go`):** hoje `forge queue review` está em `requerIniciativa`, e o `PersistentPreRunE` recusa a iniciativa arquivada antes de o comando rodar. O guard passa a não chamar `layout.RequireInitiative` **só** em `queue review --fora-da-fila`; quem resolve e recusa nesse caso é `iniciativaDoRegistro`, que já devolve os erros de ambiguidade e de pasta inexistente. `queue review` sem `--fora-da-fila` e os outros comandos da lista seguem como hoje.
- **Como achar a arquivada:** `layout` ganha a resolução do id explícito (`--iniciativa`, depois `FORGE_INICIATIVA`) para `sdd/archive/discovery/<id>`, usada só quando a pasta não existe em `sdd/discovery`. O id passa por `ValidInitiative` antes de virar caminho (`SEG-01`) e link simbólico é recusado. `pipeline.archivedDir` passa a usar a mesma função (`DUP-01`).
- `recusarAlvoNaFila` passa a ler a `queue.json` da pasta dona já resolvida, ativa ou arquivada.
- Sem `--iniciativa` nem env, a recusa continua. A mensagem passa a citar a arquivada: `... ou, no PR de arquivamento, --iniciativa <id da arquivada>`.
- `pastasDeIniciativa` passa a listar também `sdd/archive/discovery/*`. A consulta de violação (G6) e `retirarConformes` (G8) enxergam o que foi gravado lá, com a mesma leitura tolerante.
- O guard (script e template, iguais) lê também `sdd/archive/discovery/*/verdicts/*.json`. A regra continua a mesma: só vale `conforme` com `head_sha` do HEAD.

**Por que esta opção:** dispensar `chore/archive` no guard custaria uma linha, mas abriria `ready` e `merge` para qualquer branch com esse nome. Seria um desvio por convenção de nome, que um agente também cria, e furaria a barreira da ADR-0022 e da ADR-0027. A opção escolhida estende duas listas que já existem (as pastas lidas pelo Go e o glob do guard) e uma resolução. Não cria comando, flag nem contrato.

Os testes deste item passam pelo `rootCmd`, para provar o caminho que o usuário usa, e não só a função de `internal/queue`.

### Item 3: P-24 fora do diff não bloqueia o `pipeline pr` (corrige)

- `gate.Options` ganha a ref de comparação **só do P-24**. Quando ela vem preenchida, o P-24 calcula `merge-base(ref, HEAD)..HEAD` com o mesmo `git diff --name-only --no-renames` do P-29, extraído para um helper único (`DUP-01`).
- Arquivo gerenciado acima do orçamento que a branch **não** tocou vira aviso (`Passed: true`, evidência `fora do diff, não bloqueia: ...`). O que a branch tocou continua reprovando.
- Se não der para calcular o merge-base ou o diff, o P-24 se comporta como hoje e reprova (fail-closed).
- `runGateA` passa a base do job nesse campo. Não passa `Options.Base`, então P-28, P-29 e P-30 seguem fora do `pipeline pr`.
- `forge gate` sem a flag não muda, e o CI segue igual.

**Por que esta opção:** baseline ou waiver pedem arquivo novo, formato e manutenção. A regra "fora do diff só avisa" já existe no P-29, e aqui ela é reaproveitada no ponto em que o Builder trava. A lista `managedAdapterNames` não muda (mudá-la é decisão D2, abaixo).

### Item 2: mensagem com o comando preenchido

Com task não encontrada, a mensagem de `registro.go:160` traz o comando pronto: `forge queue review <alvo> --fora-da-fila --ponto entrega --iniciativa <id resolvida> --head <HEAD de --dir> --verdict-file <arquivo>`. Se não der para ler o HEAD, fica `<sha>`. Se não houver iniciativa, a parte `--iniciativa` sai. A orientação de enfileirar (feat-126-07) continua.

### Item 4: duas chamadas (texto)

`revisar.md` (repositório, template e golden) ganha, junto da linha 17, a frase fixa: `Registre o parecer e rode gh pr ready em duas chamadas: na mesma linha o hook avalia antes de o parecer existir.` O hook não muda.

### Item 5: mensagem do `forge archive`

`branchGuard` passa a dizer o caminho: `rode na principal (<base>) ou na branch da iniciativa: git switch <branch da iniciativa> (ou git switch -c <branch da iniciativa> <base>) e repita forge archive --initiative <id>`. A regra não muda.

## Modelo do módulo

**Enxuto** (`ARQ-11`): nenhum pacote, estado, contrato, comando ou arquivo de configuração novo. Donos: `internal/queue` (registro do parecer), `internal/gate` (P-24), `internal/pipeline` (PR e arquivamento), `internal/layout` (caminho da arquivada), o guard (leitor). Em `cmd/` muda só a condição do guard de iniciativa.

## Decisões do projeto aplicadas

- **ADR-0022:** parecer preso ao `head_sha`, PR em draft. O arquivamento passa a cumprir a barreira em vez de contorná-la.
- **ADR-0027:** o guard mantém leitura, fail-open e bloqueio real. Só o glob ganha uma pasta.
- **ADR-0035 e 126 RN-20:** o registro não aprova nem mescla. O merge de spec e fix continua do dono.
- **fix-106-40 (G6 a G8, trava):** valem como estão e passam a alcançar a pasta arquivada.
- **P-29 (DUP-10):** a regra "a branch não tocou, só aviso" é a mesma, levada ao P-24 no `pipeline pr`.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| dona do `verdicts/` | `registro.go:280` `iniciativaDoRegistro` | só `sdd/discovery` | **estender** | um ponto, sem mexer em `ResolveInitiative` |
| guard de iniciativa do CLI | `cmd/forge-sdd/main.go` `requerIniciativa` e `PersistentPreRunE` | recusa a arquivada antes do comando | **estender** | exceção só para `--fora-da-fila` |
| pasta arquivada | `layout.Archive`, `pipeline.archivedDir` (`archive.go:200`) | caminho montado só no `pipeline` | **mover** para o `layout` | `queue` não importa `pipeline` |
| pastas lidas pela G6/G8 | `consulta.go:158` `pastasDeIniciativa` | só `sdd/discovery` | **estender** | uma casa (`DUP-01`) |
| leitor do guard | `pr_guard.py:242` | um glob | **estender** | mesma validação |
| diff da branch | `p29_instrucoes.go:26-40` | inline no P-29 | **extrair helper** e reusar no P-24 | `DUP-01` |
| aviso fora do diff | P-29 | só instrução raiz | **reusar a regra** | nenhum conceito novo |
| mensagens | `registro.go:160`, `archive.go:197` | texto genérico | **estender** | só texto |
| baseline e waiver | nenhum | não existe | **não criar** | complexidade |

## Arquivos que toca

`cmd/forge-sdd/main.go`, `cmd/forge-sdd/queue_review_test.go`, `internal/layout/resolve.go`, `internal/queue/registro.go`, `internal/queue/consulta.go`, `internal/queue/registro_test.go`, `internal/gate/gate.go`, `internal/gate/p29_instrucoes.go`, `internal/gate/p24_budget_test.go`, `internal/pipeline/pr.go`, `internal/pipeline/pr_test.go`, `internal/pipeline/archive.go`, `internal/pipeline/archive_test.go`, `scripts/pr_guard.py` e `internal/scaffold/templates/scripts/pr_guard.py.tmpl`, `scripts/pr_guard_test.go`, e `revisar.md` (repositório, template e golden).

Não toca: Constituição, ADRs, `ResolveInitiative`, `managedAdapterNames`, `forge gate` sem flag, o CI.

## Impacto e riscos

- A G6 passa a ler os pareceres arquivados. Um registro arquivado ilegível ou com tipo errado recusa `conforme` e diz o arquivo, como já acontece em `sdd/discovery`. O teste usa cópias dos 12 registros reais de `sdd/archive/discovery/*/verdicts/`.
- Uma `violacao` do mesmo HEAD gravada numa arquivada barra o `conforme`. É o comportamento desejado.
- O projeto consumidor precisa do binário novo e de `forge update` (o guard é copiado pelo scaffold).
- No `pipeline pr`, um adaptador gerenciado acima do orçamento que a branch não tocou deixa de bloquear. O `forge gate` do CI continua reprovando.

## Dependências novas

Nenhuma (`SEG-07`).

## Decisões para o dono

- **D1 (item 1):** a iniciativa arquivada como dona do parecer (recomendada) ou o guard dispensar `chore/archive`. A segunda não é recomendada, porque é um desvio por nome de branch. **Aprovada pelo dono junto com a spec (14/12/2026, [registro no PR](https://github.com/nathanramorim/forge-sdd/pull/420#issuecomment-7687193545)): a iniciativa arquivada como dona do parecer.**
- **D2 (fora do escopo):** tirar `orquestrador` de `managedAdapterNames`, já que o scaffold do Claude não gera `.claude/agents/orquestrador.md`, só os chatmodes do Copilot (`.github/chatmodes`) e do Gemini. Isso resolveria também o CI do consumidor, mas muda o que conta como gerenciado. Fica para um fix próprio, se o dono quiser. **Aprovada pelo dono junto com a spec (14/12/2026, [registro no PR](https://github.com/nathanramorim/forge-sdd/pull/420#issuecomment-7687193545)): a posição da spec, fora do escopo deste fix; a lista não muda aqui.**

## Rules e IDs da Constituição Aplicáveis

Rules `sdd-arquitetura.md`, `sdd-seguranca.md`, `sdd-reuso-e-duplicacao.md`, `sdd-codigo-e-testes.md`, `sdd-fluxo-e-portao.md`.
IDs: `ARQ-11`, `SEG-01`, `SEG-06`, `DUP-01`, `DUP-10`, `TST-01`, `FLX-03`, `FLX-06`.

## Critérios de Aceitação Executáveis

Os nomes de teste são o contrato da implementação. Antes dela, as linhas de contagem falham de propósito.

```bash
set -o pipefail
go build ./... && go vet ./... && go test ./...
# item 1: registro fora da fila em iniciativa arquivada; G6 e guard leem a pasta arquivada
T1='^(TestRegistroForaDaFilaEmIniciativaArquivada|TestViolacaoEmArquivadaBarraConforme|TestConsultaLeRegistrosArquivadosReais)$'
[ "$(go test ./internal/queue -list "$T1" | grep -o '^Test' | wc -l)" -eq 3 ]
go test ./internal/queue -run "$T1" -count=1
G1='^(TestGuardLeConformeDeIniciativaArquivada|TestGuardIgnoraArquivadaDeOutroHEAD)$'
[ "$(go test ./scripts -list "$G1" | grep -o '^Test' | wc -l)" -eq 2 ]
go test ./scripts -run "$G1" -count=1
# negativo: sem --iniciativa na branch chore segue recusado; iniciativa inexistente também em sdd/archive é recusada
N1='^(TestRegistroSemIniciativaSegueRecusandoECitaArquivada|TestRegistroRecusaIniciativaInexistenteMesmoArquivada)$'
[ "$(go test ./internal/queue -list "$N1" | grep -o '^Test' | wc -l)" -eq 2 ]
go test ./internal/queue -run "$N1" -count=1
# item 1 pela CLI: passa pelo PersistentPreRunE; sem --fora-da-fila o guard continua recusando
C1='^(TestQueueReviewForaDaFilaEmIniciativaArquivada|TestQueueReviewNaFilaRecusaIniciativaArquivada|TestQueueReviewForaDaFilaRecusaIniciativaInexistente)$'
[ "$(go test ./cmd/forge-sdd -list "$C1" | grep -o '^Test' | wc -l)" -eq 3 ]
go test ./cmd/forge-sdd -run "$C1" -count=1
# item 3: P-24 fora do diff só avisa no pipeline pr
T3='^(TestP24ArquivoForaDoDiffSoAvisa|TestP24ArquivoTocadoPelaBranchReprova|TestP24SemMergeBaseSegueReprovando)$'
[ "$(go test ./internal/gate -list "$T3" | grep -o '^Test' | wc -l)" -eq 3 ]
go test ./internal/gate -run "$T3" -count=1
# negativo: pipeline pr não liga P-28/P-29/P-30 e segue barrando P-24 em arquivo tocado
N3='^(TestRunGateANaoBloqueiaP24ForaDoDiff|TestRunGateANaoLigaChecksDeBase)$'
[ "$(go test ./internal/pipeline -list "$N3" | grep -o '^Test' | wc -l)" -eq 2 ]
go test ./internal/pipeline -run "$N3" -count=1
# item 2: mensagem traz --iniciativa e o HEAD preenchidos
[ "$(go test ./internal/queue -list '^TestReviewTaskForaDaFilaSugereComandoPreenchido$' | grep -o '^Test' | wc -l)" -eq 1 ]
go test ./internal/queue -run '^TestReviewTaskForaDaFilaSugereComandoPreenchido$' -count=1
# item 5: mensagem do archive traz git switch e forge archive --initiative
[ "$(go test ./internal/pipeline -list '^TestBranchGuardIndicaCaminho$' | grep -o '^Test' | wc -l)" -eq 1 ]
go test ./internal/pipeline -run '^TestBranchGuardIndicaCaminho$' -count=1
# item 4: frase fixa nas três cópias de revisar.md
F='Registre o parecer e rode gh pr ready em duas chamadas'
for f in .agents/skills/sdd-governanca/references/revisar.md internal/scaffold/templates/.agents/skills/sdd-governanca/references/revisar.md.tmpl internal/scaffold/testdata/golden/.agents/skills/sdd-governanca/references/revisar.md; do grep -qF "$F" "$f"; done
# negativo: o guard não ganha dispensa por nome de branch
! grep -nE 'chore/archive' scripts/pr_guard.py internal/scaffold/templates/scripts/pr_guard.py.tmpl || exit 1
```
