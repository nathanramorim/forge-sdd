# feat-97-04: listagem real de worktrees e gc dedicado

**Iniciativa:** 97-finalizar-implementacoes-pendentes
**Origem:** `fix-97-02` (`fixes/fix-97-02-up-repete-prompts-e-worktrees.md`), itens 1, 2, 3, 4 (parte de domínio), 8 e 10 da Correção
**Versão alvo:** 5.3.2
**Status:** ready
**Tamanho:** M
**Depende de:** nenhuma

## Objetivo

Só worktree real entra na lista de ociosos. Um worktree de um nível (`.forge/runtime/worktrees/<nome>`) vira **uma** entrada, e pasta comum nunca é oferecida. A remoção passa a ser por caminho conferido. O `forge pipeline worktree gc` ganha `--remover <entrada>` para uso sem TTY. O item 9 (chat `/limpar-worktrees`, comandos e goldens) foi separado na `feat-97-07` (S), como a seção "Split proposto" da spec prevê quando a 97-04 passa de `M`: com ele a feature cruzaria três contextos (`internal/pipeline`, `cmd` e os templates e goldens do scaffold, cerca de 20 arquivos).

## Modelo do módulo

**Enxuto** (`ARQ-11`): estende `internal/pipeline/worktree_gc.go` e `worktree.go` e o subcomando `gc` de `cmd/forge-sdd/worker.go`. Não cria pacote nem subcomando de topo. A regra (o que é worktree e o que é seguro) fica em `internal/pipeline`; o `cmd` só lê flags e chama (`ARQ-01`, `ARQ-02`).

### Arquivos-alvo

| Arquivo | Linhas | Mudança |
|---|---|---|
| `internal/pipeline/worktree_gc.go` | novo trecho; `:37-136` (`ListStaleWorktrees`), `:139` (`SweepWorktrees`) | `ListarWorktreesGit`; `ListStaleWorktrees` sobre o leitor; `StaleWorktree.Entrada()`; sweep por caminho |
| `internal/pipeline/worktree.go` | `:14-24` (`wtIDRe`, `WorktreePath`), `:51-76` (`RemoveWorktree`), `:78` (`confirmarDentroDeWorktrees`) | `RemoveWorktreePath(dir, path, force)`; `RemoveWorktree` delega |
| `internal/pipeline/worktree_gc_test.go` | `:19-130` | testes novos abaixo; os `TestWorktreeGC_*` existentes se ajustam ao leitor (orphan agora precisa ser worktree real) |
| `cmd/forge-sdd/worker.go` | `:237-297` (`gcAskConfirm`, `pipelineWorktreeGcCmd`) | lista nova, `--remover` repetível, uma linha por entrada, sem travessão longo (`:265`) |
| `cmd/forge-sdd/worker_test.go` (ou `worktree_gc_cmd_test.go`) | novo | testes do `gc` |
| `internal/scaffold/templates/.agents/skills/sdd-build/references/worker-job.md.tmpl` | `:6` | item 10 |
| `.agents/skills/sdd-build/references/worker-job.md` | `:6` | espelho do item 10 |
| `internal/scaffold/testdata/golden/.agents/skills/sdd-build/references/worker-job.md` | `:6` | golden do item 10 (`TST-02`) |

### Contratos

```go
// WorktreeGit é uma entrada de `git worktree list --porcelain`.
type WorktreeGit struct {
    Path   string // caminho absoluto resolvido (EvalSymlinks)
    Branch string // "refs/heads/..." ou "" (detached)
    Locked bool
}

// ListarWorktreesGit lê `git worktree list --porcelain` (via layout.Git) e devolve todas as entradas.
// Erro de git devolve erro enriquecido (COD-03); quem chama não oferece nada (SEG-01).
// É o leitor único que o fix-106-05 vai estender (DUP-01).
func ListarWorktreesGit(dir string) ([]WorktreeGit, error)

// Entrada é o rótulo estável: "job/task" (dois níveis) ou "nome" (um nível, TaskID == "").
func (w StaleWorktree) Entrada() string

// RemoveWorktreePath remove um worktree por caminho: resolve o caminho, exige que esteja sob
// layout.Worktrees(dir) (mesma lógica de confirmarDentroDeWorktrees) E conste em ListarWorktreesGit;
// roda `git worktree remove [--force] <path>`. Apaga a branch forge/<job>-<task> só em dois níveis.
func RemoveWorktreePath(dir, path string, force bool) error
```

