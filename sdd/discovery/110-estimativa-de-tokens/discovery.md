# Discovery — 110 Régua de estimativa de tokens (previsibilidade de consumo por iniciativa e por feature)

Aprovação da spec: aprovada em 02/12/2026, pelo dono (mensagem no chat: "pode iniciar… conforme proposto")

**Decisões aprovadas em 02/12/2026** (seção "Atualização de 02/12/2026", abaixo): 1 v0 no core, não módulo; 2 comando próprio `forge estimar`; 3 ler os contadores reais da transcrição do Claude Code; 4 conferir a fonte do limite semanal antes da feat-110-05, que fica fora da fila por enquanto; 5 meta de acerto contada em 15 features. Elas substituem as decisões 1 e 5 de 20/11 e o "sem flag nova" da decisão 3.

## Pedido do dono (20/11/2026, chat)
Um plugin/módulo que, **já na Discovery**, estime quantos tokens custa executar a iniciativa e cada feature que sai do `/split-features`, com base na **média** das iniciativas já feitas, dizendo **qual agente, qual modelo e qual ferramenta**. Nasce como **módulo separado da 109** (repositório novo, privado por padrão, decisão aberta), com README (readme-studio, plano mostrado antes de gravar), diagramas (diagram-studio) e o forge-sdd estável mais recente instalado e configurado (`forge-sdd init`). **Nada foi criado**: nem repositório, nem código.

## ID
Conferido em 20/11/2026: `ls sdd/discovery | grep -E '^11'` vazio; `git branch -r | grep -E '/(feat|fix)/1[01][0-9]'` mostra 105 a 109 e nenhuma 110; `git worktree list` sem outra 110. O `#110` do GitHub é um PR (bump da LP), não iniciativa. Depois de criada a branch, `forge next-id` devolveu 111, porque conta o nome da própria branch; é esperado.

## Clarify
Sem pergunta antes de escrever: o pedido traz forma, fronteira e restrições. As lacunas viraram as decisões da seção abaixo.

**Gate 1 aprovado em 2026-11-20 (completo): o dono aceitou a recomendação de cada decisão abaixo.** Decisões: leitura direta na v0, eventos e `tool` depois da 109, metas de acurácia, repositório privado, módulo mais skill fina.

## Descrição de negócio (obrigatória em toda spec nova)
Hoje o dono só descobre quanto uma iniciativa consumiu depois de gasto. A régua mostra, antes do Gate 1 e antes de cada feature começar, uma **faixa** de tokens (e, se o dono mantiver uma tabela de preços, de dinheiro), com o agente, o modelo e a ferramenta que a história sugere. Ganho: o dono decide escopo e modelo com previsibilidade, e a esteira passa a medir o próprio erro e a melhorar. Regra de honestidade: a régua nunca finge precisão; mostra o tamanho da amostra e diz "sem estimativa" quando não há dado.

## Problema
O forge-sdd grava telemetria, mas ela é pouco usada para prever: tokens vazios, modelo vazio, nenhuma sessão de Discovery medida e nenhum campo de ferramenta (números abaixo). Sem dado, uma "média de todas as iniciativas" seria inventada.

## Para quem
Nathan (dono: orçamento, escolha de modelo, Gate 1) e, depois, qualquer usuário do forge-sdd que instale o módulo.

## Evidência: que dados de consumo existem (medido em `origin/main` 8bd3a0a e no checkout principal)

**1. `sdd/.metrics/session-*.json`** (esquema `forge-sdd/metrics/1.0`, `internal/monitor/session_record.go`, gravado por `forge session record`, `cmd/forge-sdd/session.go`). Campos: `feature`, `phase`, `agent_path`, `tokens_input/output`, `turns`, `duration_seconds`, `model`, `files_touched`, `outcome`, `sdd_version`, opcionais `tokens_cache_read/creation`, `cost_usd_tabela`, `medicao` (`real|estimado|resumo`), `complexidade` (reservado).

