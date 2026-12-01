# feat-104-18a: guarda do lock no kernel

**Iniciativa:** 104-pipeline-em-subagentes
**Origem:** `fix-104-18` (`fixes/fix-104-18-lock-orfao-dois-donos.md`), seções "Correção proposta", "ADR" e "Testes a escrever"
**Status:** spec (enfileirada)
**Tamanho:** M
**Depende de:** nenhuma
**Desbloqueia:** as features 03 e 06 da iniciativa 126 (presença e um escritor por worktree)

## Objetivo

Com o lock órfão, mais de um chamador vence `AdquirirLock`: `tomar` apaga o lock que um terceiro acabou de publicar (J1), e `Renovar`, `Liberar` e o guarda `.tomada` têm a mesma janela "ler, decidir, mutar" (J2 a J5). `TestLock_ConcorrenciaUmSoVence` falha de forma intermitente: 2 de 5 rodadas do CI (Linux) e 1 de 250 no macOS em 2026-12-01; 1,5% em 6000 execuções no macOS em 30/11/2026. Esta feature põe toda leitura seguida de mutação do lock sob um guarda do sistema operacional (`flock` no Unix, `CreateFile` exclusivo no Windows), recusa tratar erro de E/S como órfão (J6) e marca cada aquisição com `posse` (J7). A lease em arquivo continua como está.

## Modelo do módulo

**Enxuto** (`ARQ-11`): `internal/harness` segue dono do lock; entram dois arquivos por sistema, sem pacote, comando ou flag novos (`DUP-01`).

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/harness/lock.go` | `AdquirirLock`, `Renovar` e `Liberar` sob o guarda; saem `tomar`, `.tomada`, `guardaMax`, o laço de 8 tentativas e o `Sleep`; `InfoLock.Posse`; `ErrGuardaOcupada`; costuras `tentarGuarda`, `ganchoLock`, `prazoGuarda` |
| `internal/harness/guarda_unix.go` (novo, `//go:build !windows`) | `OpenFile` com `O_NOFOLLOW` e `syscall.Flock(LOCK_EX\|LOCK_NB)`; fechar solta |
| `internal/harness/guarda_windows.go` (novo) | `syscall.CreateFile` com compartilhamento `0` e `FILE_FLAG_OPEN_REPARSE_POINT`; erro 32 = ocupado |
| `internal/harness/lock_test.go` | testes da tabela abaixo; os existentes passam sem alteração |
| `sdd/spec/adr/adr-<n>-guarda-do-lock-no-kernel.md` (novo; 0037 livre em 2026-12-01) | substitui a D-2 da ADR-0016 |
| `sdd/spec/decisions.md` (linha D19), `sdd/spec/modules.md` (`harness`) | citar o guarda e a nova ADR |

### Contrato

```go
var ErrGuardaOcupada = errors.New("guarda do lock ocupado")
// Em AdquirirLock, errors.Is(err, ErrLockOcupado) também é true.
// Em Renovar e Liberar, errors.Is(err, ErrLockPerdido) é false.

type InfoLock struct {
    Dono   string    `json:"dono"`
    PID    int       `json:"pid"`
    Posse  string    `json:"posse"` // sufixoUnico() por aquisição
    Inicio time.Time `json:"inicio"`
    Expira time.Time `json:"expira"`
}
```

### Regras, sob o guarda `<ini>.lock.guarda` (nunca removido)

1. Guarda que não é arquivo regular (link, diretório) é recusado antes de abrir (`SEG-01`).
2. Espera por novas tentativas curtas, sem bloquear no kernel, até `prazoGuarda` (10 s); estourou, `ErrGuardaOcupada`.
3. `AdquirirLock`: não existe, cria; válido, `ErrLockOcupado`; vencido, JSON ilegível ou não regular, remove e cria; erro de E/S, devolve o erro e não remove nada.
4. `Renovar` e `Liberar`: leem, conferem dono, PID e posse, e gravam sob o guarda; erro de E/S volta como está, não como `ErrLockPerdido`.
5. `ganchoLock(ponto)` é chamado entre a leitura e a mutação, nos pontos `adquirir:leu`, `renovar:leu` e `liberar:leu`.

`laco.go` e `leque.go` não mudam.

## Decisões do projeto aplicadas

