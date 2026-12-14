<p align="center">
  <img src="https://raw.githubusercontent.com/nathanramorim/forge-sdd/main/docs/img/banner.png" alt="forge-sdd: seu time de IA, com método" width="100%">
</p>

<p align="center">
  <a href="https://www.npmjs.com/package/@nathanramorim/forge-sdd"><img alt="npm" src="https://img.shields.io/npm/v/@nathanramorim/forge-sdd?label=npm&color=cb3837&labelColor=0d0f14"></a>
  <a href="https://github.com/nathanramorim/forge-sdd/releases"><img alt="versão" src="https://img.shields.io/github/v/tag/nathanramorim/forge-sdd?label=vers%C3%A3o&color=4f8ef7&labelColor=0d0f14"></a>
  <img alt="licença" src="https://img.shields.io/badge/licen%C3%A7a-MIT-3ecf8e?labelColor=0d0f14">
  <img alt="agentes" src="https://img.shields.io/badge/agentes-Claude%20·%20Gemini%20·%20Copilot%20·%20Codex-8aa4ff?labelColor=0d0f14">
</p>

<h3 align="center">Seu time de IA, com método.<br>Do plano ao PR, sem repetir instruções.</h3>

<p align="center"><strong>Versão atual: 5.0.0 (estável) · prévia: 5.4.1-beta (<code>@beta</code>)</strong> · <a href="https://github.com/nathanramorim/forge-sdd/blob/main/sdd/releases/history.md">veja as novidades</a> · <a href="https://github.com/nathanramorim/forge-sdd/blob/main/docs/atualizar.md">como atualizar</a></p>

<p align="center">
  <a href="https://forge-sdd.org">Site oficial</a> ·
  <a href="https://github.com/nathanramorim/forge-sdd/blob/main/docs/comandos.md">Comandos</a> ·
  <a href="https://github.com/nathanramorim/forge-sdd/blob/main/docs/pipeline.md">Pipeline</a> ·
  <a href="https://github.com/nathanramorim/forge-sdd/blob/main/docs/metodologia-sdd.md">Metodologia</a>
</p>

---

## O que é

Quando você trabalha com uma IA, precisa repetir as mesmas instruções a cada conversa: como o projeto é organizado, quais regras seguir, o que já foi decidido.

O **forge-sdd** resolve isso. Ele instala no seu projeto um conjunto de regras, comandos e agentes de IA que trabalham em etapas e lembram do que importa. Você conversa, planeja e aprova. A IA constrói e outra IA confere o resultado.

## Como funciona

Você usa três sessões de IA ao mesmo tempo:

| Sessão | O que faz |
|---|---|
| **1. Discovery** | É onde você conversa e planeja a ideia. |
| **2. Builder** | Constrói em paralelo e abre o PR. |
| **3. Reviewer** | Confere as regras e as decisões, e devolve com comentários (até 3 vezes). |

Quando o PR está conforme, você é avisado na sessão de Discovery e faz a aprovação final.

## Por que usar

| | |
|---|---|
| 🧠 **A IA lembra do projeto** | Regras e decisões ficam em arquivos do projeto, não na sua cabeça. |
| 🔍 **Revisão independente** | Quem confere não é quem construiu. |
| 🔁 **Uma fonte para vários agentes** | Claude, Gemini, Copilot e Codex leem as mesmas regras. |
| 🛡️ **Você decide** | Nada é entregue sem a sua aprovação final. |

## Antes de começar

- **Node.js** (para instalar pelo npm).
- Pelo menos um agente de IA: **Claude Code**, **Gemini**, **Copilot** ou **Codex**.
- Opcional: **tmux**, para ver as três sessões numa tela só.

## Instalação

```bash
npm install -g @nathanramorim/forge-sdd
forge init
```

Prefere não instalar? Use o `npx`:

```bash
npx @nathanramorim/forge-sdd@latest init
```

O pipeline de três sessões já vem na versão estável. Para já instalar a próxima prévia, use `@beta`.

## Como usar

**1. Comece o pipeline.** Rode `forge` e escolha *Pipeline multi-sessão → Iniciar as 3 sessões*. O menu pergunta qual agente roda em cada sessão e lembra da sua escolha.

