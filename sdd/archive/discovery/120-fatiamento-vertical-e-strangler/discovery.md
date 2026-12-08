# Discovery 120 — Fatiamento vertical e Strangler Fig nos planos do Forge

Aprovação da spec: aprovada em 02/12/2026, pelo dono ([Seguir] direto por AskUserQuestion no chat)

**Origem:** Nathan, 2026-11-23: "ver onde encaixa isso para melhoria", sobre o texto "Por que não entregar tudo de uma vez? Teoria de Sistemas aplicada às entregas e ao Strangler Fig".

## Princípio vale para os planos, não para o forge-sdd
O princípio vale para os **planos que o Forge gera para os projetos dos usuários** (`plan.md`, tasks, veredito do Reviewer). Não é refatoração do código do forge-sdd. Só mudam textos de skills, seus templates embutidos e o golden.

## Problema
Hoje o fatiamento manda quebrar "de baixo para cima" (infraestrutura, domínio, aplicação, interface) e pede só "testável sozinha". Isso gera fatias horizontais: nenhuma entrega funciona ou valida até a última camada subir (Big Bang em parcelas). O risco se acumula, a causa de uma falha fica difícil de achar, e migração de legado não tem orientação (risco de "construir o novo inteiro e virar a chave").

## Para quem
Pessoa que roda `/discovery` e `/split-features` num projeto gerado pelo Forge; Builder que recebe as tasks; Reviewer que dá o veredito.

## Fundamento (resumo do texto)
Quanto maior a complexidade, menor deve ser cada parte entregue. Fatiar se apoia em: (a) fatias verticais colocadas no ar separadamente; (b) ciclos curtos de feedback; (c) baixo acoplamento de implantação (se 10 módulos sobem juntos para um funcionar, ainda há acoplamento). Strangler Fig real: fatia pequena e de baixo risco (um fluxo ou endpoint, não o módulo), desvio só daquele tráfego por roteador, gateway ou feature flag, produção e validação, repetir até matar o legado. Construir o novo em paralelo e "virar a chave" é Big Bang disfarçado. Referências: Fowler (Strangler Fig Application); Humble/Kim et al. (Continuous Delivery, Manual de DevOps); Kniberg (Making Sense of MVP); Newman (Monolith to Microservices: Canary Release, Parallel Run, Branch by Abstraction).

## Regras de negócio
- RN-1: cada task é uma fatia vertical: atravessa as camadas necessárias para entregar um comportamento observável, valida sozinha e entra na main sem outra task para funcionar.
- RN-2: o `plan.md` ganha a seção `## Fatias e validação`: fatia piloto de baixo risco primeiro; como cada fatia é validada; como é revertida.
- RN-3: se a iniciativa é migração ou substituição de legado, a seção traz a variante Strangler: desvio por roteador ou flag, fatia pequena, repetir até aposentar o legado.
- RN-4: o Reviewer checa acoplamento de implantação (S-08) no veredito.
- RN-5: a ordem "de baixo para cima" continua válida **dentro** de uma fatia; deixa de ser o critério de quebra entre tasks.

## Escopo
**Dentro (encaixes 1, 2 e 4 decididos pelo Nathan):**
1. `split-features.md` passo 4 (critérios de quebra).
2. `plan.md`: passo 7 do `discovery.md` e `sdd-planejamento/SKILL.md`: seção `Fatias e validação`.
4. Governança: verificação S-08 em `sdd-governanca/SKILL.md` e `pr-review.md`.
Cada um no arquivo do repositório, no template embutido (`internal/scaffold/templates/...tmpl`) e no golden.

**Fora:** encaixe 3 e demais; Constituição; ADR; código Go; o código do forge-sdd em si; `forge dispatch`/fila.