- ADR-0015: o Go é dono do laço e do lock. ADR-0016: D-1 (lease, `Link` sem sobrescrever), D-3 e D-4 mantidas; a D-2 é substituída pela ADR nova desta feature (`GOV-01`).
- ADR-0034: a 126 reusa este lock; consulta sem adquirir, batimento e lease curta ficam com ela.
- `ARQ-01` (tudo em `internal/`), `ARQ-04` (só biblioteca padrão), `SEG-01` (guarda não segue link), `COD-03` (erros com contexto), `COD-04` (sai o guarda antigo).
- Decisões do dono de 2026-12-01: J1 a J7 neste fix; Windows por `CreateFile` da biblioteca padrão; `go test ./internal/harness` executado em Windows antes do merge, ou "não verificado" declarado no PR.
- Fluxo "Modo chat: pipeline em subagentes" (ADR-0015) inalterado.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Lock com lease | `internal/harness/lock.go` `AdquirirLock`, `Renovar`, `Liberar`, `InfoLock` | existe, com as janelas J1 a J7 | estender | A API exportada fica; muda só o miolo, e entram `Posse` e `ErrGuardaOcupada` |
| Publicação atômica | `internal/harness/lock.go` `criar`, `gravarNovo`, `sufixoUnico` | `Link` sem sobrescrever, temporário com `O_EXCL` | reusar | Continua publicando o lock; `sufixoUnico` gera a `posse` |
| Guarda de exclusão no kernel (`flock`, `LockFileEx`) | `*.go`, `go.mod` | não há | criar | `guarda_unix.go` e `guarda_windows.go` em `harness`, só `syscall` |
| Arquivo por sistema com `//go:build` | `cmd/forge-sdd/renderdir_fifo_test.go` | padrão usado só em teste | reusar | Mesmo padrão de etiqueta de build nos dois arquivos novos |
| Teste que reexecuta o binário como processo filho | `internal/harness/lock_test.go` | não há; só goroutines | criar | `TestLock_GuardaValeEntreProcessos`, `TestLock_ProcessoMortoSoltaAGuarda` e `TestLock_ProcessosDisputamOrfaoUmSoVence` reexecutam `os.Args[0]` |

## Dependências novas

`Nenhuma` (`ARQ-04`, `SEG-07`): só `syscall`; `golang.org/x/sys` continua indireta.

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-04`, `ARQ-11`, `SEG-01`, `SEG-02`, `SEG-07`, `COD-02`, `COD-03`, `COD-04`, `TST-01`, `TST-03`, `DUP-01`, `DUP-02`, `FLX-01`, `FLX-02`, `GOV-01`.

Rules: `sdd-arquitetura`, `sdd-seguranca`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`, `sdd-fluxo-e-portao`.

## Testes a escrever (`TST-03`)

