# Discovery: 131 GitHub Copilot de ponta a ponta

> Pedido do dono (06/12/2026): levantar e especificar o que falta para o forge funcionar bem com o GitHub Copilot, no VS Code e na esteira (Copilot CLI no tmux). O `copilot` é o agente padrão do `init`, mas o perfil do CLI está marcado "A CONFIRMAR" desde a 71 (ADR-0005) e nunca rodou de ponta a ponta.

## Clarify (`sdd/memory/clarify.md`)
- **Critério implícito:** "funcionar bem" = (a) o VS Code reconhece os agentes e prompts do forge no formato atual, sem aviso de formato antigo; (b) a esteira roda Builder e Reviewer com `copilot -p` sem travar em pergunta, com painel vivo, modelo e esforço escolhidos e telemetria; (c) um roteiro real no PC prova isso antes de qualquer beta.
- **Dependência externa:** o roteiro real usa o `forge-dev` e o sandbox planejados na 130 (130-01, PR #418, ainda não mesclado). Sem a 130, o roteiro compila o binário fora do repositório e cria o projeto num `mktemp -d` (ver `criteria.md`).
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
| Agentes lidos de `~/.copilot/agents/`, `.github/agents/` (do cwd à raiz do git), `.claude/agents/` e pastas de `--add-dir` | C | idem (relatório da pesquisa) |
| Instruções **somadas**: `CLAUDE.md`, `GEMINI.md`, `AGENTS.md`, `.github/copilot-instructions.md`, `.github/instructions/**`, `.claude/rules/**`; `--no-custom-instructions` desliga | C | idem |
| MCP em `~/.copilot/mcp-config.json` e `--additional-mcp-config` | C | idem |
| Login sem interação: `COPILOT_GITHUB_TOKEN`, `GH_TOKEN`, `GITHUB_TOKEN` (PAT fine-grained com "Copilot Requests"; PAT clássico não serve) ou `copilot login` | C | idem e https://github.com/github/copilot-cli |
| `/usage` mostra tokens por modelo; cobrança por GitHub AI Credits desde 01/06/2026 | C | idem e https://github.blog/changelog/2026-06-01-updates-to-github-copilot-billing-and-plans/ |
| Instalação npm exige Node.js 22+ (há também Homebrew e WinGet) | C | https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/install-copilot-cli |
| O JSONL traz os tokens de uso (o schema não está publicado) | I | a provar no 131-05 |
| `--agent builder` acha o agente em `.github/agents/builder.agent.md` gerado pelo forge | I | a provar no 131-05 |

### Copilot cloud agent
Atribuir issue ao Copilot (ou `gh agent-task create`) gera um PR na nuvem; exige plano pago, gasta AI Credits e compute à parte; ambiente por `.github/workflows/copilot-setup-steps.yml` (C: https://docs.github.com/en/copilot/concepts/agents/cloud-agent/about-cloud-agent). Não serve como estação local da esteira: roda remoto, sem o ciclo do processo e sem a fila (I) — D7.

## Problema
1. **VS Code:** o forge gera 10 `.github/chatmodes/*.chatmode.md` (formato antigo) com nomes de ferramenta que não constam da referência atual; os 16 prompts já usam `agent: agent`, mas nenhum aponta o agente do papel.
2. **Esteira:** o perfil `copilot` (`internal/config/forge_profiles.go`) não tem saída estruturada (painel cai no acompanhamento por git), não aceita modelo nem esforço (o Configurar recusa), não usa `--agent`, e a dica de login (`gh auth login`) não é a do CLI.
3. **Medição:** sem tokens reais, a telemetria do Copilot é sempre estimada.
4. **Prova:** nada disso foi executado de ponta a ponta.

## Para quem
1. Quem usa o Copilot no VS Code (padrão do `init`).
2. Quem escolhe `copilot` em uma ou mais sessões da esteira.
3. O dono, que precisa provar no PC antes de publicar.

## Jornada
1. `forge init` (padrão `copilot`) gera `.github/agents/*.agent.md`; no VS Code, o seletor de agentes mostra Builder, Reviewer etc., e `/implementar` abre já no agente Builder.
2. `forge update` num projeto antigo troca os chatmodes idênticos ao template pelos agentes novos e avisa dos editados.
3. No Configurar, a pessoa escolhe `copilot` para uma sessão, com modelo e esforço; o preflight confere CLI, Node e login.
4. `forge up`: o worker roda `copilot -p ... --agent builder --output-format json --no-ask-user`; o painel mostra as ferramentas; ao fim, a telemetria grava tokens reais (se o JSONL trouxer) ou estimados.

## Regras de negócio
- **RN-1 Formato atual, sem quebrar o antigo:** o forge gera `.agent.md`; arquivo `.chatmode.md` editado pela pessoa nunca é apagado (`SEG-02`), só avisado.
- **RN-2 Só flag confirmada:** cada flag nova do perfil cita a fonte acima; o que for inferência entra só depois do 131-05.
- **RN-3 Nenhuma credencial guardada:** o forge orienta `copilot login` ou a variável de ambiente; nunca grava token (`SEG-03`).
- **RN-4 Sem handoffs:** os agentes não usam `handoffs` (só o harness Local, que sai em fev/2027).
- **RN-5 Teste real antes de tirar "A CONFIRMAR":** o perfil só deixa de ser "A CONFIRMAR" com o roteiro do 131-05 verde no PC do dono.
- **RN-6 Saída do modelo é dado não confiável:** o JSONL vai ao painel saneado (`SEG-08`, `FLX-08`).

## Escopo
**Dentro:** agentes `.agent.md` no lugar dos chatmodes; prompts apontando o agente; migração no `update`; perfil do CLI (saída JSON, modelo, esforço, `--agent`, dicas de login e instalação); leitura do JSONL no painel e na telemetria; detecção de login ausente e limite de uso; roteiro real no PC; atualização da linha do Copilot na ADR-0005.
**Fora:** Copilot cloud agent (D7); `.instructions.md` com `applyTo` (as rules já vêm por `forge context`); Agent Skills do VS Code; chatmodes copiados para `.gemini/skills/` (assunto do Gemini); trocar o padrão do `init`.

## Riscos
- **Formato do JSONL muda ou não traz tokens:** o leitor ignora o que não conhece (como hoje) e a telemetria volta a estimar, com aviso.
- **Instruções duplicadas:** com Copilot e Claude no mesmo projeto, o CLI soma `CLAUDE.md`, `AGENTS.md` e `copilot-instructions.md` (gasta contexto). O `doctor` avisa; o worker não desliga instruções (D9).
- **Nomes de ferramenta do VS Code:** omitir `tools` dá todas as ferramentas ao agente; a restrição de só leitura do Reviewer segue no texto da skill (D2).
- **Release frequente do CLI:** o teste real registra a versão usada em `sdd/discovery/131-*/status.md`.

## Decisões para a Aprovação da spec
- **D1** Trocar `.github/chatmodes/*.chatmode.md` por `.github/agents/*.agent.md`; o `update` remove os chatmodes idênticos ao template anterior e avisa dos editados. Recomendação: sim.
- **D2** Omitir `tools` nos agentes (todas as ferramentas); só leitura continua no texto da skill e no perfil do CLI. Recomendação: sim, até a referência listar nomes estáveis.
- **D3** Sem `handoffs` (RN-4). Recomendação: sim.
- **D4** O perfil do CLI passa a usar `--agent {agent}` (os `.agent.md` da onda 1); o papel continua no prompt como reforço. Recomendação: sim, condicionado ao 131-05.
- **D5** Worker com `--output-format json` e sem `-s`. Recomendação: sim.
- **D6** Modelo (`--model`) e esforço (`--effort`, `low` a `max`) do Copilot no Configurar; sem sugestão de nomes de modelo (a pessoa digita ou usa `auto`). Recomendação: sim.
- **D7** Copilot cloud agent fora desta iniciativa. Recomendação: sim.
- **D8** Dica de login: `copilot login` ou `COPILOT_GITHUB_TOKEN` (PAT fine-grained "Copilot Requests"); dica de instalação cita Node 22+. Recomendação: sim.
- **D9** Instruções duplicadas só geram aviso no `doctor`, sem `--no-custom-instructions` no worker. Recomendação: sim.
