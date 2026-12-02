# Comando: discovery

**Uso:** `/discovery <descrição da demanda>`.

1. **Brief primeiro:** rode `forge brief` no início; se o estado for `rascunho`, proponha `/constitution` antes de qualquer spec. Inspecione `forge status`: se houver tasks em `queued` ou `review_pending`, recomende priorizar o handoff para a esteira (Builder/Reviewer).
2. **Clarify:** aplique `sdd/memory/clarify.md`.
3. **ID e branch da spec (`FLX-02`, Regra 15, ADR-0022):** rode `forge next-id` e crie a branch `feat/<id>-<nome>`, **a partir da principal** (pergunte a branch de partida, padrão `main`; se já existir branch da iniciativa, pergunte se retoma). Esta branch carrega **só a spec**; ela não é a branch da construção — o Builder abre uma branch por feature depois do split.
4. **ADRs e rules:** antes de propor qualquer coisa, leia as ADRs e as rules aplicáveis ao tema; cite as decisões aplicadas na spec; ADR depreciada ou substituída não vale como base.
5. **Produto (`discovery.md`):** problema, para quem, jornada, regras de negócio, escopo (dentro e fora) e riscos.
6. **Arquitetura (`criteria.md`):** restrições citando IDs da Constitution; seções `Modelo do módulo`, `Decisões do projeto aplicadas`, `O que já existe` (tabela `Procurei | Onde | Achei | Decisão | Justificativa`) e `Dependências novas`; diagramas C4 em Mermaid (contexto, contêineres e sequência) e critérios de aceitação executáveis.
7. **Plano (`plan.md`):** fatias verticais (limite de 7 tasks por onda), dependências, paralelismo, rules/IDs por task e a seção `Fatias e validação`.
8. **Estado:** crie `status.md` (até 1 KB) com `Status`, `Próximo passo` e `A confirmar`.
9. Se `Nível de Linguagem` na Constitution for `iniciante`, explique C4 e critério de aceitação com exemplos simples, sem alterar os critérios.
10. **Telemetria:** `forge session record --sessao spec --feature "sdd/discovery/<id>-<nome>/discovery.md" --tokens-input <N> --tokens-output <N> --outcome approved --criterio-atendido=true --files-touched <lista>`. Nunca passe zeros: se não souber os tokens, omita as flags (o CLI vai estimar). Com o Claude, acrescente `--transcricao auto` e omita as flags de tokens: o CLI lê os contadores reais da transcrição (`medicao: real`); com falha, estima e avisa. Outros agentes seguem sem a flag.

**Issue/card (antes da Aprovação da spec):** rode `forge queue card --feature <id>-<nome>` (o `--dry-run` só mostra). Gestor desligado (padrão, `create_on_conception` ausente): nada a fazer, em silêncio. GitHub: cria ou reaproveita a issue e grava `card-evidence.json`. Gestor por MCP ativo em `sdd/memory/mcps.md`: crie o card com a ferramenta do MCP e registre com `--provider <p> --id <id> --url <https>`. Falha externa vira aviso, nunca bloqueia a spec. O `Dispatch` lê a evidência e o módulo `project` recebe o evento `spec.aberta`.

**Visualizar artefatos (antes da Aprovação da spec)**

Use AskUserQuestion com as opções:
- "Abrir pasta no Finder" → `open sdd/discovery/<id>-<nome>/`
- "Abrir no VS Code" → verifique `command -v code && code sdd/discovery/<id>-<nome>/` (fallback: Finder se VS Code ausente)
- "Ver lista dos arquivos" → liste os arquivos em `sdd/discovery/<id>-<nome>/`
- "Pular"

Execute a ação escolhida. Consulte `sdd/memory/clarify.md` → seção "Visualização pós-spec" para comportamento detalhado (macOS-only, fallbacks).
11. **Aprovação da spec (`FLX-01`):** antes do menu final, rode `forge estimar <id>-<nome>` (grava `estimativa.md`) e mostre uma linha com o total e o rótulo, incluindo `soma simples das faixas, não é intervalo de confiança` e quantas features ficaram sem estimativa. Depois, abra o PR da spec em draft; aprovar é o dono marcar pronto e mesclar na principal (o agente não mescla), e só então sugira `/split-features`. Em modo pipeline (existe `.forge/config/forge.json`) esta sessão nunca constrói: o `/split-features` termina entregando ao Builder. Rode `forge gate --spec <criteria.md>` antes de submeter e após o marcador.

## PR da spec em draft e a volta à principal (ADR-0022, RN-1)

A spec **não fica amarrada numa branch de iniciativa** até a implementação acabar. O ciclo dela é:

1. **Abra o PR da spec em draft**, logo depois de escrever os artefatos:
   ```bash
   git add sdd/discovery/<id>-<nome> && git commit -m "docs(<id>): spec da iniciativa <nome>"
   git push -u origin feat/<id>-<nome>
   gh pr create --draft --base main --head feat/<id>-<nome> --fill
   ```
   O PR nasce **sempre em draft** (`RN-7`); em draft o CI não roda.
2. **Grave o sinal** `spec-para-revisao` no `status.md` (o Reviewer só é acionado por ele) — `RN-4`.
3. **Conferência 1** (`RN-3`): o Reviewer confere **só o julgamento** — spec contra ADRs, rules, Constituição e padrão. O determinístico (`forge gate`) já rodou local.
4. **O dono mescla o PR** (`FLX-01`): a Aprovação da spec é o merge dele. O PR nasce em draft com a linha `Aprovação da spec: aprovada (vale com o merge deste PR pelo dono)` no `status.md`; ela só vale lida da principal. O dono lê, marca pronto e mescla, inclusive em lote; você não marca pronto nem mescla. Com VCS `nenhum`, o merge é local, dele.
   - Pedido de ajuste: o dono comenta no PR; corrija no mesmo PR e repita o sinal `spec-para-revisao`.
5. **Depois do merge**, a construção começa da principal: o `/split-features` (do Builder) fatia o `plan.md` aprovado.

> **Por que dois PRs e não um:** o PR da spec é documentação e volta cedo; o PR de cada feature carrega código e só sai do draft depois da Conferência 2. Nenhum PR vive em draft "até o fim" — `RN-1`.

**Nunca** crie aqui a branch de construção (`feat/<id>-<nome>-<sid>`): ela é do Builder, uma por feature do split, cada uma com o seu PR em draft.
