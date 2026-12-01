# ADR-0037: Guarda do Lock no Kernel

- **Data:** 2026-12-01
- **Status:** `aceito` (decisões do dono de 2026-12-01 no fix-104-18; vale com o merge do PR da feat-104-18a pelo dono)
- **Regras afetadas (IDs da constitution):** `Nenhuma` (nenhum ID criado, alterado ou removido; aplica `ARQ-04`, `SEG-01`, `COD-04` e `GOV-01`)
- **Autor / Responsável:** Builder (feat-104-18a), dono do projeto

## Relação com ADRs vigentes
- **ADR-0016: substitui a D-2.** A D-1 (lease em arquivo, publicação por `Link` sem sobrescrever), a D-3 e a D-4 continuam valendo.
- **ADR-0015: convive.** O Go continua dono do laço e do lock.
- **ADR-0034: convive.** A 126 reusa este lock; consulta sem adquirir, batimento e lease curta ficam com ela.

## Contexto
A D-2 da ADR-0016 dizia que o lock vencido era tomado por `os.Rename`, o que o código nunca fez: a tomada usava `tomar` com um guarda de arquivo `.tomada` descartado por idade (`guardaMax`). `TestLock_ConcorrenciaUmSoVence` falhava de forma intermitente (1,5% em 6000 execuções no macOS; 2 de 5 rodadas do CI em Linux) porque `tomar` apagava o lock que um terceiro acabava de publicar (J1). `Renovar`, `Liberar` e o próprio guarda tinham a mesma janela "ler, decidir, mutar" (J2 a J5); um erro de E/S era tratado como lock órfão (J6); e a mesma combinação de dono e PID renovava ou liberava a aquisição seguinte (J7). Um guarda feito de arquivo, com descarte por idade, repete o problema que tenta resolver. A opção C da ADR-0016 (`flock` como lock) foi rejeitada por portabilidade ao Windows.

## Opções Consideradas
1. **A. Condição a mais em `tomar`** (não remover quando a releitura diz "não existe"): resolve J1 e deixa J2 a J7 abertas.
2. **B. Guarda curto do sistema operacional** em volta de toda leitura seguida de mutação, com uma implementação por sistema, mantendo a lease em arquivo.
3. **C. `LockFileEx` via `golang.org/x/sys`** no Windows: dependência direta nova (`ARQ-04`, `SEG-07`).

## Decisão
Opção B.
- **D-1** O guarda é o arquivo `<ini>.lock.guarda`, ao lado do lock, **nunca removido** (apagar um arquivo travado deixaria outro processo travar uma cópia nova).
- **D-2** Unix (`guarda_unix.go`, `//go:build !windows`): `OpenFile` com `O_NOFOLLOW` e `syscall.Flock(LOCK_EX|LOCK_NB)`. Windows (`guarda_windows.go`): `syscall.CreateFile` com compartilhamento `0` e `FILE_FLAG_OPEN_REPARSE_POINT`; `ERROR_SHARING_VIOLATION` (32) é "ocupado". Fechar solta; o sistema solta sozinho quando o processo morre, então não há descarte por idade. Só biblioteca padrão.
- **D-3** Guarda que não é arquivo regular (link, diretório) é recusado antes de abrir e conferido de novo depois (`SEG-01`).
- **D-4** O guarda é pedido sem bloquear no kernel, em novas tentativas curtas, até `prazoGuarda` (10 s); estourado, `ErrGuardaOcupada`. Em `AdquirirLock` o erro também satisfaz `ErrLockOcupado`; em `Renovar` e `Liberar` não satisfaz `ErrLockPerdido`.
- **D-5** Sob o guarda, `AdquirirLock`: não existe, cria; válido, `ErrLockOcupado`; vencido, JSON ilegível ou não regular, remove e cria; erro de E/S, devolve o erro e não remove nada. `Renovar` e `Liberar` leem, conferem dono, PID e `posse` e gravam sob o mesmo guarda; erro de E/S volta como está.
- **D-6** `InfoLock` ganha `posse`, único por aquisição. Saem `tomar`, `.tomada`, `guardaMax`, o laço de 8 tentativas e o `Sleep` (`COD-04`).

## Consequências
- **Positivas:** um dono por vez também com lock órfão, entre goroutines e entre processos; um erro de leitura não apaga lock válido; a 126 pode reusar o lock para presença e "um escritor por worktree".
- **Negativas / Trade-offs:** um binário antigo não respeita o guarda; encerrar coordenadores antes de atualizar (um `.tomada` que sobrar é ignorado). Um arquivo `<ini>.lock.guarda` vazio fica para sempre no diretório de locks.
- **Ações de acompanhamento:** não verificado: execução em Windows (o CI só roda Linux) e sistemas de arquivos de rede, onde `flock` pode não valer entre máquinas.