### Regras da listagem (`ListStaleWorktrees`)

1. Fonte: `ListarWorktreesGit(dir)`, filtrada aos caminhos resolvidos sob `layout.Worktrees(dir)` (o worktree principal sai). Pasta que não está no leitor **nunca** é listada.
2. `<raiz>/<job>/<task>`: mantém a classificação por job de hoje (barramento + fila).
3. `<raiz>/<nome>`: **uma** entrada `JobID=nome`, `TaskID=""`, classificada pelo barramento como hoje (orphan conta como seguro). Nenhuma subpasta dele vira entrada.
4. Caminho com mais de dois níveis sob a raiz: ignorado.
5. `Locked=true`: `Safe=false`, `Reason="worktree travado (git worktree lock)"`.
6. Nomes de pasta com ponto (`.agents`) não passam por `wtIDRe`: a entrada de um nível não usa `WorktreePath`.

### Remoção (`SweepWorktrees`)

- Usa `RemoveWorktreePath`: dois níveis com `force=true` (comportamento de hoje); um nível com `force=false` (o `git` recusa se houver alteração ou arquivo não rastreado; risco R1 da spec).
- Cada erro sai enriquecido com a entrada (`fmt.Errorf("remover %s: %w", w.Entrada(), err)`, `COD-03`). O resumo em uma linha no fluxo de abertura é da `feat-97-05`.
- `git worktree prune` uma vez ao final, como hoje.

### `forge pipeline worktree gc`

- Lista com a função nova; uma linha por entrada: `  [pode remover] <entrada>: <motivo>` ou `  [protegido] ...` (pt-BR, sem travessão longo, `COD-05`).
- `--remover <entrada>` (`StringArray`, repetível): remove só as entradas pedidas, **sem** `gcAskConfirm`. Entrada que não está na lista ou não é segura é recusada com uma linha (`SEG-01`); o comando segue com as demais e retorna erro (saída ≠ 0) se alguma foi recusada ou falhou.
- `--dry-run` vence `--remover`: lista e não remove nada (`ARQ-05`).
- Sem `--remover`: comportamento de hoje (confirmação única).

### Item 10: prevenção na origem

Em `worker-job.md` (template, espelho e golden), passo 2, trocar "um `git worktree` por tarefa em `.forge/runtime/worktrees/`" por "um worktree por tarefa com `forge pipeline worktree add --id <job> --task <task>`" (cria `<job>/<task>`; `cmd/forge-sdd/worker.go:197-225`).

## Decisões do projeto aplicadas

