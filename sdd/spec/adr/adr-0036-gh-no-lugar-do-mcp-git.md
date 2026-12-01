# ADR-0036: `gh` no lugar do MCP do git

- **Data:** 2026-11-30
- **Status:** `aceito` (decisão do dono D-d no fix-97-02, adendo de 30/11/2026; vale com o merge do PR da feat-97-08 pelo dono)
- **Regras afetadas (IDs da constitution):** `Nenhuma` (nenhum ID criado, alterado ou removido; aplica `SEG-02`, `SEG-03`, `SEG-05` e `ARQ-05`)
- **Autor / Responsável:** Builder (feat-97-08), dono do projeto
- **Relação:** convive com a ADR-0026 (D-4 continua: o tmux nunca é instalado pelo forge, só o comando é mostrado).

## Contexto
Todo projeto recebia o servidor MCP `git` (`uvx mcp-server-git`) nos dois `mcp.json` (Copilot e Gemini). Ele exige o `uv` e repete o que o `git` e o `gh` já fazem pelo terminal. As skills mandam usar o `gh` (`gh pr create --draft`, `gh pr ready`, `gh pr diff`), e nada conferia se ele estava instalado e autenticado. O dono, no adendo do fix-97-02: "mcp do git do forge não precisa, melhor pré-instalar o cli do github e usar ele."

## Opções Consideradas
1. **Manter o MCP do git:** nada muda; segue exigindo o `uv` e sem conferir o `gh`.
2. **Tirar o MCP e só avisar sobre o `gh`:** simples, mas a pessoa ainda precisa descobrir o comando.
3. **Tirar o MCP, conferir o `gh` e oferecer instalar com confirmação:** o forge roda o gerenciador de pacotes só depois do sim.
4. **Instalar o `gh` sozinho:** contraria a decisão do dono e o `SEG-02`.

## Decisão
Opção 3.
- **D-1** Os templates não trazem mais o servidor `git`; o `context7` continua. As instruções orientam o `gh` para PR, issue e checks e o `git` pelo terminal.
- **D-2** O `forge init`, o `forge update` e o `forge doctor` conferem o `gh` e o `gh auth status` quando o VCS da Constituição é `github`. A saída do `gh auth status` (conta, escopos do token) nunca é impressa (`SEG-05`).
- **D-3** Faltando o `gh`, o forge mostra o comando do gerenciador do sistema (`brew`, `apt-get`, `dnf`, `pacman`, `apk`, `zypper` ou `winget`, com `sudo` quando precisa) e pergunta "Instalar o gh agora com `<comando>`?". Só roda o comando, como argv sem shell (`SEG-03`), depois do sim. Sem terminal interativo, com `--yes` ou com `--dry-run`, só avisa (`ARQ-05`). O `doctor --harness` e o `--json` não conferem nem oferecem nada.
- **D-4** O login (`gh auth login`) nunca é feito pelo forge; ele só orienta.
- **D-5** Os dois `mcp.json` passam a ser arquivos gerenciados (mesmo caminho das rules `sdd-*`, fix-118-05): igual por sha256 em LF a um texto que o forge publicou, o arquivo é atualizado e perde a entrada `git`; editado, fica como está, com aviso e `mcp.novo.json` ao lado (`SEG-02`). Link simbólico nunca é adotado.
- **D-6** O instalador mora em `internal/ferramentas` (`InstallPlan`, `Oferecer`, `Autenticado`), um dono para binários do sistema (`DUP-01`). O tmux usa a mesma tabela, mas só o comando é mostrado (ADR-0026 D-4).

## Consequências
- Projeto novo não precisa mais do `uv` por causa do MCP; o `uv` segue para o hook do `pr_guard`.
- O `sdd/memory/mcps.md` dos projetos existentes é do usuário e não é reescrito; a linha `git` que sobrar é inofensiva.
- A flag `forge session record --git-calls` e o campo `git_calls` continuam, agora contando chamadas ao `git` ou ao `gh`.
