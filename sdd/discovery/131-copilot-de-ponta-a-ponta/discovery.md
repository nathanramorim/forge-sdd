# Discovery: 131 GitHub Copilot de ponta a ponta

> Pedido do dono (06/12/2026): levantar e especificar o que falta para o forge funcionar bem com o GitHub Copilot, no VS Code e na esteira (Copilot CLI no tmux). O `copilot` é o agente padrão do `init`, mas o perfil do CLI está marcado "A CONFIRMAR" desde a 71 (ADR-0005) e nunca rodou de ponta a ponta.

## Clarify (`sdd/memory/clarify.md`)
- **Critério implícito:** "funcionar bem" = (a) o VS Code reconhece os agentes e prompts do forge no formato atual, sem aviso de formato antigo; (b) a esteira roda Builder e Reviewer com `copilot -p` sem travar em pergunta, com modelo e esforço escolhidos, sem repetir instruções a cada task, e grava o JSONL para medir tokens reais depois; (c) um roteiro real no PC prova isso antes de qualquer beta.
- **Dependência externa:** o roteiro real usa o `forge-dev` e o sandbox da 130-01 (spec mesclada no PR #418; task ainda não construída). Sem a 130-01, o roteiro compila o binário fora do repositório e cria o projeto num `mktemp -d` (ver `criteria.md`).
- **Diretriz do dono (revisão de 06/12/2026):** não aumentar complexidade nem tokens de entrada. Daí D9 e D10 (instruções não se repetem a cada task) e o adiamento da 131-06.
- **Escopo com duas leituras ("Copilot de ponta a ponta"):** esta iniciativa cobre o Copilot **local** (VS Code e CLI). O Copilot cloud agent (issue atribuída vira PR na nuvem) fica fora (D7).

## Pesquisa externa (06/12/2026, fontes oficiais)
Legenda: **C** = confirmado lendo a fonte; **I** = inferência nossa, a provar no teste real (131-05).

### VS Code
| Achado | | Fonte |
|---|---|---|
| Chat modes viraram **custom agents**; `.chatmode.md` em `.github/chatmodes/` ainda funciona e o editor oferece correção rápida para migrar (v1.106, out/2025) | C | https://code.visualstudio.com/updates/v1_106 |
| Formato recomendado: `.github/agents/<nome>.agent.md`; `chat.modeFilesLocations` deprecado em favor de `chat.agentFilesLocations`. Frontmatter: `name`, `description`, `argument-hint`, `tools`, `model`, `target`, `handoffs`, `mcp-servers`, `user-invocable`, `disable-model-invocation`; `infer` deprecado | C | https://code.visualstudio.com/docs/agents/reference/custom-agent-file-reference (página de 02/12/2026) |
| O VS Code passou a ter "harnesses" (Copilot, Local, Claude, Codex); o **Local é deprecado e sai em fev/2027**, e `handoffs` só funcionam nele | C | https://code.visualstudio.com/docs/copilot/customization/custom-agents |
| Prompt files `.github/prompts/*.prompt.md` com `description`, `name`, `argument-hint`, `agent` (`ask`, `agent`, `plan` ou nome de um custom agent), `model`, `tools`; a página não cita mais `mode` | C | https://code.visualstudio.com/docs/copilot/customization/prompt-files |
| Instruções: `.github/copilot-instructions.md` ou `AGENTS.md`; `.github/instructions/*.instructions.md` com `applyTo` | C | https://code.visualstudio.com/docs/copilot/customization/custom-instructions |
| Nomes de ferramenta antigos dos nossos chatmodes (`read_file`, `edit_file`, `run_in_terminal`) não estão na referência atual | I | idem (a conferir na versão do VS Code do teste) |

### Copilot CLI (`@github/copilot` 1.0.121, release de 04/12/2026)
| Achado | | Fonte |
|---|---|---|
| `-p/--prompt` roda e sai (código não zero se interrompido); `--no-ask-user` desliga perguntas; `-n/--name` nomeia a sessão; `--log-dir` | C | https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference |
| `--allow-tool=TOOL`, `--deny-tool=TOOL`, `--allow-all-tools` (env `COPILOT_ALLOW_ALL`), `--allow-all`/`--yolo` | C | idem |
| `--model=MODEL` (aceita `auto`), `--effort=LEVEL`/`--reasoning-effort` com `low`, `medium`, `high`, `xhigh`, `max`; `--agent=AGENT` | C | idem |
| `--output-format=json` emite JSONL (um objeto por linha); `--stream=on\|off`; `-s/--silent` tira as estatísticas de uso | C | idem |
| Agentes por prioridade: `~/.copilot/agents/`, `.github/agents/` (do cwd à raiz do git), `.claude/agents/`, pastas de `--add-dir`, plugins, remotos; `--agent` casa com o ID ou o `name` | C | https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference (seção "Custom agent locations", lida em 06/12/2026) |
| Instruções **somadas** em toda chamada: `CLAUDE.md`, `GEMINI.md`, `AGENTS.md`, `.github/copilot-instructions.md`, `.github/instructions/**`, `.claude/rules/**` (raiz do git e cwd), `~/.copilot/copilot-instructions.md`, `~/.copilot/instructions/**`, `COPILOT_CUSTOM_INSTRUCTIONS_DIRS` | C | idem (seção "Custom instructions locations") |
| `--no-custom-instructions`: "Disable loading of custom instructions from AGENTS.md and related files"; com ela nenhum agente recebe instruções do repositório, nem o escolhido por `--agent` nem um com `include-custom-instructions: true`. Não cita skills, MCP, permissões nem o corpo do `.agent.md` | C | idem (opções e "Repository custom instructions for subagents") |
| MCP em `~/.copilot/mcp-config.json` e `--additional-mcp-config` | C | idem |
| Login sem interação: `COPILOT_GITHUB_TOKEN`, `GH_TOKEN`, `GITHUB_TOKEN` (PAT fine-grained com "Copilot Requests"; PAT clássico não serve) ou `copilot login` | C | idem e https://github.com/github/copilot-cli |
| `/usage` mostra tokens por modelo; cobrança por GitHub AI Credits desde 01/06/2026 | C | idem e https://github.blog/changelog/2026-06-01-updates-to-github-copilot-billing-and-plans/ |
| Instalação npm exige Node.js 22+ (há também Homebrew e WinGet) | C | https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/install-copilot-cli |
| O JSONL traz os tokens de uso (o schema não está publicado) | I | a provar no 131-05 |
| `--agent builder` acha o agente em `.github/agents/builder.agent.md` gerado pelo forge | I | a provar no 131-05 |

### Copilot cloud agent
Atribuir issue ao Copilot (ou `gh agent-task create`) gera um PR na nuvem; exige plano pago, gasta AI Credits e compute à parte; ambiente por `.github/workflows/copilot-setup-steps.yml` (C: https://docs.github.com/en/copilot/concepts/agents/cloud-agent/about-cloud-agent). Não serve como estação local da esteira: roda remoto, sem o ciclo do processo e sem a fila (I) — D7.

## Problema
1. **VS Code:** o forge gera 10 `.github/chatmodes/*.chatmode.md` (formato antigo) com nomes de ferramenta que não constam da referência atual; dos 17 prompts, 16 usam `agent: agent` e nenhum aponta o agente do papel; `constitution.prompt.md` não tem frontmatter.
2. **Esteira:** o perfil `copilot` (`internal/config/forge_profiles.go`) não tem saída estruturada (painel cai no acompanhamento por git), não aceita modelo nem esforço (o Configurar recusa), não usa `--agent`, e a dica de login (`gh auth login`) não é a do CLI.
3. **Tokens repetidos:** cada `copilot -p` do worker soma todas as instruções do projeto (com Claude junto, `CLAUDE.md` e `copilot-instructions.md` dizem o mesmo). O prompt do job já é autossuficiente (aponta `worker-job.md` ou `pr-review.md` e `forge context`), então essas instruções são custo repetido por task.
4. **Medição:** sem tokens reais, a telemetria do Copilot é sempre estimada.
5. **Prova:** nada disso foi executado de ponta a ponta.

## Para quem
1. Quem usa o Copilot no VS Code (padrão do `init`).
2. Quem escolhe `copilot` em uma ou mais sessões da esteira.
3. O dono, que precisa provar no PC antes de publicar.

## Jornada
1. `forge init` (padrão `copilot`) gera `.github/agents/*.agent.md`; no VS Code, o seletor de agentes mostra Builder, Reviewer etc., e `/implementar` abre já no agente Builder.
2. `forge update` num projeto antigo troca os chatmodes idênticos ao template pelos agentes novos e avisa dos editados.
3. No Configurar, a pessoa escolhe `copilot` para uma sessão, com modelo e esforço; o preflight confere CLI, Node e login.
4. `forge up`: o worker roda `copilot -p ... --no-ask-user --no-custom-instructions --output-format json`; o JSONL fica no log do job; a telemetria segue estimada até a leitura do JSONL (depois da 131-05).
5. Após o teste real: o perfil ganha `--agent {agent}` e deixa de ser "A CONFIRMAR".

## Regras de negócio
- **RN-1 Formato atual, sem quebrar o antigo:** o forge gera `.agent.md`; arquivo `.chatmode.md` editado pela pessoa nunca é apagado (`SEG-02`), só avisado.
- **RN-2 Só flag confirmada:** cada flag nova do perfil cita a fonte acima; o que for inferência entra só depois do 131-05.
- **RN-3 Nenhuma credencial guardada:** o forge orienta `copilot login` ou a variável de ambiente; nunca grava token (`SEG-03`).
- **RN-4 Sem handoffs:** os agentes não usam `handoffs` (só o harness Local, que sai em fev/2027).
- **RN-5 Teste real antes de tirar "A CONFIRMAR":** o perfil só deixa de ser "A CONFIRMAR" com o roteiro do 131-05 verde no PC do dono.
- **RN-6 Saída do modelo é dado não confiável:** quando o JSONL for ao painel (depois), vai saneado (`SEG-08`, `FLX-08`).
- **RN-7 Instruções só na sessão do dono:** o orquestrador conhece os papéis e delega. Só a sessão em que o dono escreve carrega as instruções do projeto (hoje, a Discovery aberta pelo `forge up`; com a 126, o orquestrador, RN-1 da 126). Todo papel delegado (worker por `Args`; sessão de papel aberta pelo forge) roda o Copilot com `--no-custom-instructions` e recebe o necessário pelo prompt do papel e pela skill. O `copilot-instructions.md` gerado é um ponteiro curto para o `AGENTS.md`; se o `AGENTS.md` for da pessoa (sem o marcador do forge), segue completo.

## Escopo
**Dentro:** agentes `.agent.md` no lugar dos chatmodes; prompts apontando o agente; `copilot-instructions.md` como ponteiro; migração no `update`; perfil do CLI (papéis delegados sem instruções do projeto, saída JSON, modelo, esforço, dicas de login e instalação; migração do perfil gravado); roteiro real no PC; depois dele, `--agent` e a ADR que atualiza a linha do Copilot da ADR-0005.
**Fora / depois:** leitura do JSONL no painel e tokens reais na telemetria (antiga 131-06), só se a 131-05 mostrar que o JSONL traz tokens; regex de login ausente e limite com mensagens reais (vai junto); Copilot cloud agent (D7); `.instructions.md` com `applyTo` (as rules já vêm por `forge context`); Agent Skills do VS Code; chatmodes copiados para `.gemini/skills/`; trocar o padrão do `init`.

## Riscos
- **JSONL sem leitor até depois:** `summarizeEvent` ignora tipo desconhecido, então o painel do Copilot mostra só o estado do job; um evento `type: "result"` com outro formato faria `ParseJobUsage` gravar zeros como reais. A 131-05 confere isso no JSONL bruto; se acontecer, o dono escolhe entre voltar o worker a texto (D5 "se não") e antecipar a 131-06.
- **Papel delegado sem instruções do projeto (D9):** a flag desliga também as instruções pessoais (`~/.copilot/...`) e as `.claude/rules` com `paths`. O Builder recebe contexto mínimo, branch e "nunca em `main`" por `worker-job.md`; o Reviewer, o papel só leitura por `pr-review.md`; a telemetria do worker é gravada pelo Go (`cmd/forge-sdd/worker.go`). A Discovery, quando for delegada (126), perderia o ciclo do `CLAUDE.md`: a `sdd-concepcao` já traz `forge brief`, `forge status`, lições e `forge session record`, mas não "uma branch por iniciativa, nunca em `main`", a atualização do `status.md` nem o `context7`; a 131-03 acrescenta só isso, dentro do teto de 2.048 bytes da skill (`MaxSkillBytes`), encurtando o texto da regra 1 sem tirar o que ela exige (`forge brief` antes de tudo, `/constitution` para `rascunho`, `forge status`, lições, ADRs e rules). Skills, MCP e permissões não são afetados (a referência só cita instruções).
- **Paralelismo em workspaces separados:** outra iniciativa. Aqui a regra é só "papel delegado = sem instruções do projeto", aplicada por quem abre a sessão; o que abrir papéis em paralelo usa a mesma função (`config.DelegatedArgs`).
- **Instruções duplicadas na sessão do dono:** no chat interativo, com Claude junto, o CLI ainda soma `CLAUDE.md` e `AGENTS.md`; o ponteiro (D10) evita a terceira cópia.
- **Nomes de ferramenta do VS Code:** omitir `tools` dá todas as ferramentas ao agente; a restrição de só leitura do Reviewer segue no texto da skill (D2).
- **Release frequente do CLI:** o teste real registra a versão usada em `sdd/discovery/131-*/status.md`.

## Decisões para a Aprovação da spec
Cada decisão diz o que vale se o dono responder "não".
- **D1** Trocar `.github/chatmodes/*.chatmode.md` por `.github/agents/*.agent.md`; o `update` remove os chatmodes idênticos ao template anterior e avisa dos editados. Recomendação: sim. **Aprovada pelo dono em 06/12/2026.** **Se não:** os chatmodes ficam (o VS Code ainda os lê, com aviso de formato antigo); a 131-01 só troca os nomes de ferramenta; o `--agent` da 131-07 sai do plano.
- **D2** Omitir `tools` nos agentes (todas as ferramentas); só leitura continua no texto da skill e no perfil do CLI. Recomendação: sim. **Aprovada pelo dono em 06/12/2026.**, até a referência listar nomes estáveis. **Se não:** o Reviewer, o Governance e o Archivist ganham `tools` com os nomes que a 131-05 mostrar no VS Code do teste; a 131-01 sai sem `tools` e a lista entra na 131-07.
- **D3** Sem `handoffs` (RN-4). Recomendação: sim. **Aprovada pelo dono em 06/12/2026.** **Se não:** `handoffs` só no Builder → Reviewer, sabendo que param de funcionar em fev/2027 com o harness Local.
- **D4** O perfil do CLI ganha `--agent {agent}` só na 131-07, depois do teste real; o papel continua no prompt. Recomendação: sim. **Aprovada pelo dono em 06/12/2026.** **Se não:** o papel fica só no prompt para sempre e os `.agent.md` servem só ao VS Code.
- **D5** Worker com `--output-format json` e sem `-s`. Recomendação: sim. **Aprovada pelo dono em 06/12/2026.** **Se não:** o worker segue em texto (painel por git, como hoje) e o `scripts/copilot-e2e.sh` roda um `copilot -p --output-format json` à parte só para a 131-05 ver se o JSONL traz tokens.
- **D6** Modelo (`--model`) e esforço (`--effort`, `low` a `max`) do Copilot no Configurar; sem sugestão de nomes de modelo (a pessoa digita ou usa `auto`). Recomendação: sim. **Aprovada pelo dono em 06/12/2026.** **Se não:** o Configurar segue recusando modelo e esforço para o Copilot e o argv não muda.
- **D7** Copilot cloud agent fora desta iniciativa. Recomendação: sim. **Aprovada pelo dono em 06/12/2026.** **Se não:** vira uma iniciativa própria (sem fila local, PR remoto); esta não muda.
- **D8** Dica de login: `copilot login` ou `COPILOT_GITHUB_TOKEN` (PAT fine-grained "Copilot Requests"); dica de instalação cita Node 22+. Recomendação: sim. **Aprovada pelo dono em 06/12/2026.** **Se não:** fica a dica atual (`gh auth login`), que não resolve o login do CLI.
- **D9** Só a sessão do dono carrega as instruções do projeto; todo papel delegado roda o Copilot com `--no-custom-instructions` (RN-7). Hoje não há sessão orquestradora separada no código: `forge up` abre a Discovery interativa com `InteractiveArgs` (agente `lider`, `internal/pipeline/launcher.go:93-125`), e é nela que o dono escreve. Então: `Args` (worker, Builder e Reviewer) leva a flag; `InteractiveArgs` fica sem ela (sessão do dono); as sessões de papel do modo `live` (Builder e Reviewer, também por `InteractiveArgs`, `tmux.go:122-130`) recebem a flag pelo launcher, que acrescenta `config.DelegatedArgs(cli)` quando o papel não é a Discovery. Com a 126, o orquestrador vira a sessão do dono e a Discovery aberta por ele passa a ser papel delegado, com a mesma função; esta iniciativa não constrói isso. O papel vem do prompt e da skill (e, depois da 131-07, do `.agent.md`). Recomendação: sim. **Aprovada pelo dono em 06/12/2026.** **Se não:** todo papel soma as instruções do projeto em cada task (com Claude junto, o ciclo vem duas vezes), `DelegatedArgs` não é criada e a skill `sdd-concepcao` não muda.
- **D10** O `copilot-instructions.md` gerado vira ponteiro curto (até 400 bytes) para `AGENTS.md`, que o forge passa a gerar também para o Copilot com o ciclo de hoje (o VS Code lê os dois, C acima). Se o `AGENTS.md` for da pessoa, o ponteiro não é usado (RN-7). Recomendação: sim. **Aprovada pelo dono em 06/12/2026.** **Se não:** o `copilot-instructions.md` segue completo (1,4 KB) e o chat interativo do CLI repete o ciclo com o `CLAUDE.md` quando os dois existem.
