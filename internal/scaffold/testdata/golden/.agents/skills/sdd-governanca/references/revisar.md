# Comando: revisar

**Uso:** `/revisar [task]`.

1. **Camada A:** rode os critérios de aceitação da spec e `forge gate` (checks `P-xx`).
2. **Camada B:** audite `S-01` a `S-07` conforme `SKILL.md`, sobre o diff da task.
3. **Parecer:** rode `forge lessons padroes`, produza o JSON do contrato em `references/veredito.md` (reusando o slug da classe em `padrao`) e registre (abaixo). Devolva ao Líder para o painel humano.
4. **Telemetria:** `forge session record --feature "<feature ativa>" --tokens-input <N> --tokens-output <N> --outcome approved|rejected --criterio-atendido=true|false --files-touched <lista>`. Nunca passe zeros: se não souber os tokens, omita as flags (o CLI vai estimar).

## Registro do parecer

Quem registra é o Reviewer, com o commit que revisou (`--head` com o SHA completo do HEAD, sem mudança sem commit):

- Task da fila: `forge queue review <task-id> --head <sha> --verdict-file <arquivo>`. Sem `--head`, a barreira de PR não vê o registro.
- Fora da fila (spec ou entrega avulsa): `forge queue review <alvo> --fora-da-fila --ponto spec|entrega --head <sha> --verdict-file <arquivo>`. O que vai à construção entra na fila.

O registro vale só para esse commit: não o commite antes do `gh pr ready` ou do merge e grave-o na cópia de trabalho em que o hook roda. Uma `violacao` do mesmo HEAD só sai com commit novo. Achado com `padrao` já visto em outra feature vira lição no próprio registro (`lição gravada: ...`): não repita com `forge lessons add`. Assinatura em 3 features: o Go preenche `candidate_skill` e, no fim da onda e no `forge archive`, propõe a skill (`skill proposta: ...`). No relatório, só liste as propostas pendentes (`forge skills list`); aprovar é do dono.

**Aceite humano não se registra como parecer.** Para aceitar uma `duvida` ou dispensar a revisão, o dono marca pronto e mescla fora da sessão do agente (interface do GitHub ou terminal próprio), onde o hook não roda. O agente não grava `conforme` em nome do dono nem converte `duvida` aceita em `conforme` sem nova revisão. Em spec e fix, o merge é do dono.

Não modifique código de produção: apenas audite e reporte.
