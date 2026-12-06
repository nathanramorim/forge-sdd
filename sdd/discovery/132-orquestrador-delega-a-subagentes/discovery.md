# Discovery 132: orquestrador que sempre delega, com paralelismo em worktrees separados

## Pedido do dono
"O orquestrador sabe o que cada um faz e delega sempre para sub agentes, abre paralelismo talvez em workspaces separados." Diretriz permanente: trabalhar otimizado, **sem aumentar a complexidade nem o volume de tokens de entrada**.

Esta discovery também reavalia as features 126-11 a 126-15, que ficaram fora da fila "até reavaliar depois da 10" (decisão 5 da 126). A 126-10 foi mesclada (#407).

## Clarify (`sdd/memory/clarify.md`)
O pedido traz o critério (delegar sempre, paralelo isolado, menos tokens) e o limite (sem complexidade nova). As lacunas reais estão em `status.md`, seção "A confirmar (dono)" (D1 a D7). "Workspace" foi lido como **worktree do git**, que o forge já usa (`internal/pipeline/worktree.go`).

## Problema (conferido na `main`, commit `9e951a5`)
1. **O orquestrador ainda pode fazer o trabalho ele mesmo.** A reference `sdd-operacao/references/orquestrador.md` roteia pela tabela, mas o briefing é escrito à mão: o orquestrador lê spec, `forge context` e arquivos para montá-lo, e esse texto entra no contexto dele a cada delegação.
2. **O worker headless escreve na cópia principal.** `forge worker` roda a CLI com `Dir: opts.Dir`, a raiz do projeto (`internal/pipeline/worker.go:321`). O worktree só existe se o próprio agente o criar a partir de uma dica no prompt (`prompt.go:100`). Dois escritores na mesma cópia é justamente o que a RN-9 da 126 proíbe.
3. **O paralelo real é um só por papel.** O condutor (126-07) sobe no máximo um worker por papel (`condutor.go:182`). O teto `builder.max_parallel_tasks` (padrão 3, faixa 1 a 8) hoje vale para subagentes **dentro** de um job (`prompt.go:100`) e para o tamanho da onda da esteira (`PlanWaves`, `waves.go:29`, via `PlanoDaEsteira` em `esteira_real.go:65`); nunca para quantos workers rodam juntos.
4. **Não dá para saber quanto o orquestrador gasta.** `forge session record --transcricao auto` soma a sessão principal e os subagentes num número só (`cmd/forge-sdd/session_transcricao.go:48-70`). Sem separar, não há como provar que delegar economiza.
5. **`forge up` ainda abre três janelas** (`launcher.go:17-19`), contra a entrada única (RN-1 da 126).

## Para quem
O dono do projeto, que conversa só com o orquestrador, e quem acompanha o custo em tokens.

## O que é "subagente" em cada CLI
C = confirmado na documentação oficial (lida em 06/12/2026); I = inferência, a provar na 132-06.

| CLI | Subagente nativo | Paralelo e teto | Isolamento | Fonte |
|---|---|---|---|---|
| Claude Code | `.claude/agents/*.md` (o forge já gera). Contexto próprio; volta só o resultado ao chat principal (C) | foreground ou background; "pelo menos 20" ao mesmo tempo por padrão, `CLAUDE_CODE_MAX_CONCURRENT_SUBAGENTS`; aninhamento até 3 níveis, `CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH` (C) | frontmatter `isolation: worktree`: worktree temporário a partir da branch padrão; pode ser removido se o subagente não mudar nada (C). Com agent teams ligado, o `isolation` do frontmatter não vale e o teammate roda na pasta da sessão principal (C). Frontmatter `omitClaudeMd: true` (v2.1.271+) tira os `CLAUDE.md` do contexto inicial; sem ele o subagente carrega toda a hierarquia (C). O worktree aparece em `.claude/worktrees/` (visto na cópia principal, não documentado) | https://code.claude.com/docs/en/sub-agents |
| Codex | `.codex/agents/*.toml` com `name`, `description`, `developer_instructions`; só usa subagente quando pedido (C) | `agents.max_concurrent_threads_per_session` (padrão não publicado); o principal junta os resultados (C) | herda o sandbox do pai; a página não cita worktree (C). Subagente no `codex exec`: não documentado (I) | https://learn.chatgpt.com/docs/agent-configuration/subagents.md |
| Gemini | `.gemini/agents/*.md` com frontmatter; delega pela descrição (C) | a doc pede cuidado com paralelo em edição pesada (C) | não citado (I) | https://geminicli.com/docs/core/subagents/ |
| Copilot CLI | agentes em `.github/agents/`, `~/.copilot/agents/` e também `.claude/agents/`; `/fleet` divide um plano em subagentes paralelos (C) | sem teto publicado; subagentes usam modelo barato por padrão (C) | mesmo sistema de arquivos; sem worktree (I) | https://docs.github.com/en/copilot/concepts/agents/copilot-cli/fleet |

**Conclusão:** só o Claude tem, confirmado, subagente com contexto próprio **e** worktree próprio. Para Codex, Gemini e Copilot, o subagente que o forge controla é o **worker por processo** (`forge worker --role <papel> --once`, prompt e `--agent` onde o perfil já usa), em worktree criado pelo próprio forge. Gerar agentes nativos dessas CLIs fica fora (D5).

## Jornada alvo
1. `forge up` abre só o orquestrador e põe o condutor em segundo plano (ADR-0034 D-1).
2. O dono pede algo. O orquestrador consulta `forge pipeline rota --intencao <x> --task <sid> --json`, que já devolve o **briefing mínimo** (caminhos, branch, worktree, IDs do `forge context`, portão e o que devolver). Ele não abre spec nem código.
3. Chat com Claude: o orquestrador delega a subagentes, até o teto, com worktree por subagente que escreve. Outras CLIs ou esteira: os jobs entram na fila e o condutor sobe até N workers, cada um no seu worktree.
4. Cada subagente devolve só o resumo (até 300 caracteres), o veredito e o hash. O orquestrador registra em `forge pipeline delegacao` e confere com `forge pipeline verificar`; nunca lê o log do job.
5. `forge session record` grava, separados, os tokens da sessão do orquestrador e os dos subagentes.

## Regras de negócio
- **RN-1 Delegar sempre:** o orquestrador só responde ele mesmo `status` e conversa. Todo o resto vai a um subagente ou worker pela rota (`forge pipeline rota`). Ele não lê arquivo de spec, código ou log para decidir; usa as saídas dos comandos `forge`.
- **RN-2 Briefing mínimo vem do Go:** `forge pipeline rota --task <sid>` monta o briefing com caminhos e IDs, nunca com o conteúdo dos arquivos. O subagente lê o que precisar no próprio contexto.
- **RN-3 Volta só o resumo:** o que volta ao orquestrador é resumo (até 300 caracteres, regra já existente em `delegacoes.go`), veredito e hash. Relatório é dado (`FLX-08`).
- **RN-4 Um escritor por worktree:** todo worker que escreve (Builder, Discovery) roda num worktree criado pelo forge **por branch** (`.forge/runtime/worktrees/br-<branch>`), aberto já em `job.PR.Branch` e reaproveitado no retrabalho e na próxima task da mesma branch (`FLX-02`); job com a branch ocupada (raiz, worktree alheio ou outro worker) não é reivindicado e fica na fila, sem travar os de trás; Reviewer e Governança só leem. O estado (fila, barramento, `.forge/`) é gravado na raiz do projeto (ADR-0034 D-6), nunca no worktree; git, gate e iniciativa vêm do worktree. O worktree sai só quando a branch foi mesclada ou removida e o critério conservador de `orfaoTemTrabalho` não vê trabalho, pela limpeza que já existe, com `RemoveWorktreePath(..., false)`. No chat Claude, o subagente escritor usa `isolation: worktree` em `.claude/worktrees/`, ignorado pelo git; o Claude remove o que ficou sem mudança, o doctor já avisa os demais e a remoção segura deles é da fix-106-05. Vale sempre na esteira, mesmo com `builder.use_git_worktrees = false`: a flag passa a afetar só a dica do chat.
- **RN-5 Teto de paralelo:** no máximo `builder.max_parallel_tasks` escritores ao mesmo tempo no projeto, somando workers e subagentes. Padrão conservador (D1). Todo job que já roda isolado no worktree do forge tem paralelo interno 1, sem worktree aninhado (D6); o paralelo vem dos workers.
- **RN-6 Sem conflito de fila nem de branch:** cada worker reivindica um job pelo `bus.Claim` (atômico, já existe). Dois jobs da mesma branch nunca rodam juntos (o paralelo dentro de uma iniciativa depende da D8, branch por feature no dispatch); dependente só com a predecessora `merged` ou integrada (`PodeComecar`, já existe). Fila e estado seguem sob o lock da iniciativa (ADR-0016).
- **RN-7 Instruções uma vez só (compatível com a 131):** só a sessão do orquestrador carrega as instruções do projeto; o papel delegado roda enxuto onde a CLI permite: `--no-custom-instructions` no worker do Copilot (D9 da 131) e `omitClaudeMd: true` no builder e no pm-architect do Claude (a skill do papel cobre o ciclo, como a 131 já testa).
- **RN-8 Medir antes de afirmar:** a economia é provada com tokens reais (Claude, transcrição) e estimados nas demais CLIs, com o rótulo `medicao` que já existe.

## Destino das features 126-11 a 126-15
| Feature | Destino | Motivo |
|---|---|---|
| 126-11 nomes por projeto | **sai** (backlog, D2) | com os papéis em segundo plano não há janela para distinguir; o registro de workers já é por raiz do projeto e a sessão tmux já tem nome por projeto. Evita a escrita fora do projeto e a mudança de `SEG-02` |
| 126-12 `forge up` abre só o orquestrador | **fica, menor** → 132-05 | `forge up` abre o orquestrador e o condutor; sem janelas sob demanda nem ociosidade (o worker `--once` já termina sozinho); `--todas` mantém o comportamento antigo por uma versão menor (ADR-0034 D-1) |
| 126-13 Discovery em sessão própria | **funde** → 132-03 (worktree do escritor); fila `discovery` e `pipeline pedir/responder` saem (D4) | no chat a Discovery já é o subagente `pm-architect` em worktree (rota `discovery`); a pergunta volta no resumo como `precisa_do_dono` |
| 126-14 tmux sob demanda | **sai** (backlog, D3) | sem janelas de papel, não há painel a criar; tmux continua opção do `--todas` |
| 126-15 prova em projeto real | **fica, reescrita** → 132-06 | soma os casos de paralelo e a medição de tokens antes e depois; marca a 107 como absorvida |

## Escopo
**Dentro:** briefing mínimo na rota; resumo como única volta; worker escritor em worktree próprio; até N workers em paralelo com teto; tokens do orquestrador separados; `forge up` só com o orquestrador e o condutor; `isolation: worktree` e `omitClaudeMd` nos agentes escritores do Claude (D7); prova em projeto real.

## Fora / depois
- Agentes nativos de Codex (`.codex/agents`), Gemini (`.gemini/agents`) e `/fleet` do Copilot (D5).
- Nomes por projeto e registro fora do projeto (126-11), tmux sob demanda (126-14), fila `discovery` no barramento (parte da 126-13).
- Janelas sob demanda e encerramento por ociosidade.
- Tokens reais do Copilot e do Codex no painel: dependem da leitura do JSONL (131-06) e de um adaptador para o `codex --json`.
- MCP por papel (backlog da 126).
- Paralelo entre máquinas.

## Riscos
| Risco | Mitigação |
|---|---|
| N workers gastam N vezes mais por minuto | teto padrão baixo (D1), paralelo interno 1 em job isolado (D6), salvaguardas de custo e WIP humano que já existem |
| Worktree órfão depois de queda | removido no fim do job; o sujo fica e o `/limpar-worktrees` lista e limpa |
| Duas features mexem no mesmo arquivo | cada uma no seu worktree e branch; conflito aparece no PR e vira parada `informacao` (126-09) |
| Briefing curto demais e o subagente se perde | o briefing aponta a spec e as rules; o subagente lê no contexto dele; a prova (132-06) mede retrabalho |
| Worktree do Claude em `.claude/worktrees/` fica fora do `/limpar-worktrees` | `.gitignore`; o Claude remove o que ficou sem mudança; o doctor avisa o resto (`internal/doctor/harness.go:285`); remoção segura pela fix-106-05 |
| Agent teams ligado ignora o `isolation` do frontmatter | registrado no roteiro da 132-06; o briefing pede `isolation` na própria chamada quando houver teammate |
| Job no worktree grava fila e barramento numa `.forge/` que não existe lá | os comandos resolvem a raiz principal a partir de um worktree do forge (132-03), com teste negativo |
| Claude `isolation: worktree` parte da branch padrão e não da integração | o briefing manda trocar para a branch certa; na esteira o worker do forge já cria o worktree na base certa |
| Copilot lê `.claude/agents/` e pode estranhar `isolation` | campo desconhecido tende a ser ignorado (I); conferido no roteiro da 132-06 |