| Medida em 97 arquivos | Valor |
|---|---|
| arquivos de sessão | 97 |
| com `tokens_input` e `tokens_output` zero | 88 |
| com tokens diferentes de zero | 9 |
| `medicao: real` | 0 (1 `estimado`; 96 sem o campo, que `SumUsage` conta como estimado) |
| com `model` vazio | 63 (modelos nomeados: 6 grafias, 34 arquivos) |
| com `agent_path` vazio | 35 |
| com tokens de cache | 0 |
| sessões cuja `feature` é `discovery.md` | 11; **com tokens: 0** |
| de versão 4.9.x ou posterior | 1 |

Os 9 valores diferentes de zero (por exemplo 6.800/2.400 e 48.000/9.500) parecem arredondados e **possivelmente declarados pelo agente, não verificado**. Soma por sessão (entrada+saída), 8 sem `medicao`: mín. 3.800, mediana 11.200, máx. 70.900, coeficiente de variação 0,92.

**2. Logs de job do pipeline** (`.forge/runtime/logs/*.log`, fora do git, só no checkout principal; `ParseJobUsage` em `internal/monitor/usage.go` soma os eventos `result` do stream-json do Claude): 46 logs, **25 com evento `result` real** (12 builder, 13 reviewer, 0 discovery). Entrada+saída por job: builder mín. 4.039, mediana 19.113, máx. 115.055; reviewer mín. 1.609, mediana 3.201, máx. 8.373. **Com cache** (leitura+criação) a ordem de grandeza muda: builder mediana 1.752.174, máx. 21.921.898; reviewer mediana 202.326. Modelos nos logs: `claude-sonnet-5-5` (14), `claude-sonnet-4-6` (10), `claude-opus-5-5` (6). A régua precisa **dizer qual definição de token usa** (entrada+saída ou com cache).

**3. Transcrições do Claude Code** (`~/.claude/projects/<slug>/*.jsonl`, fora do forge): 38 arquivos neste projeto; em 1 arquivo lido (só as chaves) cada mensagem traz `usage` (`input_tokens`, `output_tokens`, `cache_read_input_tokens`, `cache_creation_input_tokens`) e `model`. Cobrem sessões **interativas**, como a Discovery. **Formato interno do Claude Code, sem contrato: não verificado se é estável.**

**4. Variáveis explicativas (já existem, do lado da entrada):** 26 pastas de iniciativa na main, 21 com `queue.json` (90 itens: 70 `approved`, 14 `completed`, 3 `queued`, 3 `review_pending`), 125 specs de feature e 15 de fix (`git ls-tree -r --name-only origin/main | grep -E '^sdd/discovery/[^/]+/(features|fixes)/(feat|fix)-.*\.md$'`, separando por `feat-`/`fix-`; conferido em 21/11/2026; a 111 usa a mesma contagem); `discovery.md` de 0,5 a 7,9 KB nas iniciativas lidas; nº de critérios e de tasks no `plan.md`.

**5. Fora da main:** o bloco `spec` do fix-97-01 (`internal/monitor/spec_metrics.go`: tipo, bytes, seções, features_count) **existe só na branch de PR #131, aberto**; é dependência, não código existente.

**Conclusão do dado:** o lado "tamanho da spec" tem ~109 pontos; o lado "tokens gastos" tem **25 jobs reais (só builder e reviewer) e 0 de Discovery**, e eles não estão ligados à feature por chave estável (o nome do log leva o id do job). Uma estimativa **por papel** de builder e reviewer, com faixa larga e aviso, já é possível; **estimativa de Discovery e por tipo/feature não é defensável hoje** (n = 0 e n ≤ 12 por papel, variação de 28 vezes no builder).

**Ferramentas.** Perfis em `internal/config/forge_profiles.go`: Claude (`--output-format stream-json`), Gemini/`agy` (`-o stream-json`, **a confirmar**), Codex (`--json`, **a confirmar**), Copilot (sem saída estruturada). `ParseJobUsage` só entende o formato `result` do Claude; para as outras três não há leitor: **tokens reais só para Claude; as demais "não verificado"** e caem na estimativa por bytes (`EstimateTokensFromBytes`, ~4 bytes por token).