| Teste | Prova |
|---|---|
| `TestLock_RemocaoSoComGuarda` | J1: com A parado em `adquirir:leu`, B não retorna; ao soltar, A vence e B recebe `ErrLockOcupado` |
| `TestLock_RenovarELiberarNaoAtravessamATomada` | J2, J3 e J4, nos pontos dos ganchos |
| `TestLock_GuardaAntigaContinuaValendo` | J5: guarda em uso com `mtime` antigo não é tomado |
| `TestLock_ErroDeLeituraNaoViraOrfao` | J6 (pula no Windows e como root); o arquivo permanece |
| `TestLock_PosseAntigaNaoRenovaNemLibera` | J7 |
| `TestLock_GuardaQueNaoEArquivoRegularERecusada` | link (alvo intocado) e diretório |
| `TestLock_PrazoDaGuardaDevolveErro` | `ErrGuardaOcupada` com os `errors.Is` do contrato |
| `TestLock_SemGuardaACorridaReaparece` | controle: com `tentarGuarda` sempre concedendo, o cenário J1 dá dois donos |
| `TestLock_GuardaValeEntreProcessos` | filho segura o guarda; o pai não adquire até ele soltar |
| `TestLock_ProcessoMortoSoltaAGuarda` | filho morto com o guarda; o pai adquire antes do prazo |
| `TestLock_ProcessosDisputamOrfaoUmSoVence` | 100 rodadas, 8 processos, largada comum; exatamente um vence |

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/harness -list 'TestLock_RemocaoSoComGuarda' | grep -F 'TestLock_RemocaoSoComGuarda'
go test ./internal/harness -run 'TestLock_RemocaoSoComGuarda' -count=50
go test ./internal/harness -list 'TestLock_RenovarELiberarNaoAtravessamATomada' | grep -F 'TestLock_RenovarELiberarNaoAtravessamATomada'
go test ./internal/harness -run 'TestLock_RenovarELiberarNaoAtravessamATomada' -count=50
go test ./internal/harness -list 'TestLock_GuardaAntigaContinuaValendo' | grep -F 'TestLock_GuardaAntigaContinuaValendo'
go test ./internal/harness -run 'TestLock_GuardaAntigaContinuaValendo' -count=1
# negativo: sem o guarda a corrida reaparece (dois donos), então os testes acima a detectam
go test ./internal/harness -list 'TestLock_SemGuardaACorridaReaparece' | grep -F 'TestLock_SemGuardaACorridaReaparece'
go test ./internal/harness -run 'TestLock_SemGuardaACorridaReaparece' -count=50
# negativo: erro de leitura não apaga lock válido
go test ./internal/harness -list 'TestLock_ErroDeLeituraNaoViraOrfao' | grep -F 'TestLock_ErroDeLeituraNaoViraOrfao'
go test ./internal/harness -run 'TestLock_ErroDeLeituraNaoViraOrfao' -count=1
# negativo: posse antiga é recusada
go test ./internal/harness -list 'TestLock_PosseAntigaNaoRenovaNemLibera' | grep -F 'TestLock_PosseAntigaNaoRenovaNemLibera'
go test ./internal/harness -run 'TestLock_PosseAntigaNaoRenovaNemLibera' -count=1
# negativo: guarda que não é arquivo regular é recusado
go test ./internal/harness -list 'TestLock_GuardaQueNaoEArquivoRegularERecusada' | grep -F 'TestLock_GuardaQueNaoEArquivoRegularERecusada'
go test ./internal/harness -run 'TestLock_GuardaQueNaoEArquivoRegularERecusada' -count=1
# negativo: prazo do guarda estourado devolve erro, sem declarar a posse perdida
go test ./internal/harness -list 'TestLock_PrazoDaGuardaDevolveErro' | grep -F 'TestLock_PrazoDaGuardaDevolveErro'
go test ./internal/harness -run 'TestLock_PrazoDaGuardaDevolveErro' -count=1
# entre processos
go test ./internal/harness -list 'TestLock_GuardaValeEntreProcessos' | grep -F 'TestLock_GuardaValeEntreProcessos'
go test ./internal/harness -run 'TestLock_GuardaValeEntreProcessos' -count=20
go test ./internal/harness -list 'TestLock_ProcessoMortoSoltaAGuarda' | grep -F 'TestLock_ProcessoMortoSoltaAGuarda'
go test ./internal/harness -run 'TestLock_ProcessoMortoSoltaAGuarda' -count=20
go test ./internal/harness -list 'TestLock_ProcessosDisputamOrfaoUmSoVence' | grep -F 'TestLock_ProcessosDisputamOrfaoUmSoVence'
go test ./internal/harness -run 'TestLock_ProcessosDisputamOrfaoUmSoVence' -count=1
# o teste intermitente: 500 vezes seguidas com -race e 2000 sem
go test -race ./internal/harness -run 'TestLock_ConcorrenciaUmSoVence$' -count=500 -timeout 9m
go test ./internal/harness -run 'TestLock_ConcorrenciaUmSoVence$' -count=2000 -timeout 9m
go test -race ./internal/harness -run 'TestLock_Concorrencia|TestLock_Remocao|TestLock_RenovarELiberar' -count=20
# sem regressão e três sistemas compilando
go test ./internal/harness ./internal/pipeline -count=1
GOOS=linux go vet ./internal/harness
GOOS=darwin go vet ./internal/harness
GOOS=windows go vet ./internal/harness
# o guarda antigo saiu (COD-04)
if grep -rnE 'guardaMax|\.tomada|\) tomar\(' internal/harness --include='*.go'; then exit 1; fi
# ADR nova presente e ligada à 0016
grep -l 'ADR-0016' sdd/spec/adr/adr-*-guarda-do-lock-no-kernel.md
go vet ./...
```

O bloco leva de 7 a 9 min; em máquina lenta, rodar direto no shell, fora do `--executar-criterios`. No PR, registrar o resultado de `go test ./internal/harness` em Windows ou declarar "não verificado".

**Teste negativo obrigatório (`TST-03`):** `TestLock_SemGuardaACorridaReaparece` troca `tentarGuarda` por uma função que sempre concede e reproduz J1 pelos ganchos; ele falha se aparecer só um dono, o que prova que os testes de J1 a J5 enxergam a corrida. `TestLock_ErroDeLeituraNaoViraOrfao` falha se o lock válido ilegível for apagado.