- `DUP-01`: `worktree_gc.go` é o único dono de "worktree ocioso"; `ListarWorktreesGit` nasce aqui e o fix-106-05 o estende (tirando o filtro de raiz), sem criar outro leitor.
- `SEG-01`: saída do `git` e nomes de pasta são dados externos; remoção por caminho só se resolvido dentro da raiz **e** presente no leitor; falha de consulta vira "não oferecer"; `--remover` só aceita entradas da lista.
- `ARQ-06`: o `gc` continua sob `forge pipeline worktree`; nenhum topo novo (D-b da spec).
- `ARQ-05`: `gc --dry-run` não remove nada, mesmo com `--remover`.
- `COD-03`: erros de remoção com a entrada no contexto.
- `COD-04`: a varredura de dois níveis por `os.ReadDir` sai; `RemoveWorktree` delega a `RemoveWorktreePath` (sem lógica duplicada).
- `COD-05`: mensagens em pt-BR, sem travessão longo.
- `TST-02`: mudança no template `worker-job.md.tmpl` atualiza o golden no mesmo PR.
- `TST-03`/`TST-04`: testes com `git worktree add` real em `t.TempDir()`, casos conformes e negativos.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Classificação de ociosos | `internal/pipeline/worktree_gc.go:37` | `ListStaleWorktrees` varre 2 níveis com `os.ReadDir` sem conferir worktree | estender | Trocar a fonte pelo leitor do `git`; a regra por job continua |
| Remoção | `internal/pipeline/worktree.go:51`, `worktree_gc.go:139` | `RemoveWorktree(dir, job, task)` com `--force` fixo; sweep por par validado | estender | Remoção por caminho conferido; um nível sem `--force` |
| Lista real de worktrees | `layout.Git` | `git worktree list --porcelain` não usado | criar | Leitor único (`ListarWorktreesGit`) que o 106-05 estende |
| Confinamento à raiz | `internal/pipeline/worktree.go:78` (`confirmarDentroDeWorktrees`) | existe | reusar | Mesma checagem para a remoção por caminho |
| CLI dedicada | `cmd/forge-sdd/worker.go:240-297` | `gc` com `--dry-run` e confirmação | estender | `--remover` repetível, sem TTY, para o chat da 97-07 |
| Criação de worktree por tarefa | `cmd/forge-sdd/worker.go:197-225` (`pipeline worktree add`) | cria `<job>/<task>` | reusar | O `worker-job.md` passa a mandar usar este comando |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-05`, `ARQ-06`, `ARQ-11`, `COD-01`, `COD-03`, `COD-04`, `COD-05`, `DUP-01`, `DUP-02`, `SEG-01`, `TST-01`, `TST-02`, `TST-03`, `TST-04`, `TST-05`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-seguranca`, `sdd-reuso-e-duplicacao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
# só worktree real; um nível é uma entrada; pasta comum nunca é oferecida; travado nunca é seguro
go test ./internal/pipeline/... -count=1 -run 'TestListarWorktreesGitLePorcelain|TestListStaleWorktreesUmNivelEhUmaEntrada|TestListStaleWorktreesIgnoraPastaQueNaoEhWorktree|TestListStaleWorktreesTravadoNuncaSeguro'
# um nível sai por git worktree remove no caminho certo; fora da raiz é recusado; sujo não sai sem --force
go test ./internal/pipeline/... -count=1 -run 'TestSweepRemoveWorktreeUmNivelPeloCaminho|TestRemoveWorktreePathRecusaForaDaRaiz|TestSweepUmNivelSujoNaoRemoveSemForce'
# gc dedicado na CLI
go test ./cmd/forge-sdd/... -count=1 -run 'TestWorktreeGcRemoverSemTTY|TestWorktreeGcListaUmNivelComoUmaEntrada'
# item 10: template, espelho e golden
go test ./internal/scaffold/... -count=1 -run 'TestGoldenInit'
grep -q 'forge pipeline worktree add --id <job> --task <task>' internal/scaffold/templates/.agents/skills/sdd-build/references/worker-job.md.tmpl .agents/skills/sdd-build/references/worker-job.md
go vet ./...
go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** repositório em `t.TempDir()` com `.forge/runtime/worktrees/f50d-painel` criado por `git worktree add` (com `.agents/` e `docs/` dentro) e a pasta comum `.forge/runtime/worktrees/lixo/docs` (sem `.git`). A lista tem **exatamente uma** entrada (`f50d-painel`) e `lixo/docs` não aparece. Depois do sweep, `f50d-painel` some do `git worktree list` e os erros não contêm "inválido para worktree" nem "is not a working tree". O mesmo worktree com um arquivo não rastreado **continua em disco**.

**Atenção do Builder:** no macOS o `t.TempDir()` fica sob `/var` (link para `/private/var`) e o porcelain devolve o caminho real; compare caminhos depois de `filepath.EvalSymlinks` nos dois lados. Se a iniciativa 122 (worktree efêmero) entrar na `main` antes, confira o layout `<job>/<task>` (R4 da spec).