**2. Alinhe o projeto.** Em projetos novos, comece com `/constitution`. Ele registra a missão, a stack e as decisões antes da primeira feature. Para saber se o projeto está pronto, rode `forge brief --check`; sem `--check`, `forge brief` imprime o resumo das decisões.

**3. Planeje e construa.** Na sessão Discovery:

| Comando | Para que serve |
|---|---|
| `/discovery <ideia>` | Planejar uma ideia |
| `/split-features` | Dividir o plano em tarefas para o Builder |
| `/implementar <feature>` | Construir uma feature |
| `/revisar` | Conferir o resultado |
| `/status` | Ver o andamento e o próximo passo |
| `/tutorial` | Aprender o ciclo com um exemplo |

Veja todos em [docs/comandos.md](https://github.com/nathanramorim/forge-sdd/blob/main/docs/comandos.md).

## Guias

- [Pipeline multi-sessão](https://github.com/nathanramorim/forge-sdd/blob/main/docs/pipeline.md)
- [Metodologia SDD](https://github.com/nathanramorim/forge-sdd/blob/main/docs/metodologia-sdd.md)
- [Arquitetura e fluxo](https://github.com/nathanramorim/forge-sdd/blob/main/docs/arquitetura-e-fluxo-forge-sdd.md)
- [Skills](https://github.com/nathanramorim/forge-sdd/blob/main/docs/skills.md)
- [Telemetria e métricas](https://github.com/nathanramorim/forge-sdd/blob/main/docs/telemetria.md)

## Privacidade

A telemetria é opcional e fica no seu projeto. No modo `forge worker --raw`, a saída aparece sem máscara de segredos; use com cuidado.

## Versões

| Versão | Novidades |
|---|---|
| **5.4.1-beta** | Prévia (`@beta`): o `forge init` virou um assistente em páginas, uma pergunta por tela, com resumo antes de gravar e a pergunta de como o projeto está organizado (um projeto, monorepo ou vários repositórios, com o detectado já marcado); o "Iniciar esteira" e o `forge doctor` falam em frases simples (Conversa, Construção e Revisão); o perfil do Copilot CLI usa flags confirmadas, com saída em JSON, modelo e esforço. Rode `forge update`; se você editou o perfil `copilot`, confira o aviso do `--no-custom-instructions`. |
| **5.4.0-beta** | Prévia (`@beta`): a esteira anda sozinha e só o dono mescla (o orquestrador roteia pela tabela, guarda as delegações, confere a entrega e respeita o WIP humano; o condutor em segundo plano faz a fila andar e, no modo `no-fim`, leva as tasks até um PR final revisado); aprovar a spec é mesclar o PR dela; módulos externos opcionais; `forge estimar` com a faixa de tokens por papel e por feature; fatias verticais no split, no plano e no Reviewer. Rode `forge update` e mescle as specs aprovadas só em branch. |
| **5.3.6-beta** | Prévia (`@beta`): o `forge status` já vem atualizado (reconcilia com o GitHub, separa o backlog e sugere o `/archive` das entregues); um critério só de "concluída"; reconciliação pelo título; `forge queue merged` aceita estado defasado; archive honesto no progress-log. |
| **5.3.5-beta** | Prévia (`@beta`): uma versão do forge em todas as janelas (o `forge up` recusa janelas de outra versão e ganha `--reiniciar`; a fila recusa ser regravada por um forge mais antigo; o `forge doctor --harness` mostra a versão de cada worker); o `forge update` mostra o que rodar na versão nova; o release exige a seção da versão no guia de atualização. Feche as janelas antigas antes de atualizar. |
| **5.3.4-beta** | Prévia (`@beta`): a fila sabe quando o PR foi mesclado (`forge queue merged` e `forge queue reconcile`) e só o merge libera a dependente; achado repetido vira lição sozinho e, na terceira feature, skill proposta; o `forge gate` confere o template do PR, o `history.md` e as instruções raiz; o `forge context` traz as lições das regras. Use o mesmo binário em todas as janelas e rode `forge queue reconcile` uma vez depois de atualizar. |
| **5.3.3-beta** | Prévia (`@beta`): o agente executa sozinho o que não precisa de você (sobe o worker, roda o gate, abre o PR em draft), o `/implementar` pergunta uma vez e roda em paralelo com a opção de feature inteira, o `forge up` e o `forge doctor` conferem o `gh` e o push antes de abrir as janelas, o terminal volta a ser escolhido em Configurações e o lock da iniciativa não tem mais dois donos. |
| **5.3.2-beta** | Prévia (`@beta`): o `forge up` faz a pergunta dos worktrees uma vez só e deixa abrir com a configuração salva, a limpeza de worktrees só oferece worktree de verdade (também pelo `/limpar-worktrees` no chat e por `forge pipeline worktree gc --remover`), sem tmux as sessões abrem sem aviso e o `gh` substitui o MCP do git (o forge confere o `gh` e oferece instalar, com confirmação). |
| **5.3.1-beta** | Prévia (`@beta`): regras de frontend e UX para projetos com interface, "Aprovação da spec" no lugar de "Gate 1", o portão passa a cobrar o plano da iniciativa (`P-26`), o parecer da revisão pode ser registrado fora do pipeline (`forge queue review --head`) e a atualização deixa de dizer que você editou uma rule que ninguém editou. Leia os avisos nas notas antes de atualizar. |
| **5.3.0-beta** | Prévia (`@beta`): no Windows, o diagnóstico deixa de reprovar o parecer da Governança e de marcar as rules como editadas por causa da quebra de linha (CRLF); o `forge update` grava um `.gitattributes` que mantém os arquivos do forge em LF. |
| **5.2.3-beta** | Prévia (`@beta`): projeto novo ou atualizado passa no diagnóstico do início de sessão do Claude Code; acabou o erro ao abrir. |
| **5.2.2-beta** | Prévia (`@beta`): o script da barreira de PR copiado à mão passa a ser atualizado pelo `forge update`, e o aviso ao abrir o Claude Code mostra o que está errado. |
| **5.2.1-beta** | Prévia (`@beta`): a atualização de projetos 5.0 passa a funcionar de ponta a ponta. `forge update --dry-run` mostra o plano, o que você editou é preservado (a versão nova vem num `.novo.md`) e a Constituição ganha os campos novos por acréscimo. |
| **5.2.0-beta** | Prévia (`@beta`, fora da `main`): o CI só roda quando o PR sai do draft, a revisão acontece em dois pontos (spec e feature), cada feature tem branch e PR em draft, e `gh pr ready`/`merge` exigem parecer do commit atual. `/upgrade-sdd` leva a política aos projetos existentes. |
| **5.0.0** | Edição Missões: wiki Get Started com prompts prontos para IA e modo Hub, PR aberto sozinho quando a revisão dá conforme, limpeza de worktrees ociosos e revisão dos artefatos da spec sem sair da conversa. |
| **4.8.0** | Versão estável do painel interativo: stream de chat nos workers, fila com abas e drill-down, popup no tmux e fila que acompanha a aprovação do Reviewer. |
| **4.6.x** | Comando único `forge`, painel vivo executivo e tokens por janela com reset suave. |
| **4.2.0-beta** | Pipeline multi-sessão: Discovery, Builder e Reviewer trabalhando juntos. |
| **3.0.0-beta** | *(histórico, obsoleto como fluxo)* Esteira de 5 especialistas, portão de governança (A/B/C), regras por ID e auto-skills. O fluxo atual são 3 sessões. |
| **2.2.0-beta** | Regras e comandos compartilhados em `.agents/`, uma fonte para vários agentes. |
| **2.0.0-beta** | Versão enxuta: telemetria confiável, `lessons.md` e um fluxo único em `sdd/FLOW.md`. |

Histórico completo: [sdd/releases/history.md](https://github.com/nathanramorim/forge-sdd/blob/main/sdd/releases/history.md).

## Contribuir

Veja o [guia de contribuição](https://github.com/nathanramorim/forge-sdd/blob/main/CONTRIBUTING.md).

## Licença

[MIT](https://github.com/nathanramorim/forge-sdd/blob/main/LICENSE)
