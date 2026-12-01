# fix-104-18 — Lock órfão não pode ter dois donos

**Branch da spec:** `fix/104-18-lock-orfao-dois-donos` (só spec; o código vai em outra branch, pelo Builder)
**Origem:** `TestLock_ConcorrenciaUmSoVence` intermitente na `main` (29/11/2026); lock criado na feat-104-06 (#117)
**Tamanho:** `M`
**Status:** `split-feito` (feature `feat-104-18a`)
**Aprovação da spec:** aprovada ([Seguir] do dono em 2026-12-01; recomendações das "Decisões do dono" adotadas)

## Problema

Na recuperação de um lock vencido, dois chamadores recebem a posse. O mesmo arquivo `internal/harness/lock.go` ainda tem outras janelas que dão o mesmo resultado. A 126 quer reusar o lock para presença por papel e para "um escritor por worktree": ali dois donos significam duas sessões escrevendo na mesma árvore.

**Alcance hoje:** os chamadores são `pipeline.RunChat` (`laco.go:135`, chave = iniciativa) e `pipeline.PrepararLeque` (`leque.go:120`, chave `worktree-principal`), ambos com lease de 15 min. Não achei chamador deles em `cmd/` na `main` (a6df0d8): o dano em produção é latente e passa a ser real quando forem ligados, ou na 126.

## Feature Correlacionada

- Origem: `feat-104-06-laco-no-go` e ADR-0016; código em `internal/harness/lock.go`.

### Causa-raiz (hipótese CONFIRMADA)

`tomar` remove o arquivo sempre que a releitura não devolve um lock válido, inclusive quando devolve "não existe" (`lock.go:141-144`). `criar` não passa pelo guarda `.tomada`; por isso um terceiro publica um lock entre a releitura e o `os.Remove`, e o `Remove` apaga o lock recém-criado.

Rastro de uma falha, copiado da cópia instrumentada (A e B tinham lido o órfão):

```text
releitura: expirado:morto
remove apos releitura=expirado:morto: removeu=true
publicou ...o1        <- primeiro dono
releitura: NAO-EXISTE
remove apos releitura=NAO-EXISTE: removeu=true   <- apagou o lock do primeiro
publicou ...o3        <- segundo dono
```

### Evidência (cópia no scratchpad, macOS arm64, 10 CPUs, Go 1.27.4)

| Medição | Resultado |
|---|---|
| `main` sem alteração, 3 rodadas de 2000 | 23, 37 e 31 falhas (91/6000 = 1,5%); todas `órfão=true`, 2 vencedores |
| Cópia instrumentada, 600 execuções | 18 falhas; 18 de 18 com `releitura=NAO-EXISTE: removeu=true` |
| Controle causal: só não remover quando a releitura diz "não existe", 600 execuções | 0 falhas |
| `main`, 16 processos disputando o órfão, 300 rodadas | 1 rodada com número de vencedores diferente de 1 |

O relato de origem (2 em 200, 1%) é compatível.

**Evidência de 2026-12-01:** o mesmo teste falhou em 2 de 5 rodadas do CI no GitHub (Linux) e em 1 de 250 execuções no macOS, sempre no caso órfão, com mais de um processo vencendo `AdquirirLock`. A causa acima (J1) cobre o sintoma; o critério de repetição com `-race` foi acrescentado abaixo.

### A correção estreita não basta

Reproduzido de forma determinística (gancho entre a leitura e a mutação) na cópia **já com a correção estreita**:

| Janela | Intercalação | Resultado |
|---|---|---|
| J2 | dono vencido chama `Liberar` entre a releitura e o `Remove` da tomada; outro cria | dois donos |
| J3 | `Renovar` lê válido, outro toma, o `Rename` da renovação sobrescreve | dois donos, ambos sem erro |
| J4 | `Liberar` lê o próprio, outro toma, o `Remove` apaga o do outro | um terceiro também obtém |
| J5 | tomador suspenso por mais de `guardaMax`: o guarda é descartado | dois donos (pela leitura do código, o `Stat` + `Remove` do guarda velho tem o mesmo defeito) |
| J6 | lock válido ilegível por erro de E/S (testado com `chmod 000`): é tratado como órfão | lock válido apagado; pela leitura do código, vale para qualquer erro de leitura |
| J7 | mesmo `dono` e PID: a posse antiga `Renovar`/`Liberar` a nova | sem erro |

Raiz comum de J1 a J5: "ler, decidir, mutar" sem exclusão mútua entre os três que mutam o arquivo (`tomar`, `Renovar`, `Liberar`). Um guarda feito de arquivo, com descarte por idade, repete o problema que tenta resolver.

## Correção proposta

**Guarda do sistema operacional** em volta de toda leitura seguida de decisão. O lock com lease continua igual (`<ini>.lock`, JSON, publicado por `Link`); o guarda dura milissegundos.

1. Arquivo `<ini>.lock.guarda` ao lado do lock, **nunca removido** (remover um arquivo travado recria a corrida). Substitui `.tomada`, `tomar` e `guardaMax` (`COD-04`).
2. `guarda_unix.go` (`!windows`): `OpenFile` com `O_NOFOLLOW` e `syscall.Flock(LOCK_EX|LOCK_NB)`; fechar solta.
3. `guarda_windows.go`: `syscall.CreateFile` com modo de compartilhamento `0` e `FILE_FLAG_OPEN_REPARSE_POINT`; `ERROR_SHARING_VIOLATION` (32) significa ocupado; fechar o handle solta.
4. Nos dois, o sistema solta o guarda quando o processo morre: não há descarte por idade. Guarda que não é arquivo regular (link, diretório) é recusado antes de abrir (`SEG-01`).
5. Espera sem bloqueio no kernel: tenta de novo em intervalos curtos até `prazoGuarda` (10 s). Estourou: erro `ErrGuardaOcupada`; em `AdquirirLock` o erro também satisfaz `errors.Is(err, ErrLockOcupado)`; em `Renovar` e `Liberar` **não** satisfaz `ErrLockPerdido` (a posse não foi perdida).
6. `AdquirirLock`, sob o guarda: não existe → cria; válido → `ErrLockOcupado`; vencido, JSON ilegível ou não regular → remove e cria; **erro de E/S → devolve o erro e não remove nada**. Saem o laço de 8 tentativas e o `Sleep` crescente.
7. `Renovar` e `Liberar` leem, conferem e gravam sob o mesmo guarda; erro de E/S é devolvido como está, não como `ErrLockPerdido`.
8. `InfoLock` ganha `posse` (identificador único por aquisição, de `sufixoUnico`); `Renovar` e `Liberar` conferem dono, PID e posse.
9. Costuras só para teste, não exportadas: `var tentarGuarda`, `var ganchoLock func(ponto string)` (pontos `adquirir:leu`, `renovar:leu`, `liberar:leu`, chamados entre a leitura e a mutação) e `var prazoGuarda`.

A API exportada não muda além de `ErrGuardaOcupada` e do campo `Posse`; `laco.go` e `leque.go` não mudam.

**Portabilidade:** protótipo dos itens 1 a 4 e 6 em cópia: 0 falhas em 2000 execuções e em 300 rodadas de 16 processos no macOS; `go vet` com `GOOS=windows` e `GOOS=linux` passou. J6 e J7 continuam no protótipo (itens 6 em parte e 8 não prototipados). **Não verificado:** execução em Linux e em Windows (o CI só roda Linux e o `ci-local.sh` só compila para Windows e Darwin); sistemas de arquivos de rede.

**Convivência de versões:** um binário antigo não respeita o guarda e continua com o defeito. Encerrar coordenadores antes de atualizar; `.tomada` que sobrar é ignorado.

**Reúso pela 126:** `feat-126-03` (presença, `sessao-<papel>`) e `feat-126-06` (um escritor por worktree) dependem deste fix mesclado. Consulta de "quem detém" sem adquirir, batimento e lease curta ficam com a 126; se ela ler o `.lock`, lê pelo `harness`, sob o guarda. Não editar a spec 126 aqui.

## ADR

A ADR-0016 rejeitou `flock` como lock (opção C, portabilidade) e a D-2 diz que o vencido é tomado por `os.Rename`, o que o código nunca fez. A implementação abre uma ADR nova (`adr-<n>-guarda-do-lock-no-kernel.md`; 0036 foi ocupada pela `gh-no-lugar-do-mcp-git`, 0037 livre em 2026-12-01, reconferir no merge) que substitui a D-2: lease em arquivo mantida; guarda curto do sistema, com uma implementação por sistema. Atualizar só a linha D19 de `sdd/spec/decisions.md` e o trecho de `modules.md` se citarem o mecanismo.

## Modelo do módulo

**Enxuto** (`ARQ-11`): `internal/harness` segue dono do lock; entram dois arquivos por sistema, sem pacote, comando ou flag novos. Justificativa: correção de concorrência dentro de um conceito que já tem casa (`DUP-01`).

## Decisões do projeto aplicadas

- ADR-0015: o Go é dono do laço e do lock. ADR-0016: D-1 (lease, `Link` sem sobrescrever), D-3 e D-4 mantidas; D-2 substituída pela ADR nova.
- ADR-0034: a 126 reusa este lock.
- `ARQ-01`: tudo em `internal/`. `ARQ-04`: só biblioteca padrão. `SEG-01`: guarda não segue link. `COD-03`: erros com contexto. `COD-04`: sai o guarda antigo.
- Fluxo "Modo chat: pipeline em subagentes" (ADR-0015) inalterado.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| `flock`, `LockFileEx`, biblioteca de lock | `*.go`, `go.mod` | Nada | Criar em `harness`, ao lado do lock |
| Reivindicação atômica | `internal/bus/store.go` (`Rename`) | Serve para mover um job que existe; não faz "ler vencido e substituir" | Não reusar |
| Publicação atômica | `lock.go` (`criar`, `gravarNovo`, `sufixoUnico`) | `Link` sem sobrescrever | Reusar |
| Gravação atômica | `queue/atomic.go` | Substitui sem exclusão | Não resolve a corrida |
| Código por sistema | `//go:build` em `cmd/forge-sdd` | Padrão de arquivo por sistema | Seguir |
| Conceito de lock | `sdd/spec/decisions.md` D19, `modules.md` | Dono: lock por iniciativa | Manter |

## Dependências novas

Nenhuma (`ARQ-04`, `SEG-07`): só `syscall`. `golang.org/x/sys` continua indireta.

## Rules e IDs da Constituição Aplicáveis

| Rule | IDs |
|---|---|
| `sdd-arquitetura` | `ARQ-01`, `ARQ-04`, `ARQ-11` |
| `sdd-seguranca` | `SEG-01`, `SEG-02`, `SEG-07` |
| `sdd-codigo-e-testes` | `COD-02`, `COD-03`, `COD-04`, `TST-01`, `TST-03` |
| `sdd-reuso-e-duplicacao` | `DUP-01`, `DUP-02` |
| `sdd-fluxo-e-portao` | `FLX-01`, `FLX-02`, `GOV-01` |

## Testes a escrever (`TST-03`)

| Teste | Prova |
|---|---|
| `TestLock_RemocaoSoComGuarda` | J1: com A parado em `adquirir:leu`, B não retorna; ao soltar, A vence e B recebe `ErrLockOcupado` |
| `TestLock_RenovarELiberarNaoAtravessamATomada` | J2, J3 e J4, nos pontos dos ganchos |
| `TestLock_GuardaAntigaContinuaValendo` | J5: guarda em uso com `mtime` antigo não é tomado |
| `TestLock_ErroDeLeituraNaoViraOrfao` | J6 (pula no Windows e como root); arquivo permanece |
| `TestLock_PosseAntigaNaoRenovaNemLibera` | J7 |
| `TestLock_GuardaQueNaoEArquivoRegularERecusada` | link (alvo intocado) e diretório |
| `TestLock_PrazoDaGuardaDevolveErro` | erros do item 5 |
| `TestLock_SemGuardaACorridaReaparece` | controle: com `tentarGuarda` sempre concedendo, o cenário J1 dá **dois** donos; prova que o teste enxerga a corrida |
| `TestLock_GuardaValeEntreProcessos` | processo filho segura o guarda; o pai não adquire até ele soltar |
| `TestLock_ProcessoMortoSoltaAGuarda` | filho morto com o guarda na mão; o pai adquire antes do prazo |
| `TestLock_ProcessosDisputamOrfaoUmSoVence` | 100 rodadas, 8 processos, largada comum; exatamente um vence |

Os testes de processo reexecutam o binário de teste (`os.Args[0]`) e precisam rodar em Windows, macOS e Linux. Os existentes passam sem alteração.

## Repetições

A prova principal são os testes determinísticos e o controle. A repetição é a rede para janelas não imaginadas: `TestLock_ConcorrenciaUmSoVence` **2000 vezes** (cerca de 4 min nesta máquina). Chance de passar com o defeito presente é `(1-p)^2000`: com p = 1,15% (pior rodada medida), 9e-11; com p = 0,5%, menos da metade disso, para máquina mais lenta ou menos carregada, 4,4e-5. Abaixo de p = 0,35% a chance passa de 0,1% e só os testes determinísticos garantem. A disputa entre processos tem taxa baixa demais (1/300) para valer como prova; é complemento.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
# J1 a J5: nenhuma mutação do lock fora do guarda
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
# o teste intermitente, repetido (ver "Repetições")
go test ./internal/harness -run 'TestLock_ConcorrenciaUmSoVence$' -count=2000 -timeout 9m
go test -race ./internal/harness -run 'TestLock_Concorrencia|TestLock_Remocao|TestLock_RenovarELiberar' -count=20
go test -race ./internal/harness -run 'TestLock_ConcorrenciaUmSoVence$' -count=500 -timeout 9m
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

O bloco roda depois da implementação; a estimativa é de 6 a 8 min, perto do limite de 10 min do `--executar-criterios`: em máquina lenta, rodar o bloco direto no shell. No PR do código, registrar o resultado dos testes `TestLock` executados em Windows (ou declarar "não verificado").

## Fora de escopo

API de presença da 126; coordenadores em sistema de arquivos de rede; relógios divergentes entre máquinas; job de Windows no CI (decisão do dono, abaixo).

## Decisões do dono (aprovadas em 2026-12-01: valem as recomendações)

1. **Alcance:** corrigir J1 a J6 com o guarda do sistema (recomendado) ou só J1, em uma condição em `tomar` (resolve o teste intermitente, deixa J2 a J6 abertas para a 126).
2. **ADR nova** substituindo a D-2 da ADR-0016 (recomendado; sem ela o fix contraria a decisão vigente).
3. **J7 (campo `posse`)** neste fix (recomendado, poucas linhas) ou na 126.
4. **Windows:** `CreateFile` exclusivo da biblioteca padrão (recomendado) ou `LockFileEx` via `golang.org/x/sys`.
5. **Verificação em Windows:** rodar `go test ./internal/harness` numa máquina Windows antes do merge do código (recomendado) ou criar job de CI em outro fix.