## Decisões do Gate 1 (Nathan, 2026-11-23)
- DA-1: a S-08 cita `FLX-03` e nasce como `duvida` quando não houver evidência literal. Sem ID novo, sem Constituição e sem ADR.
- DA-2: o contrato do Parecer não muda; `verificacao` segue como texto livre. Sem código Go e sem ADR.
- DA-3: o alinhamento do template de governança (`regra_descricao`) fica **fora** desta iniciativa; vira um fix separado, com o seu golden.
- DA-4: a seção "Fatias e validação" vive só nas instruções; sem template de `plan.md` no `forge init`.

## Riscos
- R-1: golden e cópia do repositório divergirem do template (mitigado: `go test ./internal/scaffold/ -update` e depois sem a flag).
- R-2: fatia vertical em projeto de camada única parecer artificial (mitigado: o texto admite exceção justificada no `plan.md`).
- R-3: falso positivo de S-08 (mitigado: `duvida` sem evidência literal, `FLX-08`).
- R-4 (novo, 02/12): orçamento. `sdd-governanca/SKILL.md` do repositório tem 2026 de 2048 bytes (`P-24`, `internal/gate/gate.go:811`); uma linha de S-08 sozinha estoura. O conjunto de leitura do `/discovery` está em 23.512 de 24.576 bytes (`budget_test.go:170`). Mitigado por DA-6 e por textos curtos que apontam, sem repetir.

## Revisão de 2026-12-02 (aprovada pelo dono em 02/12/2026)
Reuse Check refeito contra a main de `ea564ce` (5.3.6-beta). Nada da 120 foi entregue: nenhum arquivo do repositório cita "fatia vertical", "Strangler" ou "S-08". O problema continua igual. Mudou o entorno:
- **Feature inteira é a unidade de entrega** (5.3.3, feat-104-19c): `forge queue opcoes` agrupa as tasks pela spec `feat-<id>-<nn>` (`internal/pipeline/handoff.go:138`) e cada feature vira uma branch e um PR (`implementar.md:27-30`, ADR-0022). "Entra sozinha" passa a valer para a feature, não para a task.
- **Branch de integração no modo `no-fim`** (ADR-0035 D-1, D-2): a feature entra na integração, não direto na principal.
- **Aprovação da spec** (ADR-0033, 125): sai "Gate 1" dos textos novos. **FLX-01** agora deixa o Builder enfileirar sem nova aprovação, mas mudança de escopo revalida a spec: por isso esta revisão volta ao dono.
- **Guias para leigos** (125, PR #307) repetem o critério antigo: `docs/guia-do-fluxo.html:524` e `docs/guia-forge-sdd.html:1085`.
- **Regra de frontend** (124, `UXI-03`): o front continua em camadas; a fatia as atravessa (RN-5 já cobre).
- **Mais listas S-01..S-07:** `revisar.md:6`, `.claude/agents/governance.md:3` e `.github/chatmodes/governance.chatmode.md` (repo e `.tmpl`).
- **Contradição achada:** `sdd-planejamento/SKILL.md:22` diz "todas as tasks de uma pasta compartilham uma única branch", contra ADR-0022 e `split-features.md:9`.

### Decisões aprovadas em 02/12/2026 (todas sim)
- DA-5: a fatia vertical é a **feature** (um PR); as tasks dentro dela podem seguir de baixo para cima. "Entra sozinha" quer dizer na branch base: a principal ou a integração (ADR-0035). Reescreve RN-1 e RN-5.
- DA-6: a feat-120-03 absorve o DA-3: alinha `sdd-governanca/SKILL.md` do repo e do `.tmpl` com uma frase curta que aponta `veredito.md:36` para o `regra_descricao`. Libera os bytes da S-08.
- DA-7: a feat-120-02 corrige `sdd-planejamento/SKILL.md:22` (uma branch por feature, ADR-0022), no mesmo bloco que ela já reescreve.
- DA-8: a feat-120-01 atualiza também as duas guias HTML de `docs/`.
- DA-9: a linha 6.0 fica fora; replicar quando ela for retomada.
