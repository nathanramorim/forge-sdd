# Plano: 129 Repositório de referência e harness na instalação

Strangler: o `init` atual continua valendo até a task 129-04 ligar a pergunta. No máximo 7 tasks por onda; cada task deixa `go vet ./...` e `go test ./...` verdes e pode ser revertida sozinha.

## Pré-requisitos (fora desta iniciativa)
- `arsenal-ia`: contrato RAG (`feat/rag-ready`) mesclado e commit fixado. Sem isso, só a 129-01 pode começar.
- Decisões D1 a D4 do `discovery.md` confirmadas pelo dono.

## Onda 1: núcleo da referência
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 129-01 | `internal/referencia`: validar origem (URL ou pasta), tipos de erro de acesso, leitor do `index.json` com contrato estrito no consumido e tolerante ao novo | `internal/referencia/` e testes | nenhuma | `ARQ-02`, `SEG-01`, `COD-03`, `TST-03`; `sdd-arquitetura`, `sdd-seguranca` |
| 129-02 | clone raso fora do Go (`git`, argumentos explícitos), checagem de acesso sem expor credencial, tamanho máximo | `internal/referencia/clone.go` e testes | 129-01 | `SEG-03`, `SEG-04`, `SEG-05`; `sdd-seguranca` |
| 129-03 | escolha de opções a partir do índice (só com documento, mais "Outro") e roteamento de documentos pela Constitution | `internal/referencia/rota.go` e testes | 129-01 | `DUP-01`, `TST-03` |
| 129-04 | instalação do harness: grava `.agents/arsenal/` e `ORIGEM.json` via `scaffold`, preserva edição, `--dry-run` | `internal/scaffold/`, `shouldPreserve` e testes | 129-03 | `ARQ-05`, `SEG-02`; `sdd-arquitetura` |

## Onda 2: ligação ao `init`, `update` e `doctor`
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 129-05 | pergunta da referência primeiro no `init`; flags `--referencia` e `--sem-referencia`; endereço privado em `.forge/config/` | `internal/survey/`, `cmd/forge-sdd/`, `internal/config/` | 129-04 | `ARQ-01`, `ARQ-06`, `ARQ-10`, `SEG-04` |
| 129-06 | `forge update`: diff desde o commit gravado, troca só com confirmação, `.novo.md` para arquivo editado | `internal/scaffold/`, `cmd/forge-sdd/` | 129-05 | `SEG-02`, `TST-04` |
| 129-07 | `doctor`: origem, commit, data e aviso de defasagem; nota de release e `docs/atualizar.md` | `internal/doctor/`, `docs/` | 129-06 | `TST-04`, `COD-04` |

## Fatias e validação
- Fatia 1 (129-01 a 129-04): com pasta local de teste, o harness é gerado e checado por teste; sem rede.
- Fatia 2 (129-05 a 129-07): ponta a ponta no `init` com fake de prompt e fake de `git`; sem acesso, código 0.
- Validação: `go build ./...`, `go vet ./...`, `go test ./...`, `forge gate`; teste manual com o `arsenal-ia` privado em uma pasta vazia, com e sem acesso.

## Fora do plano
Escrever no arsenal; busca semântica; rules geradas em `.agents/rules/` (D3); TUI da 128.
