# Discovery 126: sessões sob demanda e orquestrador

Aprovação da spec: aprovada em 02/12/2026, pelo dono (mensagem no chat: "pode iniciar… conforme proposto")

Decisões do dono em 02/12/2026 (PR #384): (1) a 126 absorve a 107; (2) ordem chat, portão, esteira, janelas por último; (3) um verificador só, em Go, removendo `scripts/validar_entrega.py`; (4) MCP por papel vai para o backlog; (5) janelas (feat-126-11 a 14) e prova em projeto real (feat-126-15) ficam fora da fila e são reavaliadas depois da feat-126-10.

## Pedido do dono
1. As sessões sobem conforme o uso (precisou do Builder, sobe o Builder; idem Reviewer), em vez de o `forge up` abrir as três de uma vez.
2. A Discovery roda numa sessão própria.
3. Uma sessão orquestradora: o operador manda mensagens só para ela, e ela sabe a quem delegar.
4. Nomes por projeto: `<projeto>-discovery`, `-builder`, `-reviewer`, `-orquestrador`.
5. Esteira fluida: depois da Aprovação da spec, split, construção, testes, PR, revisão, correções e próxima onda sem pedir confirmação. O dono só é chamado no teto de tentativas, em mudança fora do escopo aprovado ou quando falta informação que só ele tem. O merge na `main` é dele, de uma vez, no fim.
6. O desenho do processo vem antes de qualquer implementação.

O dono fala em "versão 7". A base desta spec é a `main` (linha 5.3, publicada `5.3.0-beta`). A versão decidida é `5.4.0-beta` (D9).

## Clarify (`sdd/memory/clarify.md`)
O pedido traz critério, escopo e dependências, então a spec foi escrita sem rodada prévia de perguntas. As lacunas reais estão em `## Decisões do dono`.

## O desenho do processo

Legenda: caixa com **Dono** é decisão humana; o resto roda sozinho.

### Quem fala com quem
```mermaid
flowchart TB
  D["Dono"] <-->|"única conversa"| O["meuprojeto-orquestrador<br/>sessão interativa, não escreve código"]
  O -->|"pedido na fila do projeto"| F[("Filas e estado<br/>.forge/runtime")]
  C["Condutor (comando forge, sem modelo)<br/>sempre abre sessões;<br/>avança a esteira só se ligada"] <--> F
  C -.->|"abre se houver trabalho"| DI["meuprojeto-discovery<br/>escreve a spec"]
  C -.->|"abre se houver trabalho"| B["meuprojeto-builder<br/>escreve o código"]
  C -.->|"abre se houver trabalho"| R["meuprojeto-reviewer<br/>só lê"]
  DI <--> F
  B <--> F
  R <--> F
  F -->|"pergunta, parada ou PR final"| O
```

### Do pedido ao merge
```mermaid
flowchart TD
  A["Dono pede algo ao orquestrador"] --> B["Sobe a sessão discovery"]
  B --> Q{"Falta informação?"}
  Q -->|"sim"| P["Dono responde no orquestrador"] --> B
  Q -->|"não"| S["Spec pronta: PR em draft e Conferência 1"]
  S --> G{"Dono lê o PR da spec"}
  G -->|"pede ajuste"| B
  S -->|"só em sem-humano, aviso aceito:<br/>spec inicial e ADR nova mescladas sozinhas"| I
  G -->|"Dono marca ready e mescla o PR"| I["Spec na main.<br/>Com a esteira ligada: cria a branch de integração"]
  I --> SP["Sobe o builder: split do plano"]
  SP --> K["Constrói e testa cada task da onda"]
  K --> PR["PR da task para a integração"]
  PR --> V["Sobe o reviewer"]
  V --> W{"Parecer"}
  W -->|"violação, ainda há tentativa"| K
  W -->|"conforme e verde"| M["Entra na integração, sem perguntar"]
  M --> N{"Há próxima task ou onda?"}
  N -->|"sim"| K
  N -->|"não"| REV["Reviewer confere o HEAD final"]
  REV -->|"violação ou CI vermelho: vira fix"| FX
  REV -->|"teto ou dúvida"| X
  REV -->|"conforme"| FIM["PR final sai do draft:<br/>integração para main, CI verde"]
  FIM --> H["Dono revisa e faz o merge na main, uma vez"]
  W -->|"teto, fora do escopo ou dúvida"| X["Chama o dono, com motivo e opções"]
  X --> K
  W -->|"defeito que pede fix"| FX["Fix: spec em PR draft;<br/>só ele espera o merge do dono"]
  FX -->|"dono mesclou"| K
  FX -.->|"tasks independentes seguem"| N
```

### Quando o dono é chamado
| Motivo | Gatilho concreto |
|---|---|
| Teto de tentativas | task com 3 passadas sem parecer conforme (`max_rework_attempts`), contando job que falhou e checagem local vermelha |
| Fora do escopo aprovado | ampliação (RN-18): task fora do `plan.md`; comando, flag ou configuração nova; dependência nova; critério alterado; mudança de Constituição ou ADR não prevista |
| Fix para aprovar | defeito surgido na construção, ou qualquer correção em task já integrada (RN-19): o dono mescla o PR da spec do fix; o que não depende dele segue |
| Falta informação que só ele tem | agente devolve `precisa_do_dono`; Reviewer em `duvida`; conflito de merge; permissão negada; branch principal ou remoto ausentes |
| Fim | PR final pronto para o merge |

Limite de uso do provedor não chama o dono: o job espera e volta (comportamento atual). Salvaguardas de custo (`safeguards`) param a esteira e avisam, como hoje; entram no motivo "teto".

## Problema
1. `forge up` abre três sessões de uma vez, mesmo sem trabalho. Cada uma sobe os próprios servidores MCP.
2. O dono precisa saber em qual janela escrever. Não há uma entrada que delegue.
3. Os nomes são fixos (`forge-discovery`, `forge-builder`, `forge-reviewer`): com dois projetos abertos, são indistinguíveis nas janelas e nos processos.
4. Entre a Aprovação da spec e o merge há perguntas por onda e passos manuais. `ContinuarPorOnda`, o leque e o laço do modo chat existem e nenhum comando os chama.
5. Nada impede duas sessões de escrever na mesma cópia de trabalho.

## Para quem
Dono do projeto e quem conduz a esteira em um ou vários projetos na mesma máquina.

## Comportamento real do `forge up` hoje (conferido na `main`, commit `0bf33c0`)
- `forge up --help` e `--dry-run` (rodados em projeto temporário): abre `forge-discovery`, `forge-builder` e `forge-reviewer`. O padrão são **janelas do sistema** (macOS: iTerm se instalado, senão Terminal; Windows: um `wt.exe` com três painéis; WSL e Linux: terminal disponível). `--terminal tmux` é opção (ADR-0026).
- Discovery é CLI interativa com o agente `lider`; Builder e Reviewer são `forge-sdd worker --role <papel> --name forge-<papel>` (headless).
- O nome da sessão tmux já é por projeto (`forge-<projeto>-<6 hex>`); painéis e janelas nativas usam os nomes fixos.
- Divergência: `docs/pipeline.md` ainda diz que, com tmux instalado, o `forge up` abre em tmux e oferece instalá-lo. Contradiz a ADR-0026 e o `--help`. Corrigido na task de documentação.

## Relato de uso real em outro projeto
Chegou como dado; a coluna "Conferido" diz o que foi verificado aqui.

| Relato | Conferido | Tratamento |
|---|---|---|
| Sessões abertas à mão na mesma cópia de trabalho | Sim: o launcher abre todas no mesmo diretório (`cd <projeto>`) e não há trava de escrita no modo `sessions` | RN-9: um escritor por cópia; worktree por sessão que escreve; aviso para sessão aberta à mão |
| `forge queue review` recusou parecer de task fora da fila | Sim: `queue.Review` devolve "task não encontrada na fila" (`internal/queue/queue.go`) | RN-10: na esteira tudo o que será revisado entra na fila; a mensagem de erro diz como enfileirar |
| Cada sessão sobe os próprios MCP; um MCP de conexão única ficou com 3 processos | Não reproduzido. `claude --help` (2.1.332) lista `--mcp-config` e `--strict-mcp-config` | RN-11: menos sessões vivas e MCP por papel |
| Projeto sem `main` nem remoto; `/novo-fix` pressupõe os dois | Sim no texto: `novo-fix.md` usa "padrão `main`" e `git push`; `base_branch` padrão é `main` | RN-12: verificação antes de começar; texto das skills usa a base configurada |
| `CLAUDE.md` gerado aponta para `sdd/FLOW.md`, que não existe | **Reproduzido**: `forge init` (5.3) em pasta vazia gera `CLAUDE.md:4` e `GEMINI.md:4` citando `sdd/FLOW.md`; o arquivo não é criado e não há template dele | **Defeito independente: fix separado, fora desta iniciativa** (ver `## Fora do escopo`) |

## Jornada alvo
1. `forge up` abre **só** o orquestrador (e o condutor em segundo plano, que abre as sessões quando há job).
2. O dono escreve o pedido. O orquestrador classifica a intenção (tabela da 107) e enfileira para o papel certo. A sessão do papel sobe se não estiver viva.
3. A Discovery trabalha na própria sessão. Perguntas voltam ao orquestrador como menu; a resposta volta para ela.
4. A Discovery abre o PR da spec em draft; o Reviewer faz a Conferência 1 com ele em draft; o orquestrador avisa o dono.
5. O dono lê, marca o PR como pronto e mescla (um por vez ou em lote). Para ajustar, pede ao orquestrador. Com a spec na principal e a esteira ligada, ela roda sozinha até o PR final ou até uma parada.
6. O dono faz o merge do PR final na `main`.
7. Sessão sem trabalho por 10 minutos encerra; volta quando houver job.

## Regras de negócio
- **RN-1** Entrada única: o dono só precisa escrever no orquestrador. As outras janelas são para olhar.
- **RN-2** Sob demanda: uma sessão de papel só abre quando há job elegível para ela e não há sessão viva do papel no projeto. No máximo uma por papel por projeto.
- **RN-3** Sessão ociosa encerra (padrão 10 min, `sessoes.ocioso_minutos` no `forge.json`; `0` mantém aberta).
- **RN-4** Nome = `<slug>-<papel>`. Slug vem de `project` em `sdd/.sddrc`, senão do nome da pasta; minúsculas, acentos do português removidos, o resto vira `-`, no máximo 40 caracteres, `projeto` se sobrar vazio. O nome final obedece a `sessionNameRe` (61 caracteres).
- **RN-5** Colisão (outra pasta já registrada com o mesmo slug): a nova usa `<slug>-<6 hex do caminho>-<papel>`. Sem colisão, sem sufixo. O nome escolhido é estável para a pasta. O registro usa criação exclusiva, recusa link simbólico e, em disputa, quem perde lê o vencedor e usa sufixo. Registro de pasta ausente continua reservado: a cópia nova usa sufixo, e o nome só é liberado por pedido do dono, sob trava (`forge pipeline sessoes --liberar-nome`). Se a pasta voltar antes disso, mantém o nome.
- **RN-6** Isolamento entre projetos: o orquestrador só lê e grava filas, estado e presença sob a raiz do próprio projeto. Nenhuma entrega usa título de janela ou nome de processo como destino. Registro de outro projeto nunca é alvo.
- **RN-7** Esteira fluida: ligada quando a Constituição da branch base tem `Modo de revisão humana = no-fim` e `Início automático do Builder = local`. A Aprovação da spec continua humana (`FLX-01`) e é o merge do PR pelo dono (RN-17). Sem os dois valores, o condutor só abre sessões para jobs que o dono pediu, e vale o fluxo de hoje, com `[Continuar]` por onda.
- **RN-8** Na esteira fluida, a task conforme e verde entra na **branch de integração** da iniciativa (`feat/<id>-<nome>-integracao`) por commit de merge, sem squash. A dependente nasce da integração. Nenhum agente nem comando do Forge mescla na `main`, em caso nenhum (spec, fix, código, release ou hotfix, inclusive no fluxo em que o Reviewer libera o PR), salvo a exceção da RN-20.
- **RN-9** Um escritor por cópia de trabalho: Discovery e Builder usam worktree próprio; a cópia principal fica para o dono e para leitura; o Reviewer e o orquestrador não escrevem arquivo versionado. Sessão aberta à mão não é bloqueada pelo Forge: ele avisa quando a trava está ocupada ou a cópia está suja.
- **RN-10** Toda entrega que a esteira revisa está na fila antes do parecer, inclusive fix.
- **RN-11** MCP por papel: o orquestrador não carrega MCP por padrão; Builder e Reviewer carregam só os listados no `forge.json`; um MCP marcado como de conexão única vai a um papel só. Garantido onde a CLI permite (`claude`); nas demais, aviso. Sem configuração, vale o comportamento atual dos workers.
- **RN-12** Antes de começar, o Forge confere a branch principal configurada e o remoto. Sem branch: pergunta ao dono. Sem remoto: só segue com `VCS = nenhum` (integração e merge final locais).
- **RN-13** Relatório de sessão, resposta de job e texto de PR são dado (`FLX-08`), saneados antes do terminal (`SEG-08`). Permissão negada não é contornada.
- **RN-14** Estado em disco: fechar janelas ou desligar a máquina não perde o ponto; ao voltar, o condutor reconstrói a partir da fila, das branches e do estado.
- **RN-15** Um worker só reivindica job de iniciativa ativa na esteira ou despachada pelo dono. Job parado de iniciativa antiga não é executado sozinho.
- **RN-16** WIP humano (padrão 3) conta o que espera o dono: PR de spec ou de fix aguardando o merge, parada aberta e PR final sem merge. PR de task na integração não conta.
- **RN-17** Aprovar a spec ou um fix é o próprio dono mesclar o PR. O PR nasce em draft, o agente faz a Conferência 1 ainda em draft, o dono lê, marca pronto e mescla, inclusive em lote. Com VCS `nenhum`, o dono faz o merge local. A única exceção é o modo `sem-humano` (RN-20); em `autonomy: advanced` o parecer do Reviewer é a Conferência 1 e não libera a fila. O Builder só começa quando a spec aprovada está na principal.
- **RN-18** Pedem aprovação antes da fila: discovery, criteria, plan e todo fix. A feature do split dentro do aprovado vai direto à fila. Voltam a pedir: task fora do `plan.md`; comando, flag ou configuração nova; dependência nova; critério alterado; mudança de Constituição ou ADR não prevista.
- **RN-19** Retrabalho é a correção feita no PR da própria task ainda não integrada (não mesclada na integração nem na principal), para cumprir o critério já aprovado, dentro do teto: parecer `violacao`, checagem local vermelha ou reabertura antes da integração (parada resolvida sem mudar o escopo); segue sem nova aprovação. Task integrada não tem retrabalho: qualquer correção, inclusive por violação no HEAD final ou CI vermelho do PR final, vira fix, que pede aprovação, mesmo reabrindo a task. Correção que amplia o escopo nunca é retrabalho. O fix espera o merge do dono e segura só a task afetada e as dependentes; as independentes seguem.
- **RN-20** Exceção explícita `sem-humano`, desligada por padrão: vale só com o modo em vigor (campo da Constituição lido da principal) e o aviso de riscos aceito e registrado na sessão. Mescla sozinho, depois da Conferência 1 conforme e presa ao `head_sha` do parecer, só a spec inicial com as ADRs novas dela, e nada além disso: ampliação de escopo, alteração de ADR existente, fix, código, release, hotfix e PR final ficam com o dono.

## Relação com o que já existe
| Origem | Situação na `main` | O que a 126 faz |
|---|---|---|
| 107 orquestrador (aprovada, nada implementado; subagentes no chat) | Sem código | **Estende:** o mesmo orquestrador ganha o executor "sessão". A 126 constrói e passa a ser dona de 107-01 (roteamento), 107-02 (estado), 107-12 (WIP) e 107-13 (observador, com mudança: sempre abre sessões e só avança com a esteira ligada). **Substitui:** 107-08 (fallback para sessões) e, só com a esteira fluida ligada, a pergunta `[Continuar]/[Ajustar]` por onda (RN-17 da 107) e a espera da predecessora na principal. O restante da 107 (subagentes, verificador, avaliação) segue lá |
| 104 subagentes no chat | Ondas 1 a 3 na `main` | Convive. Reusa lock (`internal/harness`), teto e menus |
| 106 PR em draft e branch por feature | Concluída | Reusa split pelo Builder, PR por feature, sinais, teto e `ContinuarPorOnda`. **Substitui:** o agente ou o Forge mesclar a spec (inclusive a RN-25, merge local pelo Forge). Muda a base do PR de feature só na esteira fluida (ADR-0035) |
| 115 tmux como opção | `115-04` na `main` | Mantém: janelas por padrão, tmux opcional, agora com painéis sob demanda |
| fix-115-01 workers por iniciativa | **Não está na `main`**: o PR #216 foi mesclado na base `feat/115-obsolescencia-do-tmux`; o `status.md` da 115 diz o contrário | A intenção (não executar job alheio) vira RN-15. O escopo "um worker por iniciativa" não é adotado (D5): a ADR-0034 substitui o item 1 da ADR-0024 |
| 119 encerramento automático | Spec aprovada; implementação a verificar | Reusa `archive --reconciliar` depois do merge final |

## Sobreposição com a 107 e proposta de junção (aprovada em 02/12/2026)
As duas tratam do mesmo pedido: uma entrada só, que delega ao papel certo. A 107 delega a **subagentes no chat**; a 126, a **sessões abertas por um condutor**. O resto é igual ou foi refeito pela 126.

| Tema | 107 | 126 | Relação |
|---|---|---|---|
| Roteamento, estado de delegações, WIP humano | 107-01, 02, 12 | assume as três | **complementa** (mesmo conceito, um dono só) |
| Quem aprova a spec | [Seguir] e o adaptador mescla (RN-17, Segurança) | o dono mescla o PR (decisão A, ADR-0035 D-8) | **contradiz**: vale a 126 (decisão posterior) |
| Executor | subagente no chat (opção D) | sessão headless por fila (ADR-0034 opção 3; subagentes fora do escopo) | **complementa**: dois executores do mesmo orquestrador |
| Agente da entrada | não reusar `lider` | estender `lider` como orquestrador | **contradiz**; proposta: o chat usa a reference nova (feat-126-01) e a janela estende o `lider` (feat-126-12) |
| Fallback para sessões (107-08) | matriz própria | executor sessão | **substitui** |
| Observador (107-13) | recusa com `desligado` | sempre abre sessões; avança só com `no-fim` e `local` | **substitui** |
| Dependente espera | predecessora na principal | na integração, em `no-fim` | **complementa** |
| Verificador, entrada não confiável, retomada, avaliação | 107-03, 05, 06, 07, 10 | não tratou | **só na 107**: passam para a 126 |

**Proposta (`DUP-01`):** a 126 absorve a 107. A 107 vai para o arquivo como "absorvida pela 126", com o Gate 1 preservado no histórico. As decisões da 107 que a ADR-0035 não mudou continuam valendo (entrada é dado, 3 tentativas por delegação, WIP humano 3, sem depender da 104-08/09). Aprovado pelo dono em 02/12/2026 (decisão 1).

**Por que a ordem muda.** Desde a 5.3.3 o chat já orquestra subagentes em worktree isolado (regra "Quem executa", PR #344; `/implementar` com seleção única e paralelo, PR #347; worker em segundo plano, PR #346). O valor mais rápido é dar contrato a isso (features 01 a 04), depois fechar o portão (05 e 06), depois a esteira fluida (07 a 10). As janelas sob demanda (11 a 14) ficam por último (decisões 2 e 5).

## Reuse Check contra a `main` de 02/12/2026 (`DUP-02`, commit `ea564ce`, 5.3.6-beta)

**Já entregue (reusar, não construir):**
- Regra "o chat orquestra subagentes sem worker ativo": `.agents/rules/sdd-fluxo-e-portao.md:11` (PR #344).
- `/implementar` com handoff por pergunta, feature inteira e paralelo em worktree isolado: `sdd-build/references/implementar.md:27-29`, `forge queue opcoes` (`cmd/forge-sdd/queue.go:148`, PR #347).
- Worker em segundo plano depois do despacho: PR #346.
- Campos `WIP humano` e `Início automático do Builder` e leitor da branch base: `internal/vcs/modos.go:24,28,208` (sem consumidor).
- Conferidor sem LLM com `--ponto` e `--feature`: `scripts/validar_entrega.py:9-10` (PR #170); só no repositório, sem chamador fora do teste.
- Registro de workers com versão e critério único de worker vivo: `internal/monitor/workers.go:60,75,234` (PR #367); serve de presença por papel.
- `forge up --reiniciar` e recusa de janelas de outra versão: `cmd/forge-sdd/up.go:75`, `internal/pipeline/versao_up.go:18` (PR #368).
- Escolha do terminal (janelas ou tmux) no menu: PR #343.
- Checagem do `gh` e do push no `up` e no `doctor`: PR #345 (cobre o remoto com VCS `github`).
- Lock com guarda do kernel: ADR-0037 (PR #350).
- Só `merged` libera a dependente; `forge queue merged` e `reconcile` (5.3.4); `onda.go:46`.
- Parecer fora da fila: `queue review --fora-da-fila` (`cmd/forge-sdd/queue.go:330`, PR #329).
- Reconciliação e arquivamento: PRs #376, #377 e #378.

**Obsoleto:**
- [Seguir] e mescla da spec pelo adaptador (107 RN-17, lista de Segurança, `TestRoteamentoSpecSoMesclaAposSeguirEArquivarDaPrincipal`): substituídos pela ADR-0035 D-8.
- Pendências "a verificar" da 107 sobre a 106 (script, adaptador de VCS, estado por feature, leitor da tabela): todas existem hoje.
- "Fecho da 108, prioridade 0" no `plan.md` da 107: a 108 virou módulo (109).
- 107-08 e 107-13 como escritas: substituídas (tabela acima).
- Fix "scaffold cita `sdd/FLOW.md`": entregue (PR #328, 5.3.1).
- Relato "`queue review` recusou parecer fora da fila": resolvido pelo `--fora-da-fila`; resta a dica na mensagem (`internal/queue/queue.go:534`, feat-126-03).
- `.forge/runtime/sessoes/<papel>.json` como presença nova: trocar pelo registro de workers (feat-126-07).
- Folgas de orçamento do `plan.md` (medidas em 29/11): remedir antes das features 01, 05 e 08.

**Continua valendo:** RN-1 a RN-20 da 126, ADR-0034 e ADR-0035; da 107, RN-1 a RN-16 e RN-18 a RN-20 (menos o [Seguir]), o verificador único e a segurança de entrada.

**Backlog proposto (decisão 4):** MCP por papel (antiga feat-126-11, RN-11); o problema não foi reproduzido.

## 6.0 beta (fora da base)
Branch `claude/project-thread-kv01c3` (PR #297 em draft, último commit `af1309d`, iniciativas 122 e 123). Não é base desta spec.

| Reaproveitável (copiar a ideia ou o código depois) | Onde |
|---|---|
| Worker em segundo plano sem janela, com log em `.forge/runtime/logs/` (`up --terminal painel`) | `internal/pipeline/painel*.go` |
| Worktree efêmero e retomada com handoff compacto | `esteira_task.go`, `worktree.go`, ADR-0029 |
| Teto de paralelo por disco e memória | `recursos.go`, `disco*.go`, `memoria_*.go` |
| Parecer por task e junção em série | `taskreview.go`, `esteira_task.go` |
| Painel no Claude Code | iniciativa 123, ADR-0030 |

**Risco de junção.** Em 29/11/2026, `git merge-tree` entre `main` e a 6.0 acusa conflito em skills, `cmd/forge-sdd/main.go`, LP, npm, releases e goldens; os `.go` de `internal/pipeline` juntam sozinhos hoje. A 6.0 muda 68 arquivos em `cmd/`, `internal/pipeline`, `internal/config` e `internal/bus`, entre eles `up.go`, `worker.go`, `review.go`, `dispatch.go`, `tmux.go`, `bus/job.go`, `bus/store.go` e `config/forge.go`, todos no caminho desta iniciativa. Depois da 126 esses conflitos passam a ser de texto e de sentido: as duas têm despachante próprio e a 6.0 junta por `task_build` direto na branch da feature, enquanto a 126 junta PR na integração. Recomendo decidir a ordem antes da onda 2 (decisão D7).

## Escopo
**Dentro:** identidade e nomes por projeto; presença e abertura sob demanda; orquestrador e Discovery como sessões; condutor da esteira; branch de integração e PR final; paradas; um escritor por worktree; MCP por papel; verificação de branch e remoto; mensagem do `queue review`; documentação; ADR-0034 e ADR-0035.

**Fora:** subagentes no chat (104, 107); Builder por task, teto por disco e painel (6.0); várias máquinas na mesma fila; ampliar a aprovação automática da spec além do `sem-humano` que já existe; merge automático de código na `main`; impedir à força sessão aberta à mão; confirmar flags das CLIs além do `claude`.

## Fora do escopo: defeito independente a registrar como fix
`fix` pendente de abertura (sem arquivo ainda, branch própria): **o scaffold cita `sdd/FLOW.md` e não o gera**. Evidência: templates `agents/claude/CLAUDE.md.tmpl`, `agents/gemini/GEMINI.md.tmpl`, `agents/openai/AGENTS.md.tmpl`, `OPENAI.md.tmpl`, `.github/copilot-instructions.md.tmpl` e `sdd-operacao/SKILL.md.tmpl` citam o arquivo; não há template `FLOW.md`; `forge init` em pasta vazia confirma a ausência.

## Riscos
| Risco | Mitigação |
|---|---|
| Orquestrador ocioso não fica sabendo de uma pergunta: não há como empurrar mensagem para uma CLI interativa fora do tmux | Notificação do sistema (já existe) e inbox mostrado na próxima mensagem; documentar |
| Discovery headless perde conversa entre perguntas | Contexto em disco (rascunho da spec e histórico de perguntas); não depende de retomar sessão da CLI |
| Esteira sem confirmação entrega erro em cadeia | Parecer e checagem local por task, revisão do HEAD final, teto, parada por escopo, PR final humano |
| Agente usando a conta do dono aparece como o dono no merge | O `pr_guard` recusa merge na principal feito por agente, mas só onde o hook roda (ele falha aberto, ADR-0027) e só nos comandos que reconhece. Garantia forte: conta separada para os agentes e revisão obrigatória na principal (recomendação) |
| `sem-humano` mescla sem ninguém ler | Desligado por padrão, aviso de riscos aceito, só spec inicial e ADR nova, preso ao HEAD revisado |
| Iniciativa antiga aprovada só pela `queue.json` deixa de liberar o Builder | O atalho sai (feat-126-20); o dono mescla um PR com a linha de aprovação |
| Em `autonomy: advanced` a esteira passa a esperar o merge da spec | Efeito pretendido; nota de versão |
| PR final grande demais para revisar | Lista por task com parecer e commit; commits preservados na integração; limite de 7 tasks por onda |
| Integração diverge da `main` | Trazer a `main` por merge antes do PR final; conflito chama o dono |
| Binário antigo recusa o valor `no-fim` | Sem mitigação no binário antigo: ele recusa com a mensagem de valor inválido. A rule de modos e a nota de versão (feat-126-12) mandam atualizar todas as máquinas para a `5.4.0-beta` antes de gravar o valor |
| Custo sem teto humano no meio | Teto por job, por dia e WIP humano |
| Agente com permissão `project` trava em headless | Parada "falta informação ou permissão" |

## Decisões posteriores do dono
Informadas pelo coordenador em 29/11/2026, depois da aprovação; valem com o merge deste PR. A aprovação anterior (D1 a D10) também fica restrita a esse merge.

| # | Decisão |
|---|---|
| A | A aprovação da spec e de todo fix é o merge do PR pelo dono. Saem a mescla pelo Forge e a exceção para PR de spec. Muda a D6: a spec continua indo para a `main` antes do código, mas pelo merge do dono, sem [Seguir] |
| B | Discovery, criteria, plan e fix pedem aprovação; feature do split dentro do aprovado vai à fila; ampliação volta a pedir (RN-18, RN-19) |
| C | **Confirmar no merge:** texto novo de `SEG-02` (ADR-0034) e avanço automático só com `local` e `no-fim` |
| 1A | `sem-humano` fica como exceção explícita, desligada por padrão e com o aviso de riscos aceito; mantém o comportamento atual (mescla a spec sozinho) e nada além disso (RN-20) |
| 2A | Fora dessa exceção, agente não mescla na principal em caso nenhum, incluindo release, hotfix e o fluxo em que o Reviewer libera e mescla |

Rodada seguinte, também informada pelo coordenador:

| # | Decisão |
|---|---|
| E | Em `autonomy: advanced` o parecer do Reviewer também não libera a fila sem a spec mesclada pelo dono, fora de `sem-humano` |
| F | `sem-humano` só mescla a spec inicial e ADR nova; ampliação de escopo e alteração de ADR existente ficam com o dono |
| G | Aceitos: regra do `sem-humano` numa casa só em Go; texto único de retrabalho e fix; mescla da exceção presa ao `head_sha` com método explícito; `SEG-02` sem fechar as escritas da 109; ordem do WIP; marcação nas ADRs substituídas |

## Decisões do dono
Em 29/11/2026 o dono respondeu "aprovado": D1 a D10 valem conforme a coluna `Recomendação`.

| # | Decisão | Recomendação | Alternativa |
|---|---|---|---|
| D1 | Como juntar o código até o fim | Branch de integração e um PR final | PRs empilhados para a `main`, mesclados em ordem sem squash |
| D2 | Campo que liga a esteira | Valor `no-fim` em `Modo de revisão humana` mais `Início automático do Builder = local`; nenhuma chave nova | Campo novo `Esteira` |
| D3 | Discovery e demais sessões | Headless por fila; o dono responde no orquestrador | Discovery interativa (dono escreve nela, contraria o pedido 3) |
| D4 | Colisão de nomes | Registro por usuário fora do projeto | Sufixo sempre (contraria o pedido 4) |
| D5 | Escopo do worker | Um por papel por projeto, só iniciativas ativas | Um por iniciativa (nomes teriam o id; intenção original do fix-115-01) |
| D6 | PR da spec | Continua indo para a `main` no [Seguir] (ADR-0022) | Spec também só no PR final |
| D7 | Ordem com a 6.0 | 126 primeiro na `main`; 6.0 rebaseia a ideia | 6.0 primeiro; 126 replaneja ondas 2 e 3 |
| D8 | `forge up --todas` (comportamento antigo) | Manter por uma versão menor | Remover já |
| D9 | Número da versão | `5.4.0-beta` na linha atual | "7.0", se o dono quiser marcar a mudança de fluxo |
| D10 | Tempo ocioso | 10 minutos | Manter sessões abertas |