## Modelo da estimativa (começar simples)
- **Unidade:** tokens por sessão, por papel (`pm-architect`/Discovery, `planner`, `builder`, `reviewer`/governança), por tipo de feature (`codigo`, `doc`, `adr`, `rule`) e por iniciativa (soma).
- **Variáveis:** bytes da spec, nº de critérios, nº de tasks, tipo, linguagem, uso de subagentes, modelo, ferramenta.
- **Método:** 1) mediana e faixa p25–p75 por papel; 2) por papel e tipo quando houver amostra; 3) regressão só com dados suficientes (decisão futura). Média aritmética não é usada como única medida (cauda longa; CV 0,92).
- **Incerteza (proposta, a confirmar):** n < 5 por célula: "sem estimativa" e mostra o observado; 5 ≤ n < 15: "amostra pequena", mediana e mín–máx; n ≥ 15: mediana e p25–p75. O n aparece sempre.
- **Saída:** `forge estimar` imprime e grava `sdd/discovery/<id>/estimativa.md`: uma linha por feature (faixa, agente e modelo recomendados, ferramenta, n) e total da iniciativa.
- **Recomendação de modelo/agente:** começa descritiva ("o mais usado com `approved` nesse papel"); sem n suficiente diz "sem recomendação".
- **Dinheiro (opção):** o módulo **não embute preço**: lê `precos.json` editável pelo dono, com `atualizado_em`; sem o arquivo, só tokens. Precedente: `cost_usd_tabela` ("preço de tabela, não é fatura").

## Coleta que falta
| Lacuna | Existe hoje? | Proposta |
|---|---|---|
| tokens de Discovery | não (0 de 11) | ler a transcrição do Claude (módulo, "não verificado") ou registrar `real` no fim da sessão |
| modelo | campo existe, 63/97 vazio | preencher a partir do `result`/transcrição (módulo) |
| agente | `agent_path` existe, 35 vazio | idem |
| **ferramenta (claude/codex/gemini/copilot)** | **não existe** | campo novo (ver abaixo) |
| ligação job a feature | só por nome de log | usar `feature` + `phase` da sessão |
| tokens por feature | não | amostra futura via `feature` |

**Mínimo no core (se algo), sem mudar o core sem módulo (RN-1 da 109, byte a byte):** nada na v0; a v1 acrescenta **só aditivo**: campo opcional `tool` no JSON da sessão gerado pelo pipeline (que já conhece o perfil) e, no contrato de módulos, o evento `sessao.registrada`. Mudar as flags de `forge session record` altera `--help` e o golden: **decisão do dono**. O resto fica no módulo.

