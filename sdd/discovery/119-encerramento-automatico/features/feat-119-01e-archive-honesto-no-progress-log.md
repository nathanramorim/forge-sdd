# feat-119-01e: archive honesto no progress-log e avisos do doctor

**Iniciativa:** 119-encerramento-automatico
**Origem:** `fix-119-01` (`fixes/fix-119-01-encerramento-de-entrega-concluida.md`), itens 5a a 5c do Comportamento esperado (seção A2)
**Status:** spec aprovada (Aprovação da spec da fix em 01/12/2026)
**Tamanho:** S
**Depende de:** nenhuma

## Objetivo

O `sdd/memory/progress-log.md` tem a linha "arquivada" da 118 (23/11, escrita à mão na sessão do `/archive`, PR #285) e da 88 (18/11, mesclada no PR #100 sem o move), mas as duas pastas continuam em `sdd/discovery`. A checagem de duplicata (`logHasArchive`) só funciona quando o texto bate exatamente. Esta feature garante que a linha só nasce depois do move, que não se repete e que o doctor mostra as divergências.

## Modelo do módulo

**Enxuto** (`ARQ-11`): regra em `internal/pipeline/archive.go`; avisos em `internal/doctor/fila.go`; texto na referência `sdd-operacao/references/archive.md`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/pipeline/archive.go` | `AutoArchiveInitiative` confirma o move (origem ausente, destino presente) antes de gravar; `logHasArchive` casa pelo ID com fronteira; nova `LinhasDeArquivo(progressLog) map[string]int` |
| `internal/doctor/fila.go` | avisos `arquivada-sem-mover` e `arquivada-duplicada` (não corrige nada) |
| `.agents/skills/sdd-operacao/references/archive.md` | proíbe escrever "arquivada" à mão no progress-log; quem grava é o `forge archive` |

### Contrato

- Linha gravada só depois do move confirmado; move que falha não grava nada.
- Duplicata: casa `Iniciativa <id> ` seguido de `concluída e arquivada`, com qualquer texto depois (`com sucesso.`, `: 7 features…`). O ID tem fronteira: a linha de `118-x` não conta para `18-x`.
- Linha já presente: não repete, e o move ainda acontece.
- Doctor: `arquivada-sem-mover` (linha presente e pasta em `sdd/discovery`), `arquivada-duplicada` (mais de uma linha para o mesmo ID). Só avisa.

## Decisões do projeto aplicadas

- **Decisão do dono (01/12):** arquivar segue como sugestão; nada arquiva sozinho.
- **ADR-0018:** gravação segura de arquivos do usuário (append só depois do move).
- `DUP-01` (uma regra de duplicata, usada por archive e doctor), `COD-03`, `SEG-01` (saída saneada).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Linha do progress-log | `AutoArchiveInitiative`, `logHasArchive` | grava após o move; duplicata por texto exato | estender | casar pelo ID |
| Pasta arquivada | `archivedDir` | serve | reusar | confirmar o move |
| Higiene no doctor | `internal/doctor/fila.go` | sem checagem de arquivamento | estender | dois avisos |
| Texto do `/archive` | `sdd-operacao/references/archive.md` | manda mover entradas para o progress-log | estender | proibir a linha à mão |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-11`, `COD-01`, `COD-03`, `DUP-01`, `DUP-02`, `SEG-01`, `SEG-07`, `TST-01`, `TST-03`, `GOV-01`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`, `sdd-fluxo-e-portao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/doctor -list 'TestDoctorArquivadaSemMover' | grep -F 'TestDoctorArquivadaSemMover'
# negativos: sem move não grava; linha existente não duplica
go test ./internal/pipeline -list 'TestArchiveNaoGravaArquivadaSemMover' | grep -F 'TestArchiveNaoGravaArquivadaSemMover'
go test ./internal/pipeline -list 'TestArchiveNaoDuplicaLinha' | grep -F 'TestArchiveNaoDuplicaLinha'
go test ./internal/pipeline -run 'TestArchive' -count=1
go test ./internal/doctor -run 'Arquivada' -count=1
grep -n 'arquivada' .agents/skills/sdd-operacao/references/archive.md
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestArchiveNaoGravaArquivadaSemMover` torna o destino sem permissão de escrita e falha se a linha aparecer no progress-log. `TestArchiveNaoDuplicaLinha` parte de uma linha em formato livre (`concluída e arquivada: 7 features…`) e falha se, depois do archive, houver mais de uma linha para o ID, se a pasta não tiver saído de `sdd/discovery`, ou se a linha de `118-x` for tomada como a de `18-x`.
