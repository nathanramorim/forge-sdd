# Guia de atualização

O que fazer, versão por versão, para atualizar o forge num projeto que já usa a esteira. As novidades completas estão em [`sdd/releases/history.md`](../sdd/releases/history.md); aqui ficam só os passos.

## Em toda atualização

1. **Feche as sessões abertas.** Feche as janelas do `forge up` (Discovery, Builder e Reviewer) e os workers em segundo plano. No tmux: `tmux kill-session -t <sessão do projeto>`. Sessões e workers precisam usar o mesmo binário; a partir da 5.3.5-beta, se sobrar sessão ou worker de outra versão, `forge up --reiniciar` fecha tudo e abre de novo com a versão atual.
2. **Instale a versão nova:**
   ```bash
   npm install -g @nathanramorim/forge-sdd@beta   # prévia
   npm install -g @nathanramorim/forge-sdd        # estável
   forge version
   ```
3. **Apague os binários antigos do cache**, para nenhuma janela abrir uma versão anterior: `~/.cache/forge-sdd/<versão-antiga>/` (no macOS e no Linux; no Windows, `%USERPROFILE%\AppData\Local\forge-sdd\<versão-antiga>\`; com `XDG_CACHE_HOME` definido, `$XDG_CACHE_HOME/forge-sdd/`).
4. **Atualize cada projeto:** `forge update` na raiz do projeto (ou `/upgrade-sdd` no chat). Arquivo que você editou não é sobrescrito: o novo fica ao lado, com `.novo` no nome, para você revisar.
5. **Confira:** `forge doctor`.

Depois, faça os passos da versão de destino e de todas as versões entre a sua e ela, da mais antiga para a mais nova.

## 5.4.1-beta

**Depois de atualizar, em cada projeto:**

- **Atualize os arquivos do forge** (skills, perfil do Copilot no `forge.json`): veja a prévia e depois grave.
  ```bash
  forge update --dry-run
  forge update
  forge doctor --harness
  ```

**Cuidados:**

- **Perfil `copilot` editado por você não é migrado.** O perfil igual ao padrão antigo vira o novo sozinho; o que você editou fica como está, e o menu e o `forge up` avisam quando falta `--no-custom-instructions`. Acrescente a flag ao seu perfil se quiser que o worker não leia as instruções do projeto.
- **O Copilot CLI pelo npm exige Node.js 22 ou mais novo.**
- **O `forge init` interativo pergunta menos.** Rust e MongoDB saem da lista do assistente, e telemetria, nomenclatura, idioma e banco ficam no padrão; tudo segue valendo pelas flags (`--stack`, `--db`, `--no-telemetry`, `--naming-convention`, `--lang`). Projetos já instalados não mudam.

## 5.4.0-beta

**Depois de atualizar, em cada projeto:**

- **Atualize os arquivos do forge** (rules, references do orquestrador, barreira de PR e Constituição): veja a prévia e depois grave.
  ```bash
  forge update --dry-run
  forge update
  forge doctor --harness
  ```
- **Mescle o PR das specs que ainda estão só numa branch.** A partir desta versão, o Builder só começa com a Aprovação da spec na branch principal: spec ou fix aprovado numa branch, na `queue.json` ou num parecer não entra mais na fila.

**Cuidados:**

- **Nenhum agente mescla na principal.** A barreira de PR recusa `gh pr merge`, push e merge na principal vindos do agente. Mescle você, ou libere um PR de feature para o agente com `forge liberar-merge <pr>` no seu terminal (vale uma mescla, por 24 h, e cai se o HEAD mudar).
- **Modo `no-fim` (esteira fluida):** só grave `Modo de revisão humana = no-fim` (com `Início automático do Builder = local`) depois de atualizar; um binário anterior à 5.4.0-beta recusa o valor sem avisar. O valor só vale lido da principal, depois do merge.
- **Módulos externos são opcionais:** sem módulo na Constituição, nada muda no `--help`, no `doctor` nem nos comandos.

## 5.3.6-beta

**Depois de atualizar, em cada projeto:**

- **Rode o status uma vez na raiz principal** (não num worktree). Ele consulta o GitHub e marca como `merged` as tasks com PR mesclado:
  ```bash
  forge status
  git status   # a fila alterada fica sem commit: inclua no próximo PR
  ```
  Sem `gh` ou sem rede, ele só avisa e não grava. Para olhar sem consultar: `forge status --sem-reconciliar`.
- **Arquive o que ficou entregue**, se o status sugerir `rode /archive`:
  ```bash
  forge archive --concluidas --dry-run   # mostra o que vai mover
  forge archive --concluidas
  ```
  Fix em rascunho (sem aprovação) vai junto para `sdd/archive`, com aviso; retome com `/novo-fix` se ainda valer.
- **Confira os avisos novos:** `forge doctor --harness`.

**Cuidados:**

- **`arquivada-sem-mover` no doctor:** o `progress-log.md` diz "arquivada", mas a pasta segue em `sdd/discovery` (linha escrita à mão em versões anteriores). Arquive de fato com `forge archive --initiative <id>` ou apague a linha à mão.
- **Task entregue que o status não reconhece** (PR sem o número da task na branch nem no título): marque com `forge queue merged <task> --pr <n>`, que agora aceita também `queued`, `review_pending`, `completed` e `done`, com aviso.

## 5.3.5-beta

**Antes de atualizar:** feche as janelas e os workers abertos por versões anteriores (passo 1). Nenhum binário até a 5.3.4 respeita a guarda nova da fila: os da 5.3.1 à 5.3.3 podem apagar os campos `pr` e `merged_at` ao regravar o `queue.json`, e a 5.3.4 apaga o campo novo `escrito_por`.

**Depois de atualizar:**

- **Use o mesmo binário em todas as janelas.** Se o `forge up` recusar abrir porque há sessão ou worker de outra versão, reinicie tudo com a versão atual:
  ```bash
  forge up --reiniciar
  ```
- **Feche à mão os workers que o `--reiniciar` listar.** Ele fecha a sessão tmux do projeto e encerra só os workers registrados (os abertos pela 5.3.5 ou mais nova). Os workers sem registro, abertos por versões anteriores, ficam abertos: ele mostra o PID e o comando de cada um e sai com erro. Feche essas janelas (ou rode `kill <pid>` em cada PID listado) e rode `forge up` de novo.
- **Confira a versão de cada worker do projeto:**
  ```bash
  forge doctor --harness
  ```

**Cuidados:**

- **Worker mais antigo para sem gravar.** Um comando 5.3.5 ou mais novo não regrava uma fila gravada por versão mais nova: ele para sem gravar e pede para atualizar o forge.
- **Aviso do cache do npm.** O launcher do npm avisa uma vez quando há binários de outras versões no cache (`~/.cache/forge-sdd/`) e lembra do `forge up --reiniciar`. Ele não apaga nada; apagar as pastas antigas à mão (passo 3) continua opcional.
- **Relógio do sistema ajustado.** No Linux, se o relógio pular mais de 10 s depois que um worker começou (ajuste do NTP, WSL voltando da suspensão), o forge pode deixar de reconhecê-lo pelo registro e o `forge up` recusar sem motivo. Rode `forge up --reiniciar`; nada é encerrado por engano.
- No modo por feature (`state/`), um binário anterior à 5.3.5 deixa de ler a fila depois que a 5.3.5 grava nela (erro `unknown field "escrito_por"`); voltar a uma versão anterior exige editar esses arquivos à mão.

## 5.3.4-beta

**Rode uma vez, em cada projeto:**

```bash
forge queue reconcile --dry-run   # mostra o que vai mudar
forge queue reconcile             # grava
```

A fila passou a registrar o merge (status `merged`), e só o merge libera uma task dependente. Sem a reconciliação, tasks antigas já mescladas que estão como `approved` seguram as dependentes. O comando consulta o GitHub pelo `gh`; sem `gh` ou sem rede, a fila não muda e sai só um aviso.

**Cuidados:**

- **Mesmo binário em todas as janelas.** Um binário anterior apaga os campos novos da fila (`pr` e `merged_at`) ao regravar o `queue.json` e pode fazer uma task `merged` voltar de status. Faça os passos 1 e 3 de "Em toda atualização".
- **Task que a reconciliação não reconhece** (por exemplo, quando a branch não tem o número da task) continua como estava. Marque à mão: `forge queue merged <task> --pr <número do PR>` (o comando só aceita task `approved`; uma task em outro status precisa primeiro do parecer registrado).
- **Daqui em diante, depois de cada merge:** `forge queue merged <tasks> --pr <n>`. O agente já faz isso sozinho pelo `/implementar`.

## 5.3.3-beta

**Antes de atualizar:** encerre os coordenadores e workers (passo 1). Um binário antigo não respeita a guarda nova do lock da iniciativa.

**Depois de atualizar:**

- **Confira o GitHub do jeito que as janelas usam:** o "Abrir" do menu e o `forge up` agora param se o `gh` estiver sem login ou se o push for negado (sem rede, só avisam).
  ```bash
  gh auth status
  gh auth setup-git              # o git passa a usar o login do gh
  gh auth refresh -s workflow    # só se o projeto mexe em .github/workflows/
  ```
- **Quer abrir as sessões no tmux?** Escolha no menu: Configurações, "Onde abrir as sessões", "tmux (3 painéis)". O padrão continua sendo janelas do sistema.
- **Windows:** a correção do lock foi compilada para Windows, mas os testes dela rodaram só em Linux e macOS. Se algo travar no lock, avise.

## 5.3.2-beta

**Depois de atualizar:**

- **`mcp.json`:** o MCP do git saiu. O `forge update` tira a entrada `git` do `.vscode/mcp.json` e do `.gemini/mcp.json` se o arquivo estiver como o forge publicou. Se você editou o arquivo, ele fica como está e aparece um `mcp.novo.json` ao lado: compare e apague o que sobrar.
- **Instale o `gh`, se ainda não tem.** O `forge init`, o `forge update` e o `forge doctor` oferecem instalar (com a sua confirmação). No Debian e no Ubuntu, prefira o repositório oficial do GitHub CLI: <https://github.com/cli/cli/blob/trunk/docs/install_linux.md>.
- **Worktrees ociosos:** `forge worker` e `forge inbox` não perguntam mais. Para limpar: `/limpar-worktrees` no chat, o item "Limpar worktrees ociosos" no menu ou `forge pipeline worktree gc`.