## Encaixe no contrato da 109 (sem editar a 109)
Lido de `origin/feat/109-modulos-externos` (PR #154, ainda sem Gate 1). O contrato v1 tem eventos `feature.estado_mudou`, `spec.aprovada`, `pr.aberto`, `pr.pronto`, `pr.mesclado`, `veredito.gravado`, `iniciativa.arquivada`, o instantâneo `forge modulo contexto --json` e `doctor`/`pendentes`. Para a régua **não bastam**:
- não há evento de fim de sessão nem de split; `spec.aprovada` sai **depois** do menu, e a estimativa deve aparecer **antes** do Gate 1;
- o instantâneo não traz métricas e o módulo não lê arquivo do core;
- o core não ganha linha nos templates dos comandos.

Extensões **aditivas** propostas (dentro do v1, RN-6): evento `spec.criada` (Discovery terminou, com `iniciativa`, `features_count`, bytes) e `sessao.registrada` (papel, modelo, agente, ferramenta, tokens, `medicao`); ou campo `metricas` no instantâneo. Sem elas, o módulo roda como **comando de leitura** (`forge estimar`, invocado pelo dono ou por skill) lendo o esquema público `sdd/.metrics/schema.json`. Isso pede decisão: o contrato diz que o módulo não deve ler arquivo do core.

**Onde exibir:** `sdd/discovery/<id>/estimativa.md` (principal); no menu final da Discovery como opção "ver estimativa" (**handoff ao usuário é menu**, preferência do dono; não é a RN-9 da 109, que trata de testes sem rede); corpo do PR (opcional); linha em `forge status` só com módulo.

## Plugin do Claude Code versus módulo do forge
| Forma | Prós | Contras |
|---|---|---|
| **A. Módulo da 109** (binário `forge-estimar`) | determinístico, testável sem rede, multi-agente, mesma esteira e confiança por hash | depende da 109 (sem Gate 1); sem hook na Discovery |
| B. Plugin do Claude Code (skill/hook) | roda dentro da Discovery, acha a transcrição | só Claude; hook é do agente, não da esteira; não testável de forma determinística |
| C. Módulo com skill fina | motor do A, gatilho do B | duas peças para manter |

**Recomendação: A como motor, com C depois** (skill que só chama `forge estimar --json`); a transcrição do Claude entra como **fonte** do módulo, não como hospedeiro. Funciona em outros agentes porque o motor lê arquivos, não o agente.

## Privacidade e segurança
Tudo local; **nenhuma telemetria sai da máquina** e o módulo não precisa de rede (`permissoes.rede = false`). Lê só contadores (SEG-05), nunca o conteúdo das conversas. Se compartilhado, o relatório exportado anonimiza iniciativa e caminho; transcrições não são copiadas.

## Acurácia e honestidade
A cada iniciativa concluída o módulo grava estimativa versus real e o erro em `.forge/modulos/estimar/historico.jsonl`. **META a confirmar pelo dono, não fato:** erro mediano ≤ 40% com ≥ 15 iniciativas avaliadas, no papel builder; abaixo disso a saída carrega "calibrando". Recalibra a cada nova medição.

## Regras de negócio
- **RN-1** Sem o módulo, o forge-sdd se comporta byte a byte como hoje (herda a 109).
- **RN-2** Sem amostra suficiente, a saída diz "sem estimativa"; nunca número inventado.
- **RN-3** Toda faixa mostra n, a definição de token e a data do dado.
- **RN-4** Preço nunca embutido: só da tabela do dono, com data.
- **RN-5** O módulo só lê; não grava estado do core.
- **RN-6** Dado local, sem envio externo.
- **RN-7** Todo handoff ao usuário é menu.
- **RN-8** O repositório nasce dentro da esteira SDD, com o forge-sdd estável mais recente (P-00).

## Escopo
**Dentro:** leitor da amostra, estatística, `forge estimar` (somente leitura), `estimativa.md`, tabela de preços opcional, histórico de erro, bootstrap do repositório, README e diagramas. **Fora:** criar o repositório; alterar a 109 ou o core agora; regressão; leitor de tokens de Codex, Gemini e Copilot; preço embutido.

## Riscos
| Risco | Mitigação |
|---|---|
| Amostra pequena produz falsa precisão | rótulos por n, "sem estimativa" |
| Formato da transcrição do Claude mudar | adaptador isolado, marcado não verificado, cai na estimativa por bytes |
| Token com ou sem cache confunde | a definição aparece sempre |
| Módulo sem evento de Discovery | primeira entrega é comando de leitura; evento vira extensão aditiva |
| Depender de 109 e 107 | onda 1 não depende deles |

## Decisões para o Gate 1 (recomendação de cada uma; a decisão é do dono)
1. **Forma:** módulo-motor (A) e skill fina depois (C) **versus** só plugin do Claude. Recomendo A e C.
2. **Ler arquivo do core na v0** (`sdd/.metrics`, esquema público) **versus** esperar o evento/instantâneo da 109. Recomendo ler na v0, só leitura, e propor `sessao.registrada` à 109 como extensão aditiva.
3. **Campo `tool` e flags novas no core** (muda `--help` e golden) **versus** inferir no módulo. Recomendo o campo no JSON gerado pelo pipeline, sem flag nova, depois da 109.
4. **Metas de aceite** (n mínimo 5/15, erro ≤ 40% com ≥ 15 iniciativas). Recomendo adotá-las como metas revisáveis.
5. **Visibilidade e licença do repositório** (herda a decisão 3 da 109). Recomendo privado ao começar.

## Atualização de 02/12/2026: Reuse Check contra a main e proposta de features
Conferido em `origin/main` ea564ce (release 5.3.6-beta, #380). **Aprovada em 02/12/2026** (Aprovação da spec no topo). Nada implementado.

### O dado hoje (mesmo método de 20/11)
244 sessões em `sdd/.metrics` (eram 97). **0 com `medicao: real`**; 122 `estimado`, 97 sem o campo (contam como estimado) e 25 `resumo` (archive). 131 têm tokens diferentes de zero e 154 têm `model` vazio. 32 sessões de concepção já trazem o bloco `spec` (mediana 24.706 tokens, CV 0,48). Features: 47 com tokens, mediana 11.542, máx. 202.000, CV 1,46. Os logs de job (`.forge/runtime/logs`) não existem mais no checkout principal. **Conclusão:** hoje a régua só roda com o rótulo "estimado pelo forge (bytes)", e sem medição real a calibração não tem base. Por isso a primeira feature mede.

### Reuse Check (`DUP-02`)
| Item da proposta de 20/11 | Na main hoje | Situação |
|---|---|---|
| Leitura das sessões e soma real x estimado | `monitor.ReadSessions` (`internal/monitor/usage.go:228`), `SumUsage` (`usage.go:206`), `forge report --initiative/--jobs` (`cmd/forge-sdd/report.go:46-49` e `:128`; feat-90-02) | **Entregue:** reusar; a régua não relê arquivo por conta própria |
| Tokens reais do job do pipeline | `ParseJobUsage` (`usage.go:57`), gravado pelo worker com `--medicao` (`cmd/forge-sdd/worker.go:98-111`) | **Entregue**, mas o modo chat (subagentes) não passa por ele: 0 real na amostra |
| Estimativa por bytes quando falta token | `EstimateSessionUsage` (`usage.go:130`), `EstimateTokensFromBytes` (`tokens.go:50`), `session record` sem as flags de token (`session.go:83-95`) | **Entregue:** é a "estimativa por task" que o `/implementar` grava (`.agents/skills/sdd-build/references/implementar.md:47`). Mede o passado; não prevê |
| Bloco `spec` (bytes, seções, `features_count`) | `CollectSpecMetrics` (`internal/monitor/spec_metrics.go:50`), `--sessao spec` (`session.go:120-131`), PR #131 mesclado em 21/11 | **Era dependência, agora existe:** variável explicativa pronta |
| Papel normalizado | `monitor.NormalizeRole` (`tokens.go:63`); `ClassifySessionType` mora em `cmd/` (`session.go:250`) | Reusar; mover a classificação para `internal/monitor` (`ARQ-01`, `DUP-01`) |
| Tamanho da feature | `**Tamanho:** S/M/L` em 150 specs de feature (ex.: `sdd/archive/discovery/119-encerramento-automatico/features/feat-119-01b-status-reconcilia-com-cache.md:6`) | **Novo desde 20/11:** variável grátis para a régua |
| Custo de tabela em dólar | `cost_usd_tabela` (`session_record.go:35`) | Existe; `precos.json` sai da v0 (o dono quer o limite, não a fatura) |
| Contrato de módulos (109) | Gate 1 em 20/11, **nada implementado** (`sdd/discovery/109-modulos-externos/status.md`) | Bloqueia a forma "módulo" escolhida em 20/11 |
| Bootstrap do repositório (E-00, README, diagramas, `latest` = 5.0.0) | — | **Obsoleto** se a decisão 1 for core; senão, refazer com a versão atual |
| Critérios `./internal/amostra/...` do repositório do módulo | — | **Substituídos** pelos critérios das features |
| K-01/K-02 (evento `sessao.registrada`, campo `tool`) | onda 5 da 109 (#165) | **Continua valendo**, fora destas features |
| RN-2 a RN-6 e o método (mediana, p25–p75, n 5/15) | — | **Continua valendo** |

### O que da 6.0 parada (PR #297) serve como referência
Só como ideia e referência de teste; a 6.0 não entra aqui.
- `.agents/plugins/forge-painel/hooks/lib/janelas.ts`: lê do Claude Code `rateLimits` (`kind`, `percentUsed`, `resetsAt`) das janelas de 5 h e 7 d. É a única fonte vista do **percentual do limite semanal** e a base da feat-110-05. Fonte não verificada fora da 6.0.
- `.agents/plugins/forge-painel/hooks/lib/telemetria.ts`: grava sessão real no esquema `forge-sdd/metrics/1.0` sem campo novo, só com contadores. Fonte alternativa para a feat-110-01.
- `gastos.ts` (`/gastos`): soma por estação, sem o `resumo`. **Duplica** o `forge report`; não reusar.
- Teto de despacho com janela acima de 85 % (ADR-0029, proposta): consumidor futuro da estimativa, fora daqui.

### Fronteira com a 111 (painel), a conferir com a revisão em andamento
| | 110 | 111 |
|---|---|---|
| Pergunta | quanto **vai** custar | quanto **custou** e onde errou |
| Dona de | `internal/estimativa` (faixa, rótulos por n, estimativa por feature, erro estimado x real) e `forge estimar` | painel, tendências, retornos, lições |
| `estimativa.md` | grava | lê e mostra |
| Estimado x real | calcula (`forge estimar --calibracao --json`) | mostra; não recalcula |
| Medição real da sessão interativa (feat-110-01) | dona | consome pelo mesmo `sdd/.metrics` |

Se a 111 precisar de faixa estatística, ela importa `internal/estimativa` (as duas no core) ou segue a mesma tabela de rótulos (se virar módulo).

### Features propostas (fatiamento vertical; não enfileiradas)
| Feature | Entrega visível | Depende de |
|---|---|---|
| feat-110-01 | a sessão interativa (Discovery, chat) grava tokens **reais**, lidos da transcrição do Claude Code | — |
| feat-110-02 | `forge estimar`: faixa de tokens por papel, com n, rótulo e definição de token | — |
| feat-110-03 | `forge estimar <iniciativa>` grava `estimativa.md`, uma linha por feature; a Discovery e o `/implementar` mostram | feat-110-02 |
| feat-110-04 | `forge estimar --calibracao`: erro estimado x real e rótulo "calibrando" | feat-110-03 |
| feat-110-05 | parcela do limite semanal por feature (condicional à decisão 4) | feat-110-01, feat-110-03 |

### Decisões para a leitura do dono (recomendação de cada uma)
1. **Onde mora a v0:** no core (`internal/estimativa` e `forge estimar`) **versus** módulo em repositório privado (Gate 1 de 20/11). Recomendo **core**: a 109 segue sem implementação, o leitor já está em `internal/monitor`, e um repositório à parte duplicaria o leitor (`DUP-01`). Se a 109 sair, a régua pode virar módulo depois. Reabre as decisões 1 e 5 de 20/11.
2. **Comando novo `forge estimar`** (muda `--help` e golden) **versus** `forge report --estimar`. Recomendo `forge estimar`: o `report` olha o passado e a régua, o futuro.
3. **Ler a transcrição do Claude Code** com a flag nova `--transcricao` no `session record`: fora do projeto, só os contadores `usage` e `model`, nunca o texto. Recomendo **sim**, recusando caminho fora de `~/.claude/projects/`. Sem isso, a régua nunca sai do "estimado". Reabre o "sem flag nova" da decisão 3 de 20/11, que tratava do campo `tool`.
4. **Percentual do limite semanal (feat-110-05):** recomendo conferir a fonte `rateLimits` antes de enfileirar. Se ela não for estável no Claude Code atual, a feature sai e a régua fica em tokens.
5. **Metas:** manter n < 5 "sem estimativa" e n < 15 "amostra pequena"; trocar "erro mediano ≤ 40 % com ≥ 15 iniciativas" por "**≥ 15 features** com medição real", porque a feature é a unidade que o dono escolhe executar.
