# ADR-0034: Sessões sob demanda, orquestrador e nomes por projeto

- **Data:** 2026-11-29
- **Status:** `aceito` (aprovado pelo dono em 29/11/2026, Aprovação da spec da iniciativa 126)
- **Regras afetadas (IDs da constitution):** `ARQ-05`, `SEG-01`, `SEG-02`, `SEG-06`, `FLX-05`, `FLX-08` (nenhum ID criado ou alterado; `ARQ-06` não ganha subcomando raiz)
- **Autor / Responsável:** Discovery (iniciativa 126), dono do projeto

## Contexto
O `forge up` abre três sessões com nomes fixos (`forge-discovery`, `forge-builder`, `forge-reviewer`), no mesmo diretório, haja ou não trabalho. O dono precisa escolher a janela certa, projetos diferentes ficam indistinguíveis e cada sessão sobe seus servidores MCP.

## Opções Consideradas
1. **Manter três sessões e só renomear:** simples; não atende à entrada única nem à subida sob demanda.
2. **Subagentes dentro de uma sessão de chat** (104, 107): bom no chat; não dá sessões separadas e depende da ferramenta.
3. **Orquestrador interativo, demais papéis como workers por fila, abertos por um condutor em Go:** reusa barramento, lease e perfis; funciona com qualquer CLI headless; o orquestrador não é avisado enquanto está ocioso.

## Decisão
Opção 3.
- **D-1** `forge up` abre o orquestrador e o condutor. `--todas` mantém o comportamento de abrir tudo por uma versão menor.
- **D-2** Discovery, Builder e Reviewer são workers do barramento, um por papel por projeto, abertos quando há job elegível e encerrados por ociosidade. A Discovery passa a ter fila própria; perguntas dela voltam ao orquestrador.
- **D-3** O orquestrador conversa, roteia e pergunta; não escreve arquivo versionado (`SEG-06`). Quem avança estados é o Go (ADR-0004).
- **D-4** Nomes `<slug>-<papel>`; `<slug>-<6 hex>-<papel>` só em colisão. O slug sai de `project` no `sdd/.sddrc` ou da pasta, com até 40 caracteres.
- **D-5** Para detectar colisão, o Forge grava um registro `slug -> raiz do projeto` na pasta de configuração do usuário. É a única escrita fora do projeto desta decisão: sem código, segredo ou configuração de agente, gravação atômica, nunca em `--dry-run`. Registro ilegível ou sem permissão resulta em nome com sufixo e aviso. Registro cuja pasta não existe mais é liberado.
- **D-6** Isolamento: filas, presença e estado só sob a raiz do próprio projeto; nenhum envio por título de janela ou nome de processo.
- **D-7** Um escritor por cópia de trabalho: papéis que escrevem usam worktree próprio com lock (ADR-0016).
- **D-8** Transição: `forge-*` continua aceito em `--name`; job em andamento com lease de nome antigo conta como sessão viva e vence normalmente; o inbox antigo continua lido; o nome da sessão tmux (`forge-<projeto>-<hash>`) não muda.
- **D-9** MCP por papel pelo `forge.json`, garantido só onde a CLI permite restringir.
- **Relação:** estende ADR-0004 e 0005; mantém 0006, 0008 e 0026 quando o tmux está ativo; cumpre o executor "sessão" que a iniciativa 107 deixava como fallback.

## Consequências
- **Positivas:** menos processos e tokens ociosos, uma entrada, nomes legíveis, projetos isolados, estado recuperável.
- **Negativas / Trade-offs:** mais um processo (condutor); registro fora do projeto; a Discovery deixa de ser conversa direta; o orquestrador ocioso depende de notificação para chamar o dono.
- **Ações de acompanhamento:** conferir em máquina real a abertura sob demanda por sistema; verificar a restrição de MCP nas CLIs além do `claude`; atualizar `docs/pipeline.md`, que ainda descreve o tmux como padrão.
