# Release Notes — forge-sdd

Este arquivo registra o histórico de entregas de produto deste projeto.

Para atualizar um projeto que já usa o forge, siga o [guia de atualização](https://github.com/nathanramorim/forge-sdd/blob/main/docs/atualizar.md): ele diz o que rodar em cada versão.

## Entregas

### Versão 5.4.1 — O `init` Pergunta Uma Coisa por Vez e Reconhece a Organização do Projeto (Beta)

Compatível com a 5.0.0 e inclui tudo da 5.4.0-beta. O `forge init` interativo vira um assistente em páginas, uma pergunta por tela, que reconhece se a pasta é um projeto só, um monorepo ou vários repositórios e mostra o resumo do que vai gravar antes de gravar. O "Iniciar esteira", o `forge doctor` e o tmux passam a falar em frases simples, e o perfil do Copilot CLI usa as flags confirmadas na referência oficial, com saída em JSON, modelo e esforço (iniciativas 130 e 131).

**Instalação guiada: o `init` pergunta uma coisa por vez (iniciativa 130)**

*O Assistente do `init` em Páginas, com Resumo antes de Gravar (feat-130-02).*

*   **Uma pergunta por tela.** O `forge init` interativo virou um assistente: boas-vindas com a logo, nome do projeto (sugerido pela pasta), linguagem principal e assistente de IA. Enter avança e Shift+Tab volta.
*   **Só linguagens com guia.** A lista mostra Node.js/TypeScript, Python, .NET e Go, mais "Outra linguagem". Rust e MongoDB saem da lista, mas seguem aceitos por `--stack` e `--db`.
*   **Resumo antes de gravar.** Antes de qualquer arquivo, o assistente mostra o resumo com o mesmo plano do `--dry-run` (quantos arquivos serão criados, atualizados ou mantidos) e pergunta "Instalar" ou "Cancelar". Cancelar não grava nada, nem cria a pasta. No fim, um único próximo passo: rodar `/constitution`.
*   **Menos perguntas técnicas.** Telemetria, convenção de nomenclatura, idioma e banco saem do assistente: ficam no padrão e seguem valendo pelas flags (`--no-telemetry`, `--naming-convention`, `--lang`, `--db`), agora também no modo interativo. `--yes` continua sem perguntas.
*   **Logo que cabe.** Logo cheia com 60 colunas ou mais e só `forge` abaixo disso; sem cor com `NO_COLOR` e nunca sem terminal interativo.

*O forge Reconhece a Organização do Projeto (feat-130-04).*

*   **Um projeto, monorepo ou vários repositórios.** O forge passa a reconhecer como a pasta está organizada: subpastas com manifesto (go.mod, package.json, pyproject.toml, .csproj…) formam um monorepo, e subpastas com `.git` próprio são vários repositórios. Para cada projeto, ele anota a pasta e a linguagem.
*   **Só olha, nunca decide.** A busca fica dentro da pasta aberta, até 2 níveis, sem seguir link simbólico e sem entrar em `node_modules`, `vendor`, `.git` ou pastas ocultas. Nada é gravado na detecção: quem confirma é o `init`, na pergunta da organização (feat-130-05).
*   **.NET pela solução.** Arquivos `.sln` passam a contar como manifesto de dependências: alterá-los numa feature sem `Dependências novas` aparece como ampliação de escopo, como já acontecia com `.csproj`.

*A Pergunta da Organização no `init` (feat-130-05).*

*   **"Como o projeto está organizado?"** O assistente do `forge init` ganha uma tela antes da linguagem: um projeto só, monorepo ou vários repositórios. A opção que o forge reconheceu vem marcada "(detectado)", com a lista das pastas achadas e a linguagem de cada uma; é só confirmar ou trocar. Com `--yes`, vale o que foi detectado, sem perguntar.
*   **Gravado no projeto.** O `sdd/.sddrc` guarda `organizacao` e `projetos`, e o `sdd/spec/stack.md` ganha a tabela de projetos (monorepo, com uma `sdd/` só na raiz) ou de repositórios. Um `.sddrc` antigo, sem esses campos, continua valendo.
*   **Vários repositórios: só a pasta de cima.** O forge grava só na pasta de cima e nunca dentro dos repositórios filhos: qualquer gravação numa subpasta com `.git` próprio é recusada, e a instalação de skills a partir da pasta de cima não usa os filhos como destino. Se a pasta de cima ainda não tem git, o assistente oferece rodar `git init` ali e pôr cada repositório no `.gitignore`.
*   **Resumo antes de gravar.** O resumo do `init` mostra a organização, os projetos achados e, quando for o caso, o aviso do `git init`.

*O "Iniciar Esteira" com Textos Simples (feat-130-03).*

*   **Resumo do que você salvou.** O menu pergunta "Da última vez você escolheu Conversa: claude · Construção: codex · Revisão: claude · … Abrir assim?", com as opções "Abrir" e "Mudar algo".
*   **Checagem em frases.** Cada item da checagem antes de abrir (e do `forge doctor`) sai como uma frase, com o nome da sessão em português ("✓ GitHub: O token do gh tem o escopo workflow.") e a linha "→ O que fazer: …" quando há algo a fazer. Os itens e os bloqueios são os mesmos.
*   **Painéis com nomes simples.** No tmux, os painéis se chamam Conversa, Construção e Revisão, e a janela de controle mostra "Controle da Construção" e "Controle da Revisão". A barra de baixo fica toda em português ("Ctrl+b q abre a fila", "Tokens: 118k (Conversa: 12k · Construção: 78k · Revisão: 28k)").
*   **Nada muda por baixo.** Os nomes das sessões e das janelas do tmux (`forge-discovery`, `forge-builder`, `forge-reviewer`, `forge-ctl`), os papéis no `forge.json` e os comandos seguem iguais.

*forge-dev e Sandbox para Testar a Instalação no PC (feat-130-01).*

*   **Binário de teste separado.** `scripts/forge-dev.sh` compila a versão do repositório em `.forge-dev/bin/forge-dev` (pasta ignorada pelo git). A primeira linha avisa que é binário de teste; o `forge` instalado pelo npm não é tocado.
*   **Cenários prontos de instalação.** `scripts/sandbox-instalacao.sh <um-projeto|monorepo|varios-repositorios|referencias|todos>` monta os cenários em `$TMPDIR/forge-sandbox/` e imprime a pasta e o comando. O `referencias` traz dois repositórios locais de tipos diferentes e um sem acesso. `--sem-interacao` roda `forge-dev init . --yes` em cada cenário e `--limpar` apaga só o sandbox.
*   **Nada fora do sandbox.** O script recusa rodar com o sandbox dentro do repositório do forge ou atrás de um link simbólico.

**Copilot CLI de ponta a ponta (iniciativa 131)**

*O Perfil do Copilot CLI com Flags Confirmadas (feat-131-03).*

*   **Worker do Copilot com saída estruturada.** O perfil `copilot` passa a rodar `copilot -p {prompt} -n {name} --no-ask-user --no-custom-instructions --output-format json {permissions} {model} {effort}`, com as flags confirmadas na referência oficial do `@github/copilot` 1.0.121. Sem `--agent` por enquanto (fica para a 131-07).
*   **Só a sessão do dono lê as instruções do projeto.** O worker e as sessões de Builder e Reviewer do modo `live` rodam com `--no-custom-instructions`; a Discovery aberta pelo `forge up` continua com as instruções. A skill `sdd-concepcao` ganhou o que faltava do ciclo: uma branch por iniciativa e nunca em `main`, o `status.md` atualizado e o `context7`.
*   **Modelo e esforço no Copilot.** O Configurar aceita `--model` (inclusive `auto`) e `--effort` (`low` a `max`) para o Copilot; sem escolha, o comando fica igual.
*   **Migração do `forge.json`.** O perfil `copilot` gravado igual ao padrão antigo vira o novo sozinho. O perfil que você editou nunca é sobrescrito: o menu e o `forge up` avisam quando ele não tem `--no-custom-instructions`.
*   **Dicas certas de login e instalação.** Agente sem login sugere `copilot login` ou `COPILOT_GITHUB_TOKEN` (PAT fine-grained com "Copilot Requests"); a instalação lembra que o npm exige Node.js 22+.

**Avisos antes de atualizar:** siga a seção `## 5.4.1-beta` do [guia de atualização](https://github.com/nathanramorim/forge-sdd/blob/main/docs/atualizar.md). Em resumo:

*   **Perfil `copilot` editado por você não é migrado.** O perfil igual ao padrão antigo vira o novo sozinho; o editado fica como está, e o menu e o `forge up` avisam quando falta `--no-custom-instructions`.
*   **Rust e MongoDB saem da lista do assistente**, mas seguem aceitos por `--stack` e `--db`. Telemetria, nomenclatura, idioma e banco ficam no padrão e seguem valendo pelas flags.

### Versão 5.4.0 — A Esteira Anda Sozinha e Só o Dono Mescla (Beta)

Compatível com a 5.0.0 e inclui tudo da 5.3.6-beta. O orquestrador do chat passa a rotear por uma tabela, guardar o que delegou, conferir a entrega antes de chegar a você e segurar trabalho novo quando há coisa demais esperando por você; um condutor em segundo plano faz a fila andar e, no modo `no-fim`, leva as tasks até um único PR final em draft, revisado. Aprovar uma spec passa a ser você mesclar o PR na principal, e nenhum agente mescla na principal sem a sua liberação. Chegam também os módulos externos opcionais (instalar, autorizar, rodar, diagnosticar e receber eventos), o `forge estimar` com a faixa de tokens por papel e por feature e a régua que mede o próprio erro, e o fatiamento vertical no `/split-features`, no plano e no Reviewer (iniciativas 126, 109, 110 e 120).

**Orquestrador e condutor: a esteira anda sozinha e só o dono mescla (iniciativa 126)**

*O Orquestrador do Chat Roteia pela Tabela (feat-126-01).*

*   **Tabela de roteamento.** `forge pipeline rota --intencao <x> [--json]` mostra o papel, o modo, o isolamento e o portão de cada intenção (`discovery`, `conferencia-spec`, `implementar`, `conferencia-entrega`, `corrigir`, `arquivar`, `migrar`, `status`). Intenção fora da tabela, ou papel ausente de `.claude/agents/`, sai com erro e nada é executado.
*   **Spec termina no merge do dono.** A rota de spec acaba no PR em draft e na Conferência 1; não há [Seguir] nem mescla pelo agente ou pelo Forge.
*   **Reference do orquestrador.** `sdd-operacao/references/orquestrador.md` traz o briefing, novo ou retomar, o portão da rota e o menu com a opção recomendada e "abrir pasta"; a rule `sdd-fluxo-e-portao` aponta para ela.

*As Delegações do Orquestrador Sobrevivem ao /compact (feat-126-02).* O orquestrador do chat passa a gravar o que delegou, fora do git, e a listar de volta quando o chat é compactado ou reaberto. O comando é novo e não muda nada para quem não o usa.

*   **Gravar e listar.** `forge pipeline delegacao abrir|tentativa|fechar|listar --iniciativa <id>` guarda em `.forge/runtime/orquestrador/<iniciativa>.json` o papel, a rota, a worktree, as tentativas, o último portão e resultado e um resumo de até 300 caracteres. Nunca o relatório bruto do subagente.
*   **Teto de tentativas.** A tentativa além de `reviewer.max_rework_attempts` (padrão 3), ou a reentrega sem fato novo (mesmo achado e mesmo diff), sai com código 3 e a mensagem "escale ao dono em menu", sem gravar.
*   **Texto como dado.** O resumo é saneado (sem controles, sem bidi, com até 300 caracteres) antes de gravar e antes de imprimir, e sai entre aspas. A remoção de credenciais conhecidas é best-effort: não promete pegar toda credencial. Reformular o achado a cada volta não reseta o teto de tentativas. O comando não tem verbo que mescle, aprove ou marque pronto.
*   **Estado seguro.** Gravação atômica e sob trava por iniciativa, recusa de link simbólico e de caminho fora de `.forge/runtime/`, e erro claro, sem sobrescrever, quando o arquivo está corrompido.
*   **Reference do orquestrador.** Ganhou os passos "antes de pausar, grave" e "ao retomar, liste".

*A Entrega Só Chega ao Dono Verificada (feat-126-03).*

*   **Conferidor único.** `forge pipeline verificar --ponto spec|entrega [--feature <sid>] [--veredito <arquivo>] [--json]` confere sem LLM seções, IDs de rule, ADRs vigentes, `status.md` até 1 KB e imagens dos diagramas. No ponto `entrega` confere também o `forge gate` com os critérios executados, o commit, a branch fora da principal e a fila da feature. Sai com 0 (conforme), 1 (pendência) ou 2 (uso inválido).
*   **Sem VCS, sem chamada externa.** Com VCS `nenhum` o PR aparece como "n/a, sem VCS" e nem `gh` nem `az` são chamados. O veredito é lido como dado e precisa bater com o `head_sha` do HEAD.
*   **Orquestrador.** A reference ganha o passo "verificar antes do menu": entrega reprovada volta ao subagente.
*   **Mensagem da fila.** `forge queue complete` de uma task fora da fila aponta para `forge queue review --fora-da-fila --ponto spec|entrega`.
*   **Sai o script.** `scripts/validar_entrega.py`, que só existia neste repositório e não tinha chamador, foi removido com o teste e as fixtures.

*O WIP Humano Segura o Trabalho Novo (feat-126-04).* Quando há itens demais esperando o dono, o orquestrador para de abrir trabalho novo e pergunta em menu. O comando é novo e não muda nada para quem não o usa.

*   **Contar o que espera o dono.** `forge pipeline wip [--json]` soma as tasks em `review_pending` (fora de `no-fim`), os PRs de spec e de fix sem merge, as paradas abertas (delegação que usou o teto de tentativas) e, em `no-fim`, o PR final. PR de task na integração não conta. O campo `WIP humano` (padrão 3) é lido da Constituição da branch principal, nunca da branch da feature, e é distinto de `builder.max_parallel_tasks`.
*   **No limite, para.** Saída 3 no limite (`>=`), com o item mais antigo como recomendada, em ordem estável e com empate definido. Saída 1 quando não consegue ler (sem `gh`, sem rede, JSON inválido, arquivo corrompido ou gigante): nunca vira "zero pendências" e não libera trabalho novo. Com VCS `nenhum` nunca chama `gh` nem `az`; com `github` chama só `gh pr list` por argv e com prazo.
*   **Valor inválido é recusado.** `0`, negativo e texto livre não viram o padrão. Abaixo de 3 ou `desligado` só vale depois do aviso de riscos aceito pelo dono em menu (`--registrar --aceitar-riscos`), que grava uma linha no `status.md` e só vale lida da principal, depois do merge. Nunca em `sem-humano`, sem terminal ou com `--yes`.
*   **Texto como dado.** Títulos de PR e nomes saem saneados (sem controles, sem bidi), limitados e entre aspas, também no `--json`.
*   **Reference do orquestrador.** Ganhou "antes de delegar, rode `wip`; no limite, menu com o item mais antigo como recomendada".

*A Spec só Libera o Builder Quando o Dono Mescla (feat-126-05).* Aprovar uma spec ou um fix passa a ser o dono mesclar o PR na principal. Nenhuma linha numa branch, na `queue.json` ou num parecer libera o Builder.

*   **Uma leitura só.** `forge dispatch`, o parecer da spec, o `/toca-ai` e `forge queue enqueue` leem a Aprovação da spec da branch principal (`origin/<base>`, ou a principal local com VCS `nenhum`), em qualquer `autonomy`. Sem a linha lá, o build não entra na fila e a mensagem diz que falta o merge do dono.
*   **Modo avançado.** O parecer `conforme` do Reviewer é a Conferência 1 e não libera mais a fila; a `queue.json` antiga também deixou de aprovar.
*   **Fix.** O fix só entra na fila com a linha dele no próprio arquivo, na principal; a feature do split dentro da iniciativa aprovada entra direto.
*   **Textos.** `FLX-01` da Constituição e do template, as references de `/discovery`, `/novo-fix` e `/nova-feature`, o `/inbox` (que deixa de oferecer merge), o `.forge/LEIA-ME.md` e as rules de fluxo e de modos seguem o novo texto; as marcas `Aprovação da spec` e `Gate 1` já gravadas continuam valendo.

*Nenhum Agente Mescla na Principal (feat-126-06).* Agora só o dono mescla na principal. O Líder e o Forge perderam todos os caminhos que mesclavam, com duas exceções estreitas, presas ao HEAD revisado.

*   **A barreira fecha a principal.** O `pr_guard` recusa `gh pr merge` (com e sem número de PR), `az repos pr update --status completed`, `git push` para a principal (também com expansão, `git -C <dir>` e upstream na principal) e `git merge` com a principal em uso, e merge ou push depois de `git checkout`/`switch`/`cd` no mesmo comando, e fecha os atalhos: `gh api`, `gh alias`, `curl`, `git update-ref`, `git branch -f`, `xargs`, `find -exec` e `parallel`. Só o `git merge --ff-only origin/<principal>` continua livre, para atualizar a cópia local. Quando o guard não consegue ler a branch atual, recusa.
*   **Exceção da spec inicial (`sem-humano`).** Com o modo `sem-humano` lido da principal, o aviso de riscos aceito (linha `Riscos do modo sem-humano aceitos pelo dono em AAAA-MM-DD` na Constituição da principal), a Conferência 1 `conforme` do HEAD (comentário do dono no próprio PR, linha `forge-parecer: ponto=spec veredito=conforme head=<sha>`) e um PR que só adiciona arquivos da spec inicial, ADR nova e métricas de sessão, a spec entra com `--merge --match-head-commit`. Ampliação, fix, código, ADR existente, release, hotfix e PR final ficam com o dono.
*   **Liberação do dono por PR.** `forge liberar-merge <pr>` grava `.forge/state/merge-liberado.json` com o PR, o HEAD que o GitHub informa agora e uma prova HMAC feita com um segredo do dono guardado fora do projeto (`forge-sdd/segredo`, 0600); só roda em terminal interativo, depois de mostrar o PR, o HEAD e o resumo do parecer e de o dono digitar `liberar PR <n> HEAD <sha7>` no terminal de controle. A garantia real é o segredo, que o agente não lê (Read, Edit, Write, MultiEdit, NotebookEdit, Grep e Glob nele são recusados pelo hook), e o guard recusa qualquer comando que cite `liberar-merge` ou `hook spec-merge`. Só então o Líder mescla o PR de feature, com `--squash --match-head-commit`, Conferência `conforme` do mesmo HEAD e 3 checks verdes. A liberação vale uma mescla, 24 h, e cai se o HEAD mudar.
*   **Mescla sem atalho.** O adaptador do GitHub exige método explícito e o HEAD revisado, e nunca usa `--admin`, `--auto` nem `--delete-branch`. Com VCS `nenhum` o adaptador recusa: o merge local é do dono. Saíram `VoltaSpecParaPrincipal`, `MesclaAutomaticaNoModoSemHumano` e `queue.MesclarPR`, que ninguém chamava. As instruções do Builder, a rule de modos e o guia de upgrade passam a dizer que só o dono mescla.
*   **Consulta que falha recusa.** O `pr_guard` consulta o comando oculto `forge hook spec-merge`; sem o binário, com erro ou com resposta que ele não conhece, a mescla é recusada. Limite honesto: agente com a conta do dono aparece como o dono; a garantia forte continua sendo conta separada e proteção de branch.

*O Condutor em Segundo Plano Faz a Fila Andar (feat-126-07).* Se o chat para, a fila não precisa parar: o comando novo `forge pipeline observar` sobe o worker do papel quando há trabalho e ninguém vivo para fazê-lo.

*   **Sessão sob demanda.** A cada intervalo (padrão 60 s, mínimo 30 s) o condutor confere, por papel, se há job de iniciativa ativa e nenhum worker vivo e sobe `forge worker --role <papel> --once`. No máximo um worker por papel por projeto; job em `processing` com lease vivo conta como presença.
*   **Só olha, não decide.** Não avança estado, não grava aprovação, não mescla e não marca PR pronto. `--dry-run` mostra o que subiria sem subir nem gravar. Só uma instância por projeto (trava em `.forge/runtime/condutor/condutor-observar.lock` (mais o `.guarda` ao lado)); Ctrl-C, SIGTERM e SIGHUP encerram limpo.
*   **Só iniciativa aprovada.** O condutor e o worker só pegam job cuja iniciativa existe em `sdd/discovery` e está aprovada na principal, com o `spec_path` dentro dela e sem exceção por data (um job enfileirado à mão não passa). A aprovação vem só da principal, nunca do `forge.json` da árvore de trabalho.
*   **Sem repetir falha.** Depois de 3 subidas do mesmo papel em 10 minutos o condutor para e manda olhar o log; a instância única usa lock com lease.
*   **Antes de começar.** Sem branch principal o Forge para e pergunta ao dono; sem remoto com VCS `github` ele para; com VCS `nenhum` segue local. Com VCS `nenhum` ou `Módulos permitidos = nenhum` o condutor nunca chama `gh` nem `az`.

*Esteira Fluida até o PR Final (feat-126-08).* Com a spec aprovada pelo dono, as tasks passam a andar sozinhas até um único PR final, em draft. O dono decide em dois pontos: o merge da spec e o merge do PR final.

*   **Dois valores ligam a esteira.** Só com `Modo de revisão humana = no-fim` e `Início automático do Builder = local` na Constituição da principal, e a Aprovação da spec também na principal, o condutor avança. Com um só dos dois, ou com o valor só na árvore de trabalho, nada anda e nada é gravado. O `no-fim` não aprova spec: aprovar continua sendo o dono mesclar o PR.
*   **Branch de integração.** `feat/<id>-<nome>-integracao` nasce da principal. Cada PR de task entra nela por commit de merge (`--merge --match-head-commit`, ou `--no-ff` sem VCS), nunca por squash nem rebase, e só com o HEAD que o parecer `conforme` aprovou. Se o HEAD mudou, o PR tem outra base ou o método é outro, a junção é recusada.
*   **Ondas sem `[Continuar]`.** A task depende de outra estar na integração, não na principal. O início automático respeita a aprovação na principal, o WIP humano e o teto de tentativas (`reviewer.max_rework_attempts`); texto de spec, título ou parecer nunca dispara um passo.
*   **PR final.** No fim a principal entra na integração por merge, o Forge confere que todo commit aprovado está nela e abre o PR final em draft. Nenhum agente nem comando o mescla ou tira do draft.
*   **Estado no disco.** `.forge/runtime/esteira/<iniciativa>.json` guarda fase, onda, commit da aprovação, parada e o HEAD de cada task, com leitura estrita. Depois de uma queda, a esteira retoma sem mesclar duas vezes; estado corrompido não avança.
*   **Guard.** O `pr_guard` aceita `gh pr merge --merge` com base na integração da própria iniciativa, só com parecer do HEAD e o modo `no-fim` na principal; o squash e qualquer outra base continuam recusados. Versão mínima para gravar `no-fim`: `5.4.0-beta`.

*A Esteira Para e Chama o Dono só Quando Precisa (feat-126-09).* A esteira não entrega erro em cadeia: ela para em três situações, avisa o dono com o motivo e um menu de opções, e segura só o que depende do problema.

*   **Teto.** Três passadas sem `conforme` (`reviewer.max_rework_attempts`), contando os jobs do Builder que falharam e o check vermelho do PR. A quarta não roda e o dono é avisado uma vez.
*   **Escopo.** O Go detecta task fora do `plan.md`, manifesto de dependência alterado sem constar em `Dependências novas`, e spec, critério, Constituição ou ADR no diff sem previsão. A previsão vem da spec na principal, nunca da branch. Comando, flag ou configuração nova o Builder e o Reviewer declaram em `ampliacao` (tipo e evidência); a declaração é dado e não aprova nada. A task e as dependentes esperam o merge do dono, e só um fix novo que cite a task (ou a spec dela mudada na principal) libera; as independentes seguem.
*   **Informação.** `precisa_do_dono` (declarado no `forge queue complete` ou no parecer), parecer em `duvida` e PR da task em conflito param a esteira. Permissão negada segue sendo relatada pelo orquestrador, nunca contornada; detectá-la pelo Go fica como seguimento. Limite de uso do provedor não chama o dono: o job espera e volta.
*   **Retrabalho e fix.** Correção no PR de task ainda não integrada é retrabalho, dentro do teto e sem aprovação. Qualquer correção de task integrada, ou que amplie o escopo, é fix e pede o merge do dono.
*   **Contratos.** O resultado do build e o parecer ganham `ampliacao` e `precisa_do_dono`; campo desconhecido continua recusado.

*O PR Final Chega Revisado e Pronto para o Dono (feat-126-10).* O PR final da esteira fluida deixa de ser só um rascunho aberto: ele só sai do draft depois que o HEAD final foi revisado.

*   **Revisão do HEAD final.** O parecer precisa ser `conforme`, de entrega e do mesmo `head_sha` que o GitHub informa para o PR. Commit novo invalida o parecer e pede outra revisão. A checagem local roda o `forge gate` numa worktree descartável do HEAD. Violação ou CI vermelho abrem um fix por HEAD, qualquer que seja o motivo.
*   **Corpo do PR.** Uma linha por task, com parecer, HEAD aprovado e PR da task; onda com mais de 7 tasks é recusada.
*   **Aviso e merge.** CI verde avisa o dono uma vez por HEAD. Nenhum agente mescla o PR final: depois do merge do dono a esteira reconcilia a fila e se encerra.

**Módulos externos: instalar, autorizar e rodar módulos opcionais com segurança (iniciativa 109)**

*ADR da execução de módulos externos e linha de base byte a byte (feat-109-01).* Decide, antes de qualquer código, como o forge vai executar módulos opcionais de terceiros, e trava com goldens o que ele imprime hoje sem nenhum módulo. Nada muda para quem usa o forge.

*   **ADR-0038.** Registra o contrato v1 (manifesto, eventos em JSON, só aditivo), a confiança por `sha256` com módulo só na pasta do usuário, a autorização do dono uma vez por versão (o modo sem humano não autoriza), o ambiente por lista e a quebra deliberada da lista fixa `git`/`gh`.
*   **Constituição.** `modulo` entra na lista de comandos da `ARQ-06` (comando oculto, mas exposto).
*   **Goldens sem módulo.** `forge --help`, `doctor --harness --json`, `status --compact`, o comando desconhecido e os códigos de saída ficam travados em `cmd/forge-sdd/testdata/sem-modulo`; só mudam com `-update`, depois de revisar a diferença.

*Instalar, Autorizar e Remover um Módulo com Segurança (feat-109-02).* Prepara a porta de entrada dos módulos opcionais, sem executar nenhum deles. Quem não instala módulo não vê diferença: o comando é oculto e o `--help` segue igual.

*   **Instalar conferido.** `forge modulo instalar --de <arquivo|https> --sha256 <hash> [--dry-run]` só aceita o pacote cujo `sha256` bate, recusa caminho fora da pasta do módulo, `..`, link simbólico e módulo já instalado, e valida tudo antes de gravar. Nada é executado.
*   **Autorização do dono.** `forge modulo aprovar <nome> <versão>` autoriza por menu, uma vez por versão, mostrando hashes e permissões declaradas. Sem terminal, com `--yes` ou no modo sem humano, não autoriza. Binário ou manifesto com hash diferente do registrado é recusado.
*   **Listar e remover.** `forge modulo listar` mostra o que está instalado; `forge modulo remover <nome> [versão]` apaga só o que está registrado como módulo. A confiança fica em `confianca.json` na pasta do usuário, fora do projeto.

*`forge <módulo>` Roda o Módulo Autorizado (feat-109-03).* Fecha o ciclo dos módulos opcionais: com o módulo instalado e autorizado, `forge <módulo> ...` o executa. Quem não lista módulo na Constituição não paga nada: nenhuma leitura da pasta do usuário, nenhum processo e o `--help` segue igual.

*   **Quatro travas juntas.** O módulo só roda com o nome na Constituição da branch base, o binário na pasta do usuário, o hash igual ao autorizado (conferido de novo imediatamente antes de executar) e o contrato compatível. Módulo ausente, quebrado ou incompatível é ignorado em silêncio.
*   **Ambiente só por lista.** O módulo recebe `PATH`, `HOME`, `LANG`, `TERM`, as variáveis `FORGE_*` e o `GH_TOKEN` apenas se declarado; nenhum outro segredo do seu ambiente chega a ele. Os argumentos passam sem interpretação, com o seu terminal.
*   **Seção "Módulos" no `--help`.** Só aparece com pelo menos um módulo pronto.
*   **Instalação mais dura.** O download recusa endereço interno (loopback, rede privada, link-local e IPv4 mapeado em IPv6) no momento da conexão, inclusive depois de redirecionamento ou DNS; nomes reservados do Windows e nomes que só diferem na caixa são recusados no manifesto e no pacote.

*O `doctor` diz por que um módulo não roda (feat-109-04).* Um módulo externo quebrado some do `forge --help` em silêncio. Agora o `forge doctor --harness` mostra o motivo. Sem módulo permitido na Constituição, a saída do `doctor` e o código de saída ficam idênticos.

*   **Qual condição falhou.** Para cada módulo permitido, o `doctor` lista nome, versão, contrato, hash curto e autorização, e diz qual das quatro condições faltou: nome na Constituição da principal, binário na pasta do usuário, hash igual ao autorizado ou contrato compatível. Cada problema vem com o comando que o dono roda para resolver.
*   **Só aviso.** Módulo ausente, não autorizado, alterado ou incompatível é aviso, nunca falha: o código de saída 3 não depende de módulo. A principal é lida pela leitura única do gate, nunca da árvore de trabalho.
*   **Capacidade `doctor` do módulo.** O módulo ativo que declara a capacidade soma as checagens dele, com prazo de 10 s por módulo e 30 s no total, e só quando o dono roda `forge doctor` na linha de comando; o MCP mostra só o estado, sem executar. Antes de rodar, o forge confere hashes e autorização de novo e passa o ambiente só por lista. Todo ID ganha o prefixo `modulo:<nome>:`, então o módulo não imita uma checagem do core, e o status dele nunca passa de aviso.
*   **Saída de terceiro.** O texto do módulo é tratado como dado não confiável: saneado (sem ANSI, controles, bidi), com limite de tamanho e de linhas, e sempre marcado com a origem. Módulo que trava, imprime lixo ou não termina não trava nem quebra o `doctor`.

*O Módulo Acompanha a Esteira com Eventos e uma Foto de Leitura (feat-109-05).* Com um módulo autorizado, o forge o avisa do que a esteira fez e oferece uma foto do estado para ele se situar. Quem não lista módulo na Constituição não vê diferença: nenhuma leitura da pasta do usuário e nenhum processo.

*   **Eventos v1, só os da lista.** `feature.estado_mudou`, `veredito.gravado`, `pr.aberto` e `pr.mesclado` saem em `queue next`, `complete`, `review`, `merged`, `reconcile` e `pipeline pr-opened`, depois da gravação. O módulo só recebe o que declara no manifesto; a simulação do `reconcile` nunca emite.
*   **Só dado de formato fechado.** O envelope leva versão, id, instante e campos de uma lista fechada, sem caminho, texto livre, spec, parecer, credencial nem ambiente; valor fora do formato derruba o evento.
*   **Nunca atrasa a fila.** O módulo é conferido de novo antes de rodar, com ambiente só por lista, e tem prazo curto de 2 s por evento e 3 s por comando; depois do primeiro erro ou estouro o resto do comando não emite mais. Lento, com erro ou recusado, é ignorado em silêncio e o comando do forge sai igual.
*   **`forge modulo contexto --json`.** Foto de leitura com iniciativas (ativa, backlog ou entregue), estado e PR por feature, `wip_humano`, `modo` e `max_parallel_tasks`. Não grava nada, não segue link simbólico, tem limite de tamanho e trata o que lê como dado não confiável.

**`forge estimar`: quanto cada sessão e cada feature devem gastar de tokens (iniciativa 110)**

*A sessão interativa grava os tokens reais, lidos da transcrição do Claude Code (feat-110-01).* O `forge session record` ganha a flag `--transcricao <arquivo|auto>`: a Discovery, o `/nova-feature`, o `/novo-fix` e o `/implementar` em modo chat deixam de gravar só estimativa por bytes e passam a gravar `medicao: real`.

*   **Só contadores.** Lê da transcrição local (`~/.claude/projects/<projeto>/<sessão>.jsonl`) apenas `usage` (entrada, saída e cache) e `model`, mais o `uuid` do registro. Nenhum texto da conversa é guardado, impresso nem gravado.
*   **`auto`.** Procura a transcrição mais recente da pasta do projeto. Soma também a pasta de subagentes da sessão; se ela não existir, avisa uma vez.
*   **Sem dupla contagem.** Um cursor em `.forge/runtime/transcricao-cursor.json` faz cada registro somar só as mensagens novas. O `--dry-run` não grava o cursor.
*   **Flags à mão vencem.** `--tokens-input`, `--tokens-output`, os de cache e `--model` passados à mão valem mais que a transcrição.
*   **Nunca bloqueia.** Arquivo ausente, ilegível ou sem `usage`: grava estimado, avisa `transcrição não lida (<motivo>); tokens estimados` e sai com código 0.
*   **Caminho confinado.** Caminho que, com os links simbólicos resolvidos, fica fora de `~/.claude/projects/` é recusado com erro.

*`forge estimar` mostra a faixa de tokens por papel (feat-110-02).* O comando novo `forge estimar`, só de leitura, diz quanto uma sessão de cada papel (discovery, builder, reviewer e fix) costuma custar, sem inventar número quando a amostra é pequena.

*   **Rótulo pelo n.** Com n abaixo de 5 a linha é "sem estimativa" e mostra só os valores observados; de 5 a 14 é "amostra pequena" (mediana e mín–máx); a partir de 15 traz a mediana e a faixa p25–p75. O modelo mais usado só aparece com n a partir de 5 e sessões aprovadas.
*   **Real e estimado separados.** As duas medições ficam em linhas próprias e nunca são somadas; a linha estimada leva o aviso "estimado pelo forge (bytes), não medido".
*   **Saída honesta.** Sempre traz a definição de token (entrada+saída, com o cache em coluna própria quando houver), as datas da amostra e quantas sessões foram descartadas (resumo do archive, tokens zerados, valores inválidos e sem papel). `--json` dá a mesma informação.
*   **Entrada não confiável.** JSON malformado ou com campo faltando em `sdd/.metrics` é ignorado sem derrubar o comando.
*   **Golden do `--help`.** `forge --help` passa a listar o `estimar`; a classificação de sessão (`ClassificarSessao`) saiu de `cmd/` para `internal/monitor`.

*`forge estimar <iniciativa>` estima cada feature e a Discovery e o `/implementar` mostram (feat-110-03).* Antes de aprovar a spec e antes de começar cada feature, dá para ver quanto ela deve consumir de tokens. Quem não usa o comando não vê diferença.

*   **Estimativa por feature.** `forge estimar <iniciativa>` lê as specs, usa o `Tamanho` e a faixa de builder+reviewer das features já concluídas do mesmo tamanho (n de 5 em diante); sem amostra do tamanho, cai na faixa do papel, com a nota; sem nada, diz `sem estimativa` e deixa a feature fora da soma, contando quantas ficaram de fora.
*   **Total honesto.** A soma é `soma simples das faixas, não é intervalo de confiança`; medição real e estimada ficam em totais separados e nunca se somam. A saída mostra a definição de token, o método do percentil e o que foi descartado.
*   **`estimativa.md`.** O comando grava `sdd/discovery/<id>-<nome>/estimativa.md` de forma atômica, só dentro da iniciativa; `--dry-run` só imprime, `--congelar` carimba a do Gate 1 e uma congelada só é regravada com `--forcar`. Nada do texto da spec entra no arquivo, só nomes saneados e números.
*   **Onde aparece.** A Discovery roda o comando antes do menu final e o `/implementar` mostra a faixa de cada feature na pergunta.

*`forge estimar --calibracao` mede o erro da régua (feat-110-04).* A régua de tokens passa a medir o próprio erro: compara o que a estimativa congelada previu com o que as sessões reais gastaram. Quem não usa o comando só vê uma linha a mais no fim da saída de `forge estimar`.

*   **Erro por feature.** `forge estimar --calibracao` lê os `estimativa.md` congelados de `sdd/discovery/*` e `sdd/archive/discovery/*`, soma o real de cada feature (builder+reviewer, ou fix) e mostra o n avaliado, o erro mediano (`|real − estimado| / real`) e as 5 maiores diferenças; `--json` dá o mesmo. Só lê: nenhum arquivo é criado ou alterado.
*   **Só medição real conta.** Feature que só tem sessões estimadas aparece como `sem medição real` e fica fora do erro; real e estimado nunca se misturam. O que ficou de fora (sem sessões, real incompleto, nome repetido ambíguo, arquivo ilegível ou recusado) é contado e mostrado.
*   **Rótulo da régua.** `calibrando` até 14 features avaliadas; a partir de 15, `calibrada` se o erro mediano é de até 40 %, senão `fora da meta (erro mediano N %)`. `forge estimar` e `forge estimar <iniciativa>` mostram o rótulo na última linha. A meta é revisável.
*   **Arquivos como dado.** Nome e texto vindos de arquivo passam pela sanitização antes de chegar ao terminal; a leitura tem limite de tamanho e de iniciativas e recusa link simbólico, inclusive nas sessões de `sdd/.metrics`.

**Fatiamento vertical e Strangler: cada feature é uma fatia que entra sozinha (iniciativa 120)**

*   **O `/split-features` fatia por comportamento, não por camada (feat-120-01).** O passo 4 do `/split-features` passa a exigir que cada feature seja uma fatia vertical: entrega um comportamento observável, valida sozinha e entra sozinha na branch base. A ordem de baixo para cima vale só dentro da feature, e as duas guias de `docs/` mudam junto.
*   **O plano ganha as fatias e a validação (feat-120-02).** Ao planejar, o plano passa a ter a seção `Fatias e validação`: a fatia piloto, de baixo risco, vem primeiro, e cada fatia diz como é validada e como é revertida. Em migração de legado, o Strangler desvia por roteador, gateway ou feature flag uma fatia pequena (um fluxo ou endpoint), valida em produção e repete até aposentar o legado; construir o novo inteiro e virar a chave fica proibido. O plano aponta o critério de fatia do `/split-features` sem copiá-lo e troca a "única branch" por uma branch e um PR por feature, como manda a ADR-0022.

*O Reviewer confere o acoplamento de implantação (S-08) (feat-120-03).* O Reviewer passa a verificar se uma feature só funciona quando outra, ainda não mesclada, sobe junto.

*   **S-08 nas cinco listas.** A verificação entra no `sdd-governanca/SKILL.md`, no `pr-review.md`, no `revisar.md`, no agente `governance` do Claude e no chatmode do Copilot, citando `FLX-03`. Sem evidência literal no diff, o achado vira `duvida`.
*   **Contrato do parecer igual.** `verificacao` segue texto livre; `veredito.md` e o parser não mudam.
*   **SKILL.md alinhado ao modelo.** O arquivo do repositório fica idêntico ao `.tmpl` e dentro dos 2048 bytes do `P-24`.

**Avisos antes de atualizar:** siga a seção `## 5.4.0-beta` do [guia de atualização](https://github.com/nathanramorim/forge-sdd/blob/main/docs/atualizar.md). Em resumo:

*   **Aprovar a spec agora é mesclar o PR dela na principal.** Spec ou fix aprovado só numa branch, na `queue.json` ou num parecer não libera mais o Builder: mescle o PR da spec antes de implementar.
*   **Nenhum agente mescla na principal.** A barreira de PR (`pr_guard`) recusa `gh pr merge`, push e merge na principal vindos do agente. Para o agente mesclar um PR de feature, libere com `forge liberar-merge <pr>` no seu terminal; a liberação vale uma mescla, 24 h, e cai se o HEAD mudar.
*   **O modo `no-fim` exige a 5.4.0-beta.** Binário antigo recusa o valor e não avisa: atualize antes de gravar `Modo de revisão humana = no-fim`.

### Versão 5.3.6 — O Status Já Vem Atualizado (Beta)

Compatível com a 5.0.0 e inclui tudo da 5.3.5-beta. Ao perguntar o status, a lista já vem reconciliada com o GitHub: o `forge status` marca como entregue o que tem PR mesclado, separa as discoveries de backlog e sugere o `/archive` das iniciativas entregues. Um critério só de "concluída" vale para status, archive e doctor; a reconciliação acha o PR também pelo título; o `forge queue merged` aceita task com estado defasado; e o archive só registra "arquivada" depois de mover a pasta (fix-119-01).

*   **Em todos os modos.** Snapshot, status curto, `--full`, `--compact` e a abertura do `--live` consultam os PRs mesclados antes de mostrar. Na raiz principal, grava só as tasks com PR mesclado; a fila alterada pode ficar sem commit e entra no próximo PR da iniciativa ou do release. O status nunca arquiva: a iniciativa entregue continua em `sdd/discovery` com a sugestão `rode /archive`.
*   **Prazo de 4 s.** A consulta tem 4 s no total e 4 s por chamada do `gh`. Sem `gh`, sem rede, com o prazo estourado ou com VCS nenhum, o status mostra a fila como está, avisa `GitHub não consultado (<motivo>); lista pode estar defasada`, sai com código 0 e não grava nada.
*   **Cache curto.** Em `.forge/runtime/reconciliacao.json`, com a impressão digital das tasks pendentes. O status não chama o `gh` quando nada está pendente, ou quando as pendentes não mudaram e a última consulta tem menos de 10 min (2 min se ela falhou). O `forge queue reconcile` sempre consulta e renova o cache.
*   **Worktree só simula.** Fora da raiz principal o status roda em simulação e avisa `N task(s) entregue(s) não gravadas; rode forge status na raiz principal`.
*   **`--sem-reconciliar`** desliga a consulta. Os avisos do `gh` passam por saneamento antes de ir para o terminal.
*   **Task concluída:** `approved` e `merged`, além dos legados `completed` e `done`. Antes, o `completed` sumia do `status`, mas travava o `archive` e a reconciliação. O `forge queue merged` também aceita `done`, com o aviso de estado defasado, como o `completed`.
*   **Fix em `fixes/`:** com task na fila, a fila decide, e o ID curto (`fix-101-01`) casa o ID longo da fila (`fix-101-01-alinhar-...`), mas `fix-10-01` não casa `fix-101-01`. Fix dividido em features fica entregue quando todas as features citadas no `**Status:**` estão concluídas na fila. Fix aprovado sem fila, implementado ou em revisão segura a iniciativa, com o motivo. Fix em rascunho não segura mais: vai junto para `sdd/archive`, e o `archive` avisa "levou o fix ... em rascunho; retome com /novo-fix se ainda valer".
*   **Iniciativa:** entregue (fila toda concluída, ou sem fila com `Estado: concluida` no `status.md`), backlog (sem fila, sem o marcador e sem fix que segure) ou ativa. `Estado: concluida` com item aberto na fila é divergência: o `archive --concluidas` avisa e não arquiva.
*   **`forge status`:** mostra as ativas como antes, as de backlog numa linha `Backlog (N): 107, 109, ...` e, para as entregues, sugere `N iniciativa(s) entregue(s), rode /archive`. O status nunca arquiva sozinho.
*   **`forge doctor`:** novos avisos `iniciativa-entregue-nao-arquivada` e `fix-rascunho-em-iniciativa-entregue`.
*   **Pelo título.** O PR casa quando o prefixo convencional do título (do início até o `:`) começa por `feat` ou `fix` e traz o número exato da task sob o tipo dela. Exemplos: `feat(104-21b): …`, `fix-119-01: …`, `feat/84-03: …` e `feat(84-01, 84-02): …`, que serve às duas.
*   **Fronteira e tipo exatos.** Nada pode vir colado depois do número: `feat(104-21)`, `feat(104-21b1)` e `feat(104-21b-2)` não casam `feat-104-21b`, e `feat(169-01)` não casa `feat-69-01`. Cada palavra de tipo troca o tipo corrente: `fix(69-01)` não casa `feat-69-01`, e `feat(84-01) e docs(84-02): a` não casa `feat-84-02`.
*   **O que não conta.** Uma citação depois do `:` ("pré-requisito da feat-119-01c"), um título sem `:` e um prefixo com `revert` ou `reverte` não contam. O número precisa ser da própria iniciativa: o 77-01 só casa numa iniciativa `77-…`.
*   **Qualquer status.** O título vale para qualquer status; fora de concluída, sai o aviso de estado defasado.
*   **Ambiguidade.** Task com mais de um PR candidato, pela branch ou pelo título, não muda, e o aviso cita cada PR com a evidência ("#10 pelo título, #11 pela branch"). O título pode servir a várias tasks do mesmo PR, mas nunca a tasks de iniciativas diferentes; a branch da task segue a regra do PR disputado. Branch da spec e PR já registrado em qualquer task continuam fora.
*   **Fora desta entrega.** Por decisão do dono, a branch da iniciativa e os arquivos da spec não servem de evidência: são fracas demais para a reconciliação automática. O PR de consolidação e o PR com a iniciativa inteira se resolvem com `forge queue merged --pr`.
*   **Estado defasado vira merged, com aviso.** Além de `approved`, as tasks em `queued`, `review_pending` ou `completed` passam a `merged` com o PR e o instante do merge, e o comando imprime um aviso por task, no mesmo texto da reconciliação: "104-20a: estado local defasado (queued → merged, PR #371 informado à mão)". Com VCS nenhum, o aviso diz "merge local informado à mão". `approved` segue sem aviso.
*   **O que continua recusado.** Task em execução (`building`, `running`), `blocked` ou `changes_requested` recusa o lote inteiro sem gravar nenhuma task, com erro que cita a task, a iniciativa e o status. Task desconhecida segue como erro, `merged` segue terminal e idempotente, e `--pr` segue obrigatório com VCS github e proibido com VCS nenhum.
*   **Linha só depois do move.** O `forge archive` confere que a pasta saiu de `sdd/discovery` e chegou a `sdd/archive/discovery` antes de gravar `Iniciativa <id> concluída e arquivada`. Move que falha não grava nada, e a falha ao gravar a linha agora vira erro em vez de ser engolida.
*   **Sem linha repetida.** A linha já presente, em qualquer formato (`com sucesso.`, `: 7 features…`), não é repetida, e o move acontece mesmo assim. O ID é casado inteiro: a linha de `118-x` não conta para `18-x`. A regra fica em `pipeline.LinhasDeArquivo`, usada pelo archive e pelo doctor.
*   **Dois avisos no `forge doctor --harness`.** `arquivada-sem-mover` lista as iniciativas com a linha no progress-log e a pasta ainda em `sdd/discovery`; `arquivada-duplicada` lista os IDs com mais de uma linha. O doctor só avisa: não move pasta nem edita o progress-log.
*   **`/archive` não escreve a linha à mão.** A referência do comando proíbe registrar "arquivada" no progress-log fora do `forge archive`.

**Avisos antes de atualizar:** siga a seção `## 5.3.6-beta` do [guia de atualização](https://github.com/nathanramorim/forge-sdd/blob/main/docs/atualizar.md). Em resumo:

*   **O `forge status` passa a gravar a fila na raiz principal** quando acha PR mesclado; a mudança fica sem commit e entra no próximo PR. Para só olhar, use `forge status --sem-reconciliar`.
*   **Fix em rascunho não segura mais a iniciativa:** o `/archive` o leva junto para `sdd/archive`, com aviso.

### Versão 5.3.5 — Uma Versão do Forge em Todas as Janelas e o Guia de Atualização no Próprio Forge (Beta)

Compatível com a 5.0.0 e inclui tudo da 5.3.4-beta. O `forge up` não reaproveita mais janelas de outra versão e ganha `--reiniciar`; a fila recusa ser regravada por um forge mais antigo; o `forge doctor --harness` mostra a versão de cada worker; o `forge update` mostra o que rodar na versão nova; e o release só sai com a seção dele no guia de atualização (fix-104-21 e fix-118-06).

*   **Conferência antes de reconectar ou abrir.** O `forge up` lista os workers vivos do projeto (`monitor.WorkersAtivos`) antes de reconectar à sessão tmux existente ou de abrir as janelas do sistema. Com todos na versão do binário, reconecta como antes, sem aviso. Com algum de outra versão, ou anterior à 5.3.5, não reconecta: imprime cada worker (nome, PID, versão, origem) e sai com erro, por exemplo "a sessão forge já tem workers da 5.3.1-beta; rode forge up --reiniciar para fechá-la e abrir com a 5.3.5-beta". Binário `dev` não compara versão (feat-104-21c).
*   **`forge up --reiniciar`.** Fecha a sessão tmux do projeto (`tmux kill-session -t =<sessão>`, nome validado, alvo exato) e manda `SIGTERM` só para os workers do registro deste projeto (`.forge/runtime/workers`), reconferidos na hora do sinal: PID vivo, comando de worker forge e o mesmo processo que gravou o registro (início igual ao `iniciado_em`, com tolerância de 10 s, e mesmo binário). Um PID reaproveitado, mesmo por um worker de outro projeto, nunca recebe sinal; depois abre tudo com o binário atual. Nada achado só pelo texto do `ps` recebe sinal. Os workers sem registro (anteriores à 5.3.5) não são encerrados: o `up` lista o PID e o comando de cada um para você fechá-los à mão e sai com erro se algum continuar aberto. Com `--dry-run`, só imprime o `kill-session`, os PIDs e a lista.
*   **Detecção mais estrita e com o tmux.** O projeto é reconhecido no texto do `ps` pelo caminho inteiro: `/x/proj` não casa com `/x/proj-2`, `/x/proj 2`, `/x/proj (1)` nem `/x/proj&co`. O worker é reconhecido pelo comando (`<bin> worker --role ...`), o que inclui o painel do `forge up` no tmux, antes invisível. Só conta o executável do forge (`forge`, `forge-sdd` ou o binário atual). O `forge worker` também encerra com `SIGHUP`, quando a janela fecha, e apaga o próprio registro. Isso vale para a recusa do `up`, a contagem de workers e o `doctor`.
*   **A sessão tmux nova usa o binário atual.** Ela recebe `FORGE_SDD_BIN` e o diretório do binário no início do `PATH` (`tmux set-environment`), e o painel aberto pelo `new-session` exporta as duas variáveis, para o agente do modo live chamar o mesmo `forge`.
*   **Menu.** Em "Iniciar esteira", com worker de outra versão aberto, o menu lista os workers e pergunta se fecha e abre com a versão atual (padrão: não). O sim roda o `up` com `--reiniciar`; o não volta ao menu sem abrir nada.
*   **A fila guarda a versão que a gravou.** `queue.json` e os arquivos de `state/` ganham o campo `escrito_por`. Todo ponto que grava a fila (`Save`, `WriteFeatureState`, a mudança de status das tasks, `SetOrigem` e `AddItem`) carimba a própria versão e, antes de gravar, confere a do arquivo em disco (feat-104-21b).
*   **Forge mais antigo não apaga campos novos.** Se a fila ou o estado foram gravados por uma versão mais nova, o comando falha com "a fila foi gravada pela 5.3.6-beta e este binário é a 5.3.5-beta; atualize o forge e reabra as janelas com forge up --reiniciar", e o arquivo fica intacto. Mesma versão, versão mais antiga, arquivo sem carimbo e binário `dev` gravam como antes.
*   **Worker mais antigo sai sem gravar.** Ao iniciar, o `forge worker` compara a própria versão com a dos outros workers vivos e com a das filas. Se algum for mais novo, ele avisa, apaga o próprio registro e sai com erro, sem reivindicar job nem tocar o barramento. Se só houver workers mais antigos, ele avisa e segue.
*   Binários 5.3.1 a 5.3.4 não conhecem o campo: contra eles valem o aviso do worker novo, o `doctor` e o `forge up`.
*   **Modo por feature (`state/`):** depois que a 5.3.5 grava um `state/<sid>.json`, um binário anterior para com `unknown field "escrito_por"` em vez de apagar campos; voltar a uma versão anterior exige editar esses arquivos à mão.
*   **O worker grava a própria versão.** Ao iniciar, o `forge worker` (inclusive o despachante live) grava `.forge/runtime/workers/<nome>.json` com nome, papel, PID, versão e caminho do binário, e apaga o arquivo ao sair normalmente. O nome é validado antes de montar o caminho, e nome que tenta sair da pasta é recusado (feat-104-21a).
*   **Um critério só de worker vivo.** `monitor.WorkersAtivos` cruza os despachantes do projeto vistos pelo `ps` com os registros, pelo PID: versão exata pelo registro, versão deduzida do caminho do cache do npm, ou "anterior à 5.3.5" quando o processo vivo não tem registro. Registro de PID morto não conta. A contagem de workers ativos (despacho da fila, Go do pipeline e checagem de fila sem worker do `doctor`) passa a usar esse critério.
*   **`forge doctor --harness`, checagem `workers`:** lista só os workers deste projeto, com a versão de cada um (`forge-builder pid 123 5.3.5-beta (registro)`). Algum de outra versão, ou anterior à 5.3.5, vira aviso com a sugestão de `forge up --reiniciar`; o doctor não encerra processos nem executa binários. O `ok` informa quantas versões antigas há no cache do npm, sem apagar nada.
*   A comparação de versão (pré-lançamento antes da final) passa a ter uma casa só, `config.VersaoMenor`, usada pelo `doctor` e pelo `monitor`.
*   **Aviso do cache no launcher do npm.** Depois de garantir o binário, o `npm/bin/run.js` lista as pastas irmãs no cache (`<cache>/forge-sdd/<versão>/`) com nome de versão e avisa, no stderr, que há binários de outras versões e que uma janela antiga pede `forge up --reiniciar`. Cada versão é avisada uma vez (marcador `.avisado-<versão>` na pasta da versão atual); nada é executado nem apagado, e qualquer erro é silencioso, sem mudar o código de saída (feat-104-21d).
*   **Testes do launcher com `node --test`.** `npm/test/run.test.js` cobre o aviso com outra versão, só a versão atual, a segunda execução e a pasta ilegível, sem rede; os testes não vão para o pacote npm (feat-104-21d).
*   **Seção `## 5.3.5-beta` no guia de atualização.** O `docs/atualizar.md` traz os passos já conhecidos da 5.3.5: mesmo binário em todas as janelas, `forge up --reiniciar` quando houver sessão de outra versão, o worker mais antigo que para sem gravar e o `forge doctor --harness` com a versão de cada worker. O commit de release completa a seção (feat-104-21d).
*   **Passos do guia no fim do `forge update` e do `--dry-run`.** Depois de uma troca de versão, o update imprime as seções de `docs/atualizar.md` das versões maiores que a do projeto e até a nova, da mais antiga para a mais nova, e por último o link do guia (que cobre "Em toda atualização"). Mesma versão, downgrade ou só troca de sufixo: nada. Versão desconhecida (projeto em `dev`, ou destino acima da maior seção do guia): o link, com as seções conhecidas do intervalo (feat-118-06e).
*   **Guia embutido no binário.** `docs/atualizar.go` embute `docs/atualizar.md` (fonte única, sem cópia do texto em código ou template) e `guia.Intervalo` filtra as seções pela versão, com `config.CompareVersions` (feat-118-06e).
*   **P-30 no `forge gate --base`.** O commit `release: X.Y.Z` reprova sem a seção `## X.Y.Z` (ou `## X.Y.Z-beta`) em `docs/atualizar.md` com pelo menos um passo (item de lista ou bloco de código). Sem commit de release na branch, ou em projeto sem o guia, o P-30 passa; o release que apaga o guia reprova (feat-118-06d).
*   **Pacote `internal/guia`.** Lê as seções do guia de atualização (`Secoes`, `TemPasso`, `Secao.DaVersao`) e é a leitura única para o gate e, em seguida, o `forge update`. A detecção do commit de release passa a ser uma só para o P-28 e o P-30 (feat-118-06d).
*   **A skill `release-beta-forge-sdd` ganha o passo do guia:** logo depois das notas no `history.md`, o release escreve a seção `## <versão>` em `docs/atualizar.md` com o que rodar antes e depois e os cuidados; sem nada a rodar, o item "Nada a rodar além de Em toda atualização". A skill aponta para o guia sem copiar o conteúdo dele, e o P-30 do gate reprova o release sem a seção (feat-118-06f).

**Avisos antes de atualizar:** siga a seção `## 5.3.5-beta` do [guia de atualização](https://github.com/nathanramorim/forge-sdd/blob/main/docs/atualizar.md). Em resumo:

*   **Feche as janelas e os workers abertos por versões anteriores antes de atualizar.** Nenhum binário até a 5.3.4 respeita a guarda nova da fila. Depois, se o `forge up` recusar, rode `forge up --reiniciar` e feche à mão os workers antigos que ele listar.
*   **Modo por feature (`state/`):** depois que a 5.3.5 grava na fila, um binário anterior deixa de lê-la (erro `unknown field "escrito_por"`); voltar de versão exige editar esses arquivos à mão.

### Versão 5.3.4 — A Fila Sabe do Merge e o Aprendizado Fecha Sozinho (Beta)

Compatível com a 5.0.0 e inclui tudo da 5.3.3-beta. A fila passa a registrar o merge (status `merged`, `forge queue merged` e `forge queue reconcile`) e só o merge libera a dependente; o achado repetido vira lição e, na terceira feature, skill proposta para você aprovar; o `forge gate` ganha o P-27, o P-28 e o P-29 e o `forge context` entrega as lições das regras (fix-104-20 e fix-106-41).

*   **Novo status `merged`, terminal, depois de `approved`.** Cada task da fila ganha os campos opcionais `pr` e `merged_at` (RFC 3339); filas antigas seguem válidas e o estado por feature (`state/<sid>.json`) preserva os dois campos (feat-104-20a).
*   **`forge queue merged <task-id>... --pr <n>`** marca as tasks `approved` como `merged` logo depois do merge, na raiz principal. Várias tasks de um PR vão no mesmo comando; a iniciativa vem de `--iniciativa` ou do prefixo do task ID, sem depender da branch. `--pr` é obrigatório com VCS `github` e proibido com `nenhum`; o comando não chama `gh` nem a rede. Task fora de `approved` recusa o lote inteiro sem gravar nada, citando o status atual.
*   **O número do PR fica na task:** `forge pipeline pr-opened` grava o `pr` nas tasks do job, e `forge queue review --pr <n>` também.
*   **`merged` aparece como concluída em todo lugar** (`forge status`, painel, arquivamento, limpeza de worktree), por uma regra única, `queue.Concluida`. Nesta fase a dependência ainda libera com `approved` ou `merged`; exigir só `merged` fica para a próxima etapa.
*   **Um parecer registrado sobre uma task `merged` não muda o status dela:** o parecer é gravado e a task segue `merged`.
*   **Novo `forge queue reconcile [--iniciativa <id>] [--dry-run]`.** A fila é cache; o estado do PR é a verdade. O comando lista os PRs mesclados pelo `gh` uma vez (até 300) e faz no máximo 20 consultas avulsas para PRs registrados que não vieram na lista, com prazo de 10 s por chamada, sem terminal, e 30 s no total. As tasks com PR mesclado viram `merged` (feat-104-20b).
*   **Task com PR registrado: o PR decide.** Mesclado promove; aberto ou fechado sem merge não muda nada. Task antiga sem PR casa pela branch do mesmo tipo e número (`fix/69-01-...` com `fix-69-01`, `feat/...` com `feat-`); a única exceção é a feature nascida de um fix (`**Origem:** fix-...` na spec, como `feat-104-19a` em `fix/104-19a-...`), e só quando nenhum fix com esse número existe na fila, em `fixes/` ou no arquivo. As branches declaradas nas specs dos fixes (`**Branch da spec:**` ou `**Branch:**`) e os PRs já registrados em outra task ficam fora. Sem candidato, com mais de um PR candidato, ou com um PR que serve a mais de uma task, nada muda e sai um aviso que manda usar `forge queue merged --pr <n>`.
*   **A saída é curta:** as tasks concluídas sem PR candidato viram uma linha só ("N task(s) concluída(s) sem PR candidato; use --verbose para listar"); `--verbose` lista uma a uma. Os ambíguos, os de estado defasado e os pulos continuam linha a linha.
*   **Status defasado também é promovido, com aviso.** Uma task `queued` ou `review_pending` cujo PR já foi mesclado vira `merged` com o aviso `estado local defasado (<status> → merged, PR #n)`: um PR só é mesclado depois do parecer conforme do HEAD. `merged` nunca regride.
*   **Sem `gh`, sem login, sem rede ou com o prazo estourado, a fila não é tocada:** o comando sai com código 0 e imprime `aviso: reconciliação pulada: <motivo>`. Com VCS `nenhum`, avisa que não há PR para consultar. `--dry-run` lista o que mudaria sem gravar.
*   **Agora só `merged` libera a dependente.** No `forge queue next --batch` e no `forge queue opcoes`, uma task `approved` (parecer conforme, PR ainda aberto) não libera quem depende dela: a dependente aparece em "Bloqueada" com "espera X mesclada". Encerra a etapa transitória da 20a.
*   **O `forge queue opcoes` avisa das tasks aprovadas que aguardam merge** ("N task(s) aprovadas aguardam merge; depois do merge rode forge queue merged ou forge queue reconcile"), também no campo `aguardam_merge` do `--json`. Ele continua só leitura e sem rede.
*   **Agora o agente fecha o ciclo do merge sem devolver a você.** Depois do merge (o dele ou o seu, quando você avisa), ele marca as tasks do PR como mescladas na raiz principal e reconcilia a fila; o merge e o `gh pr ready` continuam com você (regra "Quem executa" em `.agents/rules/sdd-fluxo-e-portao.md`, `forge queue merged <tasks> --pr <n>` e `forge queue reconcile`, feat-104-20c).
*   **O `/implementar` reconcilia a fila antes de perguntar o que executar.** Uma feature só fica bloqueada enquanto a dependência não estiver `merged` (`implementar.md`, seção 3).
*   A documentação de fluxos e conceitos passa a mostrar `approved → merged` e as regras `queue.Mesclada` (dependência) e `queue.Concluida` (exibição).
*   **O achado do parecer ganha identidade.** O campo opcional `padrao` (slug de até 48 caracteres) forma com a regra a assinatura `<regra>/<padrao>`, por exemplo `FLX-03/pr-fora-do-template`. O registro recusa slug com `/`, `..` ou maiúscula; parecer antigo, sem `padrao`, continua válido e não conta (feat-106-41a).
*   **Quem grava a lição é o Go, no registro do parecer.** `forge queue review` (na fila e fora dela) e `forge bus review` conferem cada `violacao` ou `duvida` com `padrao`: se a assinatura já apareceu num parecer de outra feature, gravam a lição em `sdd/memory/licoes/<regra>.md` e no `lessons.md` com a marca `[<assinatura>]` e mostram `lição gravada: ...`. Rodadas da mesma feature contam uma vez, a lição não se repete e o orçamento de 2 KB continua valendo.
*   **Vocabulário reaproveitado.** `forge lessons padroes [--rule <ID>] [--json]` lista as assinaturas já vistas, com as features e se já há lição; o reviewer reusa o slug da classe. `forge lessons add --padrao <slug>` (exige `--rule`) grava a marca numa lição manual, que entra na mesma contagem.
*   A gravação de lições saiu de `cmd/` para `internal/licoes`, a casa única que a fila e o pipeline chamam. O `scripts/licoes.py` lê a marca e a preserva ao regravar.
*   **Quem conta a terceira repetição é o Go.** `forge skills propose --reincidencias [--dry-run] [--json]` propõe uma skill para cada assinatura `<regra>/<padrao>` vista em 3 ou mais features distintas: `.agents/skills/reincidencia-<regra>-<padrao>/SKILL.md`, com `status: proposed`, `assinatura:` no frontmatter e as correções distintas dos pareceres como passos. Assinatura que já tem skill `proposed` ou `approved` não gera outra, e uma pasta com o mesmo nome nunca é sobrescrita (feat-106-41b).
*   **Fim de onda automático.** O registro do parecer na fila que deixa a iniciativa sem item em construção nem aguardando revisão roda as propostas e mostra `skill proposta: ...; o dono aprova com forge skills approve <slug>`. O `forge archive` faz o mesmo antes de mover as iniciativas. Aprovar continua só com o dono: a proposta não se aprova nem sincroniza adaptador.
*   **`candidate_skill` preenchido pelo Go.** `forge queue review` e `forge bus review` preenchem `name`, `reason: DUP-05` e `proposed_path` quando uma assinatura do parecer chega à terceira feature; o `candidate_skill` vindo do agente é mantido. O relatório da Governança só lista as propostas pendentes.
*   A gravação atômica de arquivos foi para `internal/atomico`, para a fila poder usar `internal/skills` sem ciclo de import.
*   **Três checagens novas no `forge gate`.** O P-27 compara o corpo do PR (`--pr-body`) com o `.github/pull_request_template.md`: seção ausente, fora de ordem ou texto-modelo sem preencher. Nesta versão ele **só avisa**, sem reprovar. O P-28 reprova a entrada do `sdd/releases/history.md` que não segue `
*   **As lições chegam ao Builder sem depender do prompt do Líder.** O `forge context <task>` ganha, depois das rules, a seção `## Lições das regras`, com as entradas de `sdd/memory/licoes/<ID>.md` dos IDs citados pela spec e pela fila, uma linha `lições: N de <ID>` por regra e as mais recentes primeiro (feat-106-41d).
*   **Teto de 1 KB.** A seção escolhe por rodada (a mais recente de cada regra, depois a segunda...), para uma regra não ocupar o teto sozinha; a entrada que não cabe é cortada com reticências ou fica de fora. Regra que a task não cita não entra, e sem lições a seção não aparece.
*   A leitura por regra é a de `internal/licoes` (`LicoesDaRegra`), a mesma casa da gravação. A skill do Builder e o job do pipeline só pedem o `lessons.md` inteiro quando o contexto não trouxe lições.

**Avisos antes de atualizar:**

*   **Use o mesmo binário em todas as janelas (sessão e workers).** Um binário anterior apaga `pr` e `merged_at` ao regravar o `queue.json` e pode fazer `merged` regredir; no modo por feature (`state/`), um binário anterior deixa de ler a fila da iniciativa. Limpe o cache antigo em `~/.cache/forge-sdd/<versão-antiga>`.
*   **Rode `forge queue reconcile` uma vez depois de atualizar:** filas antigas com tasks `approved` já mescladas deixam de liberar as dependentes até a reconciliação (ou o `forge queue merged`).

### Versão 5.3.3 — O Agente Executa Sozinho e o Terminal Volta ao Menu (Beta)

Compatível com a 5.0.0 e inclui tudo da 5.3.2-beta. O agente passa a fazer o que não precisa de você (subir o worker, rodar o gate, abrir o PR em draft, conferir o `gh`), o `/implementar` pergunta uma vez e roda em paralelo, o terminal volta a ser escolhido pelo menu e o lock da iniciativa deixa de ter dois donos (fix-104-19, fix-115-02 e fix-104-18).

*   **Acabou a pergunta a cada comando.** O agente só para quando a decisão é sua: produto, gate humano (Aprovação da spec, [Seguir], [Continuar], merge) ou ação irreversível; o resto ele executa, confere e relata (passo PLAN das instruções raiz, feat-104-19a).
*   **Agora o agente não manda você abrir outro terminal.** Login interativo do `gh`, decisão de produto, gates e ação bloqueada por permissão continuam com você; `gh auth setup-git`, `forge gate`, subir o worker ou os subagentes e abrir o PR em draft ficam com ele (regra "Quem executa" em `.agents/rules/sdd-fluxo-e-portao.md`, no lugar de "Modo de trabalho"; o `/toca-ai` aponta para ela).
*   **Depois do `forge dispatch`, o agente segue sozinho até o parecer.** Sem worker ativo, o `dispatch` orienta o próprio agente a rodar `forge worker --role builder --once` em segundo plano e, ao chegar em `review_pending`, `forge worker --role reviewer --once`; com worker ativo, só manda acompanhar o job. Nenhuma das mensagens fala mais em outro terminal, painel ou `forge up` (feat-104-19b).
*   **O `/implementar` (modo pipeline) e o passo 9 do `/split-features` não param mais em "entregue ao Builder".** O agente roda o worker (ou subagentes no chat), acompanha o job e relata o PR em draft com a Camada A e a Camada B; pendência do gate continua com você. O `forge doctor` e o `forge pipeline toca-ai` trocam o "inicie os workers" pela mesma orientação.
*   **A regra "Quem executa" passa a listar a ação irreversível entre o que fica com você**, alinhada ao passo PLAN das instruções raiz.
*   **O `/implementar` pergunta uma vez só o que você quer executar.** O novo `forge queue opcoes [--json]` lista as features inteiras executáveis, depois as tasks soltas e, por último, as bloqueadas com o motivo ("espera X mesclada"). A skill faz uma pergunta de seleção múltipla (até 4 opções por pergunta, paginando de 4 em 4) e o que depende de algo não mesclado não pode ser marcado (feat-104-19c).
*   **Acabou a confirmação entre uma task e outra.** A seleção já é a confirmação: o que foi marcado roda em paralelo até `builder.max_parallel_tasks`, um worktree isolado por unidade, e cada feature inteira vira uma branch e um PR em draft com todas as tasks dela, com Camada A e Camada B.
*   O `forge queue handoff`, depreciado pela ADR-0021, continua como estava; o comando novo tem outro nome para não quebrar quem ainda usa as flags antigas.
*   **Agora a checagem roda do jeito das janelas:** sem terminal, sem prompt do git (`GIT_TERMINAL_PROMPT=0`) e com SSH em `BatchMode`. Ela confere o login do `gh`, o escopo `workflow` do token, o helper de credencial do git (com remoto HTTPS) e o acesso de push (`git ls-remote origin HEAD` e a permissão no repositório).
*   **O `forge up` e o `forge doctor` mostram as mesmas linhas.** Os dois usam a mesma checagem e a mesma formatação. Sem login, ou com push negado, o `forge up` não abre as janelas.
*   **Sem o escopo `workflow`, o aviso vira bloqueio quando um job pendente do Builder mexe em `.github/workflows/`.** Com a pasta no projeto e nenhum job tocando nela, fica só o aviso.
*   **O forge nunca roda `gh auth login` nem `gh auth refresh`.** Os dois aparecem só como ação para você rodar. O `gh auth setup-git` é oferecido no `forge doctor`, com confirmação e só com terminal; sem terminal, com `--yes` ou com `--dry-run`, só aparece o aviso.
*   **A conta e os escopos do token nunca aparecem na saída** (`SEG-05`). Uma falha de SSH vira um motivo legível: chave recusada, `SSH_AUTH_SOCK` ausente (comum no tmux) ou host fora do `known_hosts`.
*   **Sem rede, sai um aviso e as janelas abrem.** DNS que não resolve, rede inalcançável ou prazo estourado viram o aviso "sem rede", sem sugerir `gh auth login`. Antes de conferir, o forge mostra "conferindo gh e acesso de push…", e cada comando tem prazo de 10 s.
*   **Nova opção "Onde abrir as sessões (janelas do sistema ou tmux)" em Configurações**, que grava `terminal` no `.forge/config/forge.json`. "Janelas do sistema" grava `auto`, que continua abrindo janelas do sistema (ADR-0026 D-1); "tmux (3 painéis)" grava `tmux`. Esc volta sem gravar.
*   **Sem o tmux no PATH, a opção aparece como "tmux (3 painéis) (tmux não encontrado no PATH)".** Escolher grava `tmux` mesmo assim, e o `forge up` abre em janelas sem aviso (ADR-0026 D-2). No Windows nativo, o tmux não é oferecido; a opção serve para limpar um `terminal: tmux` vindo de outro sistema.
*   **O modo ao vivo fica alcançável pelo menu** depois de gravar `tmux`. Voltar para as janelas com `session_mode: live` gravado grava também `headless` e avisa "Modo ao vivo exige tmux: o modo de sessão voltou para headless." (ADR-0026 D-3).
*   **Dois coordenadores não recebem mais o mesmo lock.** Na recuperação de um lock vencido, um podia apagar o lock que outro acabara de criar, e os dois seguiam como donos. Agora toda leitura seguida de mudança do lock (adquirir, renovar e liberar) acontece sob um guarda do sistema operacional, `<iniciativa>.lock.guarda`: `flock` no Linux e no macOS, `CreateFile` exclusivo no Windows, só com a biblioteca padrão (feat-104-18a, ADR-0037).
*   **Processo que morre solta o guarda sozinho.** Não há mais descarte por idade: o guarda antigo `.tomada` e o laço de tentativas saíram. Se o guarda não sai em 10 s, o erro é "guarda do lock ocupado", que conta como lock ocupado e nunca como posse perdida.
*   **Erro de leitura não apaga lock válido.** Só lock vencido, ilegível ou que não é arquivo regular é recuperado; um erro de E/S volta para quem chamou. Cada aquisição tem a sua `posse`: uma aquisição antiga do mesmo dono e PID não renova nem libera a nova.

**Avisos antes de atualizar:**

*   **Encerre os coordenadores e workers antes de atualizar:** um binário antigo não respeita o guarda novo do lock (ADR-0037).
*   **Windows:** a correção do lock foi compilada e conferida com `go vet` para Windows, mas os testes dela rodaram só em Linux e macOS.
*   **O "Abrir" do menu passa a conferir o `gh` e o push:** sem login ou com push negado, as janelas não abrem; sem rede, só sai um aviso.

### Versão 5.3.2 — O `forge up` Pergunta Uma Vez e o `gh` Substitui o MCP do git (Beta)

Compatível com a 5.0.0 e inclui tudo da 5.3.1-beta. Conserta o `forge up` que percorria a escolha de agente a cada abertura e repetia a pergunta dos worktrees em todas as janelas, com uma lista de worktrees que oferecia pastas que não eram worktree (fix-97-02).

*   **Agora o "Iniciar esteira" pergunta os worktrees ociosos uma vez só, no começo.** As janelas do Builder e do Reviewer (`forge worker`) e o `forge inbox` nunca perguntam. O `up` aberto pelo menu não repete a pergunta, e o `forge up --dry-run` não pergunta nem remove nada.
*   **Novo atalho "Abrir com o salvo".** Com o agente de cada sessão já gravado, o menu mostra o resumo (agentes, permissões, modo e onde abre) e oferece Abrir ou Reconfigurar. Abrir pula as perguntas e só para se a checagem encontrar um bloqueio; Reconfigurar segue o fluxo de sempre. Na primeira vez o menu vai direto para a configuração.
*   **As falhas da limpeza viram uma linha.** Em vez de um erro por worktree, sai `N worktree(s) não removido(s); detalhe em forge pipeline worktree gc`. O rótulo de cada worktree na pergunta usa a mesma entrada do `gc` (`nome` ou `job/task`).
*   **Nova opção "Limpar worktrees ociosos" no Diagnóstico do menu**, que roda o mesmo `forge pipeline worktree gc` da linha de comando.
*   **Agora a lista de worktrees ociosos vem do git.** Só entra o que o `git worktree list` registra sob `.forge/runtime/worktrees`; uma pasta comum, um registro sem pasta e um worktree com outro worktree dentro nunca são oferecidos. Um worktree de um nível (`.forge/runtime/worktrees/<nome>`) vira uma única entrada, em vez de uma entrada por subpasta.
*   **Agora a remoção é por caminho conferido.** O caminho precisa estar dentro de `.forge/runtime/worktrees` e constar na lista do git. O worktree de um nível é removido sem `--force`: o git recusa se houver alteração ou arquivo não rastreado, e o forge ignora a configuração `status.showUntrackedFiles` do usuário nessa conferência. Worktree travado (`git worktree lock`) nunca é marcado como seguro.
*   **Novo `forge pipeline worktree gc --remover <entrada>`** (repetível), para limpar sem terminal interativo: remove só as entradas pedidas, sem confirmação, recusa a entrada que não está na lista ou está protegida, segue com as demais e sai com erro se alguma foi recusada ou falhou. `--dry-run` vence `--remover` e não remove nada. O `gc` imprime uma linha por entrada, no formato `[pode remover] <entrada>: <motivo>`.
*   **O Builder cria o worktree da tarefa pelo comando certo.** O `worker-job.md` passa a mandar usar `forge pipeline worktree add --id <job> --task <task>`, que cria o layout `<job>/<task>`.
*   **Novo comando de chat `/limpar-worktrees`** (Claude, Gemini e Copilot). O agente roda `forge pipeline worktree gc --dry-run`, oferece numa pergunta de múltipla escolha só as entradas marcadas `[pode remover]` e remove as que você marcar com `forge pipeline worktree gc --remover <entrada>`. Sem entrada segura, ele avisa e para; nada é removido sem a sua escolha.
*   **Sem tmux, sem aviso:** com o tmux escolhido (`--terminal tmux` ou `terminal: tmux` no `forge.json`) e ausente, as sessões abrem em janelas do sistema sem aviso e sem dica de instalação, e a checagem do menu deixa de perguntar "Há avisos acima. Abrir mesmo assim?" por causa disso (`feat-97-06`). Com `session_mode: live`, continua a linha que informa a troca para `headless`.
*   **Sem o MCP do git:** o projeto novo não traz mais o servidor `git` (`uvx mcp-server-git`) no `.vscode/mcp.json` nem no `.gemini/mcp.json`; o `context7` continua. As instruções orientam o `gh` para PR e checks e o `git` pelo terminal (`feat-97-08`, ADR-0036).
*   **O forge confere o `gh`:** com VCS `github`, o `forge init`, o `forge update` e o `forge doctor` conferem se o `gh` está instalado e autenticado (`gh auth status`, sem mostrar a saída). Faltando o `gh`, mostram o comando do gerenciador do sistema e perguntam "Instalar o gh agora com `<comando>`?"; só instalam depois do sim. Sem terminal, com `--yes` ou com `--dry-run`, só avisam. O login continua com você (`gh auth login`).
*   **Seu `mcp.json` editado fica como está:** o `forge update` tira a entrada `git` só do `mcp.json` igual ao que o forge publicou. Editado por você, o arquivo é mantido, com aviso e `mcp.novo.json` ao lado para revisar.
*   **tmux no doctor:** com `terminal: tmux` no `forge.json` e sem o tmux no PATH, o `forge doctor` mostra o comando que o instala; o forge não o instala (ADR-0026 D-4).

**Avisos antes de atualizar:**

*   **`mcp.json`:** o `forge update` passa a tratar o `.vscode/mcp.json` e o `.gemini/mcp.json` como arquivos gerenciados. Antes ele sobrescrevia sempre; agora, se você editou o arquivo, ele fica como está e o novo vai para `mcp.novo.json`.
*   **`forge worker` e `forge inbox`:** deixam de perguntar sobre worktrees ociosos. Para limpar, use o menu, `forge up`, `/limpar-worktrees` ou `forge pipeline worktree gc`.
*   **Instalação do `gh` no Debian/Ubuntu:** `apt-get install gh` sem o repositório oficial do GitHub CLI pode trazer um pacote antigo. Se o `gh` instalado falhar ao abrir PR, siga https://github.com/cli/cli/blob/trunk/docs/install_linux.md.

### Versão 5.3.1 — Regras para as Telas e Aprovação da Spec com Nome Claro (Beta)

Compatível com a 5.0.0 e inclui tudo da 5.3.0-beta. O portão e o registro de parecer ficaram mais exigentes: leia os avisos abaixo antes de atualizar um projeto em andamento.

*   **Agora o forge orienta também as telas do seu projeto.** Quatro regras para quem tem interface: voltar devolve a pessoa para onde estava, o texto fala a língua do público, o front é separado em módulos e camadas e a acessibilidade básica é cumprida (`UXI-01` a `UXI-04` e a rule `sdd-frontend-e-ux`; no projeto existente, a atualização acrescenta a seção na Constituição sem alterar as suas linhas).
*   **Agora a regra de frontend mira os arquivos de tela.** A rule aponta `.ts` e `.js` em pastas como `components`, `pages` e `views`, e `.kt` e `.swift` pela convenção de nomes e pastas de tela. É indicação para o agente e pode errar (um `views` de servidor entra, uma tela fora dessas pastas pode ficar de fora); ajuste os `globs` se o seu projeto for organizado de outro jeito.
*   **Agora a aprovação tem um nome que diz o que você está aprovando.** "Aprovação da spec" substitui "Gate 1" nas skills, mensagens e modelos do forge, e o registro novo é `Aprovação da spec: aprovada`. A linha antiga `Gate 1: aprovado` continua sendo lida, nada é regravado nas suas iniciativas e a Constituição que você já tem não é reescrita (veja o aviso sobre outras formas de escrever).
*   **Agora o portão avisa quando falta o plano de uma iniciativa.** O `forge gate` confere o `plan.md` da iniciativa que tem `discovery.md`, quando a spec avaliada é dela ou quando ela já está aprovada (`P-26`). No modo de observação, que é o padrão, ele mostra a falha e segue; no de bloqueio, falha.
*   **O agente passa a receber o caminho das instruções de cada etapa.** Os textos do forge mandam ler o arquivo em `.agents/skills/sdd-*`, sem a ferramenta Skill, para reduzir o erro `Unknown skill`; é orientação em texto e não impede o erro. Se o seu `CLAUDE.md` é próprio, copie a linha do passo ACT que vem no `CLAUDE.novo.md`: "leia o arquivo da skill em `.agents/skills/sdd-*` (sem a ferramenta Skill), só o do comando".
*   **A atualização deixa de dizer que você editou uma regra que ninguém editou.** Em projetos com a rule `sdd-fluxo-e-portao` no texto das versões 5.2.1-beta a 5.3.0-beta, ela passa a receber a versão nova, sem o aviso falso; quem editou a rule de verdade continua com o arquivo como está e recebe a versão nova num `.novo.md`.
*   **Agora as instruções não apontam mais para um arquivo que não existe.** O forge não cria o `sdd/FLOW.md` e deixa de citá-lo nas instruções e na skill de operação; instrução que é sua mantém a citação, e um `sdd/FLOW.md` seu não é tocado.
*   **Veja quando os seus arquivos são reescritos.** O `forge update` só reescreve as instruções e skills que já existem com `--upgrade`, `--version` ou a versão escolhida no modo interativo (ali o `--upgrade` só pré-seleciona). Acrescentar um agente sozinho não as reescreve; remarcar no modo interativo um agente já instalado reinstala os arquivos dele.
*   **Agora dá para registrar o parecer da revisão sem o pipeline.** O `forge queue review` ganha `--head` e, para spec ou entrega fora da fila, `--fora-da-fila --ponto spec|entrega`: informe o SHA completo do commit revisado, sem mudança sem commit, e, na iniciativa da branch (ou de `--iniciativa`), a barreira de PR passa a ver o parecer. Ele vale só para esse commit e não aprova a spec nem libera a construção.
*   **Agora o forge registra um parecer por vez em cada cópia do projeto.** Os comandos `forge queue` que escrevem na fila (como `enqueue`, `next`, `complete` e `review`) esperam a vez por até 30 segundos e, sem consegui-la, falham sem gravar. Se nenhum comando estiver rodando, apague `sdd/.runtime/queue.lock`. A cópia de parecer feita pelo pipeline e um forge antigo rodando junto ficam fora dessa trava, e `sdd/.runtime` como link simbólico passa a ser recusado.
*   **Atenção ao plano que falta:** projeto com iniciativa aprovada, com `discovery.md` e sem `plan.md`, passa a reprovar no portão, e o PR aberto pelo pipeline é recusado até o plano ser criado (passo 7 do `/discovery`); o PR automático do `forge queue review` não passa pelo portão. Reprova também quando a spec avaliada é de uma iniciativa com `discovery.md` e sem plano, mesmo antes da aprovação.
*   **Atenção a como a aprovação está escrita:** textos livres como `Gate 1: aprovado hoje`, `aprovado - Fulano`, `aprovado com ressalvas`, `aprovado!` ou `aprovado;` deixam de contar. Use `Aprovação da spec: aprovada`, sozinha ou seguida de data, `por Fulano` ou um comentário entre parênteses. Exceção: fora do modo avançado, o `/toca-ai` ainda aceita a iniciativa que já tem `queue.json`.
*   **Atenção à violação registrada sem commit:** `violacao` vigente na fila sem commit (como a registrada sem `--head`, inclusive antes desta versão) barra todo `conforme` com `--head`, em qualquer iniciativa, mesmo após commit novo. Só sai quando a própria task passa por `queue next`, `queue complete` e nova revisão; antes disso, ela só aceita outra `violacao`. Já a registrada com `--head` barra aquele commit, e um commit novo libera.
*   **Atenção ao parecer negativo e à fila antiga:** `violacao` ou `duvida`, mesmo sem `--head`, tira de uso os `conforme` do commit atual em todas as iniciativas (vão para `verdicts/historico/`) e pode terminar em erro; sem `--head`, o `head_sha` escrito no JSON é descartado. A fila antiga (`sdd/.queue`) recusa `--head`: use a fila de uma iniciativa.
*   **Atenção se a sua Constituição não tem a lista de IDs das regras:** sem a seção `## IDs Canônicos`, o projeto recebe a rule nova, mas não a seção de frontend e UX, e o `P-23` reprova (inclusive no PR aberto pelo pipeline) até você colar a seção `### Frontend e UX`; o texto está na Constituição de um projeto novo, criado com `forge init`.
*   **Problemas conhecidos:** uma linha de aprovação não reconhecida (como `ajustar o plano`) acima de uma `aprovada` é ignorada, e o `/toca-ai` e o `P-26` tratam a iniciativa como aprovada; o lock do coordenador do pipeline pode ter dois donos, em código que nenhum comando usa hoje.
*   **Como atualizar:** `npm install -g @nathanramorim/forge-sdd@beta` para a prévia; nos projetos existentes, veja o plano com `forge update --dry-run`, rode `forge update --upgrade` (fora do agente, no terminal) e depois `/upgrade-sdd`. Rode `forge doctor` e `forge gate` no fim para conferir.
*   **Avisos da beta:** esta versão não substitui a estável; quem usa `npm install -g @nathanramorim/forge-sdd` sem `@beta` continua na 5.0.0. A 6.0 segue em teste, separada desta linha.

### Versão 5.3.0 — No Windows, a Quebra de Linha Não Reprova Mais Nada (Beta)

Compatível com a 5.0.0 e inclui tudo da 5.2.3-beta. Corrige dois avisos falsos que apareciam em projetos abertos no Windows.

*   **O diagnóstico aceita arquivos com quebra de linha do Windows.** Quando o git grava os arquivos com CRLF, o `forge doctor --harness` reprovava um `veredito.md` correto e o `forge doctor` dizia que as rules `sdd-*` tinham sido editadas sem ninguém ter mexido; agora a leitura ignora a diferença de quebra de linha e os dois avisos somem.
*   **O projeto passa a fixar LF nos arquivos do forge.** O `forge init` e o `forge update` gravam um bloco no `.gitattributes` com `eol=lf` só para as pastas do forge (`sdd/`, `.agents/`, `.claude/`, `.forge/`); o código do seu projeto fica de fora, e o checkout no Windows não volta a trocar a quebra de linha.
*   **Como atualizar:** `npm install -g @nathanramorim/forge-sdd@beta` para a prévia; nos projetos existentes, veja o plano com `forge update --dry-run`, rode `forge update --upgrade` (fora do agente, no terminal) e depois `/upgrade-sdd`. Rode `forge doctor` no fim para conferir.
*   **Avisos da beta:** esta versão não substitui a estável; quem usa `npm install -g @nathanramorim/forge-sdd` sem `@beta` continua na 5.0.0. A 6.0 segue em teste, separada desta linha.

### Versão 5.2.3 — Projeto Novo ou Atualizado Abre o Claude Code Sem Erro (Beta)

Compatível com a 5.0.0 e inclui tudo da 5.2.2-beta. Corrige um defeito da 5.2.2-beta que aparecia em todo projeto.

*   **Acabou o erro ao abrir o Claude Code num projeto novo ou atualizado.** O diagnóstico que roda ao iniciar a sessão reclamava do contrato do parecer da Governança e falhava em todo projeto criado ou atualizado pela 5.2.2-beta; agora o arquivo que o forge grava já traz os campos certos e o diagnóstico passa (`forge doctor --harness`; o `veredito.md` do template ganhou `head_sha`, `ponto`, `modo` e `feature`).
*   **Como atualizar:** `npm install -g @nathanramorim/forge-sdd@beta` para a prévia; nos projetos existentes, veja o plano com `forge update --dry-run`, rode `forge update --upgrade` (fora do agente, no terminal) e depois `/upgrade-sdd`. Rode `forge doctor` no fim: a seção "Barreira de PR" diz o que ficou instalado.
*   **Avisos da beta:** esta versão não substitui a estável; quem usa `npm install -g @nathanramorim/forge-sdd` sem `@beta` continua na 5.0.0. Se você atualizou com a 5.2.2-beta e o Claude Code mostra erro ao abrir, instale a 5.2.3-beta e rode `forge update --upgrade`.

### Versão 5.2.2 — A Barreira de PR Se Atualiza Sozinha e o Aviso ao Abrir o Claude Fala Claro (Beta)

Compatível com a 5.0.0 e inclui tudo da 5.2.1-beta. Corrige dois pontos que apareceram ao atualizar um projeto real.

*   **Agora a barreira de PR que você copiou à mão também é atualizada.** Se o `scripts/pr_guard.py` do projeto é idêntico a um que o forge já entregou, o `forge update` o reconhece, grava a versão nova e passa a cuidar dele; se você o editou de verdade, ele fica como está e a versão nova vem num `pr_guard.novo.py`, com o aviso de que a barreira não recebe correções enquanto isso (`forge update --dry-run` mostra a adoção antes; `forge doctor` avisa).
*   **Acabou o "Error:" vazio ao abrir o Claude Code.** Quando o diagnóstico de início de sessão encontra um problema, a mensagem agora diz o que está errado e o que fazer, em vez de mostrar só `Error:` (`forge doctor --harness` escreve as falhas e avisos na saída de erro).
*   **Como atualizar:** `npm install -g @nathanramorim/forge-sdd@beta` para a prévia; nos projetos existentes, veja o plano com `forge update --dry-run`, rode `forge update --upgrade` (fora do agente, no terminal) e depois `/upgrade-sdd`. Rode `forge doctor` no fim: a seção "Barreira de PR" diz o que ficou instalado.
*   **Avisos da beta:** esta versão não substitui a estável; quem usa `npm install -g @nathanramorim/forge-sdd` sem `@beta` continua na 5.0.0. Se você rodou o `forge update --upgrade` com a 5.2.0-beta, veja a seção "Recuperação" da wiki antes de seguir.

### Versão 5.2.1 — Atualizar o Projeto da 5.0 Agora Funciona de Ponta a Ponta (Beta)

Compatível com a 5.0.0 e inclui tudo da 5.2.0-beta. Corrige a atualização de projetos que já usam o forge: a 5.2.0-beta publicada não trazia essa lógica.

*   **Atualizar do 5.0 não deixa mais o Claude Code travado.** O `forge update` agora grava o script da barreira de PR antes de instalar o hook, e o hook tolera a falta do script em vez de bloquear todo comando do agente (`scripts/pr_guard.py` e `forge hook pr-guard`, ADR-0027).
*   **Agora o update respeita o que você escreveu.** Stack e banco ficam guardados no projeto e voltam nos arquivos dos agentes; `CLAUDE.md`, `GEMINI.md`, `AGENTS.md` e os demais arquivos de instrução que você editou ficam intactos, e a versão nova do forge vai para um `.novo.md` ao lado (marcador `<!-- forge-sdd:generated -->`).
*   **As regras e o schema chegam ao projeto antigo sem pisar nas suas edições.** Quem não editou recebe a versão nova; quem editou mantém o arquivo e ganha um `.novo.md` com o aviso (`.agents/rules/sdd-*` e `sdd/.metrics/schema.json`).
*   **A Constituição do projeto ganha os modos novos por acréscimo.** Atestado, revisão humana, WIP, módulos e início automático entram com valores seguros só quando faltam, sem alterar uma linha sua (ADR-0028).
*   **Agora você vê tudo o que o update vai fazer antes de ele fazer.** O `forge update --dry-run` lista hooks, arquivos reescritos, o que fica preservado, os campos de modo e a versão, sem gravar nada.
*   **Acabou o update pela metade.** Se `settings.json` ou `.mcp.json` estiverem com JSON inválido, o update para antes de gravar qualquer coisa, diz o que consertar uma vez só e não troca a versão; sem terminal interativo, ele pede `--yes` em vez de falhar com mensagem de TTY.
*   **Quer o aviso de PR pronto no GitHub? Peça.** `forge init --ci` e `forge update --ci` criam o `forge-pronto.yml`, um workflow separado que só registra a passagem do PR para pronto; o seu `ci.yml` nunca é tocado.
*   **O `forge doctor` fala a verdade sobre a barreira.** Ele confere se o script existe e diz que, fora do Claude Code, não há barreira local de PR.
*   **Como atualizar:** `npm install -g @nathanramorim/forge-sdd@beta` para a prévia; nos projetos existentes, veja o plano com `forge update --dry-run`, rode `forge update --upgrade` (fora do agente, no terminal) e depois `/upgrade-sdd`. Rode `forge doctor` no fim: a seção "Barreira de PR" diz o que ficou instalado.
*   **Avisos da beta:** esta versão não substitui a estável; quem usa `npm install -g @nathanramorim/forge-sdd` sem `@beta` continua na 5.0.0. Se você rodou o `forge update --upgrade` com a 5.2.0-beta, confira o `git diff` antes de seguir.

### Versão 5.2.0 — O CI Sai do Caminho, a Revisão Vem Antes e Cada Feature Tem o Seu PR (Beta)

Compatível com a 5.0.0. Consolida a iniciativa 106 inteira: o CI deixa de rodar em trabalho não conferido, a revisão acontece em dois pontos (a spec e a feature) e cada feature do split tem branch e PR próprios.

*   **Agora você escolhe o tmux de volta.** O padrão continua sendo as janelas do sistema, mas com `--terminal tmux` ou `terminal: tmux` no `forge.json`, o `forge up` abre as três sessões em tmux. Sem o tmux instalado, ele avisa e usa as janelas, sem erro (o modo `live` só vale com o tmux; `--dry-run` só imprime).
*   **Acabou gastar CI em trabalho que ninguém conferiu.** A validação roda na sua máquina e deixa um selo do commit; o `gh pr ready` exige esse selo junto do parecer. O GitHub Actions roda uma vez, quando o PR sai do rascunho, e não roda mais em cada push (`scripts/ci-local.sh`, `concurrency`, job `pronto?` recusando PR em draft; `scripts/ci-politica.py` mostra os runs por dia).
*   **Agora a spec volta cedo, em PR próprio.** O `/discovery`, o `/nova-feature` e o `/novo-fix` abrem só a spec, em PR draft. Passada a Conferência 1 e o seu `[Seguir]`, a spec entra na principal e a construção começa, sem ficar presa numa branch até o fim (o Gate 1 virou uma linha explícita no `status.md`).
*   **Agora cada feature tem a sua branch e o seu PR em draft.** O Builder abre uma branch por feature do split, sempre a partir da principal, e nenhum PR depende de outro. Uma feature só começa quando as dependências já foram mescladas, e o `[Continuar]` vem agrupado por onda.
*   **Agora você instala uma skill ou plugin só no projeto.** Você escolhe o que instalar e onde, sem rede e sem mexer no `~/.claude`; se o hub já tem, nada se repete (`forge-sdd skills destinos` e `forge-sdd skills instalar <skill|plugin> <slug> --de <dir>`, ADR-0025).
*   **O `/toca-ai` deixa de supor que há workers rodando.** Sem worker ativo, você é avisado de que as etapas ficam na fila, e o chat orquestra subagentes em paralelo em vez de mandar você rodar o `forge up` (o `forge doctor` também avisa fila parada).
*   **Acabou marcar "pronto" sem parecer válido.** O `gh pr ready` e o `gh pr merge` só passam com parecer `conforme` do commit atual; se o código mudou depois da revisão, os dois SHA aparecem lado a lado na recusa.
*   **Agora a barreira de PR fica instalada sozinha.** O hook que barra o `gh` entra no `.claude/settings.json` sem você pedir, e o `forge doctor` mostra em quais agentes ele vale; nos outros, o job `pronto?` do CI segura (hook `PreToolUse`).
*   **Agora a issue nasce junto com a spec.** Com `create_on_conception: true` no `forge.json` (desligado por padrão), a issue é criada ou reaproveitada e nunca duplicada, e o dispatch lê a evidência. Falha externa vira aviso e não trava a spec (`card-evidence.json`; com gestor por MCP, `forge queue card --feature <id> --provider <p> --id <id> --url <https>`; para renovar, apague o arquivo).
*   **Agora a skill de diagramas vive no repositório.** Ela pergunta o motor, Mermaid (padrão) ou diagram-studio, e não instala nada sozinha (`diagramas-c4-mermaid` em `.agents/skills/`).
*   **Agora o atestado é conferido em segundos no CI.** No modo `local`, o parecer do PR de feature é verificado na hora; o modo `desligado` diz em voz alta que nada foi conferido, e `vcs` é recusado como adiado (`scripts/atestado.py`).
*   **Agora você vê quanto o CI custa, com número que se defende.** O cálculo cruza a cobrança do GitHub com o custo por job e mostra a diferença; jobs pulados e cancelados ficam à parte e o CSV abre seguro na planilha (`scripts/ci-politica.py`; células iniciadas por `=`, `+`, `@` ou `-` são neutralizadas).
*   **Agora a Constituição guarda os modos do projeto.** A tabela `Ferramentas e Integrações` registra o modo do atestado, da revisão humana, o WIP humano, os módulos permitidos e o início automático do Builder, e as lições passam a ficar num arquivo por regra (`GOV-03`, em `sdd/memory/licoes/`).
*   **O modo sem humano só liga depois de você ver os riscos.** O aviso dos três riscos precisa ser apresentado e aceito; recusar mantém o padrão seguro, `com-humano`.
*   **Agora o `/upgrade-sdd` leva a política de PR para o seu projeto.** Você recebe o hook, o job `pronto?`, os scripts e os campos de modo sem perder o seu `ci.yml` nem o `.claude/settings.json`; o forge mescla, nunca sobrescreve, e JSON inválido não é tocado.
*   **Agora o README tem um prompt para cada ferramenta.** São quatro blocos "cole isto na sua IA", um por agente, cada um apontando para o arquivo de instruções que ele lê.
*   **Como atualizar:** `npm install -g @nathanramorim/forge-sdd@beta` para a prévia; nos projetos existentes, veja o plano com `forge update --dry-run`, rode `forge update --upgrade` (fora do agente, no terminal) e depois `/upgrade-sdd`. Rode `forge doctor` no fim: a seção "Barreira de PR" diz o que ficou instalado.
*   **Avisos da beta:** esta versão não está na `main` (`FLX-07`); quem usa `npm install -g @nathanramorim/forge-sdd` sem `@beta` continua na linha estável.

### Versão 5.1.0 — CLI Mais Claro, Métricas de Discovery e Parecer com Proveniência e Fila por Branch de Feature (Beta)

Compatível com a 5.0.0 (Iniciativas 97, 104, 105 e 106). Beta: a versão não está na `main`; a estável continua sendo a 5.0.0.

*   **`forge doctor` compara versões e fala menos (#125):** o diagnóstico compara a versão do projeto com a do programa e avisa quando o projeto está atrás. Os caminhos de features e tasks só aparecem com `--verbose`.
*   **`forge status` esconde o que já terminou (#124):** iniciativa com a fila concluída sai da lista; `forge status --all` mostra todas, marcando as concluídas.
*   **Aviso de comando depreciado (#126, #129):** `queue stations`, `queue handoff` e `attach` mostram o substituto ao serem usados, e o aviso aparece também na documentação dos atalhos `/implement` e `/proxima-feature`. Os usos dos comandos do programa (`queue stations`, `queue handoff` e `attach`) são registrados em `sdd/memory/logs/depreciados.csv`, para você ver o que ainda está em uso antes da remoção; os atalhos de barra não geram linha no CSV. A decisão está na ADR-0021 (#123).
*   **"3 sessões" no lugar de "5 estações" (#127, #128):** a ajuda do programa e os textos entregues passam a falar de Discovery, Builder e Reviewer; a descrição do agente `lider` segue o mesmo caminho. Nenhum comando foi renomeado.
*   **Métricas de Discovery (#131):** as métricas das sessões de concepção ganham o bloco `spec`.
*   **Parecer do Reviewer com proveniência (feature 106-11, #159):** o parecer guarda `head_sha`, `ponto` (`spec` ou `entrega`), `modo` e `feature`, gravados pelo Go a partir do HEAD da branch. Veredito sem commit válido é recusado.
*   **A fila acha a iniciativa em branch por feature (fix-106-01, #163):** em branches como `feat/106-11-...` ou `fix/106-01-...`, os comandos que leem a fila (`forge queue list`, `forge queue next` e os demais subcomandos de `queue`) passam a achar a iniciativa casando o número do começo da branch com a pasta em `sdd/discovery/`. Se duas pastas tiverem o mesmo número, o comando falha com erro claro e lista as pastas. `forge status`, `forge doctor`, `forge gate`, `forge archive` e `forge context` conferem isso antes de ler a fila. Nova flag global `--iniciativa <id>` e variável `FORGE_INICIATIVA` escolhem a iniciativa à mão (a flag vence a variável, e a variável vence a branch); id que não existe dá erro.
*   **README mais claro (#130, #132):** a esteira é contada uma vez só, e os diagramas usam as cores e as marcas dos robôs da página.
*   **O que vem a seguir (em desenho, sem data):** contrato de módulos, régua de estimativa de tokens, painel de métricas, orquestrador e política de PR em rascunho com CI. Nada disso está nesta beta.
*   **Como atualizar:** `npm install -g @nathanramorim/forge-sdd@beta` para instalar a prévia; nos projetos existentes, rode `forge update --upgrade` e depois `forge doctor` para conferir se o projeto está em sincronia com o programa. Para voltar à estável, `npm install -g @nathanramorim/forge-sdd` sem `@beta`.
*   **Avisos da beta:** esta versão não está na `main` (`FLX-07`); quem usa `npm install -g @nathanramorim/forge-sdd` sem `@beta` continua na 5.0.0 estável.

### Versão 5.0.0 — Wiki Get Started, PR Automático e Edição Missões (Estável)

Compatível com a 4.8.0. Consolida em versão estável tudo o que foi entregue na linha 4.9.x e nas Iniciativas 97 a 100.

*   **Wiki Get Started (`forge-sdd.org/wiki`):** uma jornada guiada de instalação, primeira feature e ciclo completo. Cada passo traz um bloco "Prompt para IA", pronto para copiar e colar no seu agente. Inclui o modo Hub, para usar o forge-sdd em vários repositórios, e uma seção sobre `/constitution`. O botão "Get Started" da landing page leva direto para lá (Iniciativa 99).
*   **PR automático depois da revisão (`forge queue review`):** quando o veredito é `conforme`, o comando envia a branch e abre o PR com `gh pr create`, sem perguntar. Use `--no-pr` para pular (Iniciativa 100).
*   **Revise a spec sem sair da conversa:** ao encerrar `/discovery`, `/nova-feature`, `/novo-fix` ou `/split-features`, o agente pergunta se você quer revisar os artefatos gerados antes de seguir para o Gate 1, sem navegar pelas pastas (`feat-97-03`).
*   **Worktrees ociosos não se acumulam:** ao iniciar `forge up`, `forge worker` ou `forge inbox`, o forge detecta worktrees em `.forge/runtime/worktrees/` que podem ser removidos com segurança e oferece a limpeza (`feat-97-02`).
*   **Métricas de sessão com tokens de verdade:** corrigidos os `tokens_input: 0` e `tokens_output: 0` em `sdd/.metrics/session-*.json`. O campo `complexidade` fica reservado no schema, ainda sem preenchimento (`feat-97-01`).
*   **Diagramas C4 com dois motores:** a skill de diagramas pergunta, a cada uso, se você quer Mermaid ou diagram-studio (Iniciativa 98).
*   **`forge rules` volta a achar os IDs da Constituição** (`fix-88-05`).
*   **Vindo da linha 4.9.x:** o modo pipeline avançado (experimental), o menu Settings e os tetos desligados por padrão passam a fazer parte da versão estável. O modo normal não muda.
*   **Edição Missões:** o README ganha um banner temático e as sessões do pipeline aparecem como missões: Discovery é o plano, Builder é a obra, Reviewer é o vigia, e a sua aprovação fecha com "Missão cumprida". O design system da edição fica em `docs/design/edicao-missoes/`. É uma homenagem ao clima de pôr do sol, neon e palmeiras, com marca, tipografia e ilustrações próprias.
*   **Como atualizar:** `npm install -g @nathanramorim/forge-sdd` e, nos projetos existentes, `forge update`.

### Versão 4.9.1 — Correções do Modo Avançado: Fila, Teto Diário e Tetos no Settings (Beta)

Compatível com a 4.9.0-beta (Iniciativas 84 e 88).

*   **A fila passa a refletir a aprovação do Reviewer (`fix-84-03`):** o job guardava as tasks como `88-01` e a fila como `feat-88-01-<nome>`, então nenhuma casava e tudo seguia `queued` mesmo com o PR aprovado. O casamento agora ignora o prefixo `feat-`, e um aviso aparece quando um job traz tasks que não pertencem à fila. O auto-archive volta a funcionar.
*   **O teto diário de jobs não derruba mais a esteira (`fix-88-01`):** a contagem passa a ser de jobs distintos (antes, cada nova reivindicação do mesmo job contava), o dia é o do seu fuso e, ao atingir o teto, a esteira entra em pausa até o dia seguinte e retoma sozinha, em vez de encerrar. O `STOP` continua encerrando de forma limpa, inclusive no modo ao vivo.
*   **Todos os tetos desligados por padrão e no Settings (`fix-88-02`):** o teto diário de jobs, o de tokens por job e o de tempo por job nascem desativados e se ligam no menu **Settings**. Sem nenhum teto ligado, só o `STOP` encerra a esteira avançada. O timeout do runner (`builder.job_timeout_minutes`) não mudou.
*   **Como atualizar:** `npm install -g @nathanramorim/forge-sdd@beta`. Esteiras que já têm `max_jobs_per_day` e `max_job_tokens` gravados no `forge.json` mantêm esses valores; para desligar, use o Settings.

### Versão 4.9.0 — Modo Pipeline Avançado e Menu Settings (Beta)

Compatível com a 4.8.0 (Iniciativa 88). Experimental: o modo normal não muda.

*   **Modo pipeline avançado (escondido no menu):** em "Iniciar esteira (up)", a seta **→** liga e a seta **←** desliga (`autonomy: advanced` em `forge.json`). Exige `permissions: full` e a confirmação de que o ambiente é isolado. Pensado para deixar a esteira rodando por dias sem você responder a cada passo.
*   **Reviewer revisa a spec:** no modo avançado, depois da Discovery o Reviewer confere a spec contra Constitution, rules, ADRs e arquitetura (job `spec_review`, parecer `aprovado`, `ajustar` ou `escalar`). Depois da entrega do Builder, confere o código de novo contra a spec. Descrito na ADR-0013 (proposta).
*   **Task `blocked` não para a fila:** ao esgotar as tentativas ou escalar, a task fica `blocked` com o motivo no inbox e a esteira segue nas tasks independentes.
*   **Salvaguardas:** tetos de tokens e de tempo por job e de jobs por dia, e parada limpa por `.forge/runtime/STOP`. O merge do PR continua manual.
*   **Menu Settings e fim da pergunta de card por padrão:** `pm_mcp.require_existing_card` deixa de nascer `true`; o `forge pipeline init` pergunta se você usa gerenciador de projeto, e o novo menu **Settings** liga e desliga a chave. Esteiras existentes mantêm o valor gravado.
*   **Como atualizar:** `npm install -g @nathanramorim/forge-sdd@beta` e, nos projetos existentes, `forge update`.

### Versão 4.8.0 — Painel Interativo e Fila que Acompanha a Aprovação (Estável)

Compatível com a 4.6.1. Consolida em versão estável tudo o que foi entregue na linha 4.7.x.

*   **Veja o que cada sessão está fazendo, em linguagem de gente:** o Builder e o Reviewer mostram um stream narrativo, estilo chat (analisando, editando, validando, concluído), no lugar de contadores secos e saída crua de terminal.
*   **Fila interativa com drill-down:** `forge queue -i` e `forge status -i` listam todas as tasks, sem o corte "... e mais N tarefas", em duas abas: **Na Fila** e **Concluídas**. Um `Enter` abre o detalhe da task: duração, arquivos alterados, laudo do Reviewer, tokens por etapa e o caminho Discovery → Builder → Reviewer.
*   **Popup no tmux:** `Ctrl+b q` abre a fila por cima dos três painéis e devolve você exatamente onde estava.
*   **Painel que não mente:** quando o Reviewer aprova um job, a fila, o `forge status` e o painel passam a mostrar as tasks como aprovadas (antes ficavam em 0/N). A iniciativa concluída pode ser arquivada sozinha, e o veredito fica guardado em `sdd/discovery/<iniciativa>/verdicts/`, sem o Reviewer precisar escrever no repositório.
*   **Menos surpresas no tmux:** abrir as sessões com tokens acumulados não derruba mais o painel para janelas soltas do sistema.
*   **Documentação com cara de produto:** novo README com banner, selos e guia de instalação e uso em linguagem simples; `LICENSE` MIT; especificação técnica (`sdd/spec/`) alinhada ao código e quatro novas decisões de arquitetura registradas (ADR-0009 a ADR-0012).
*   **Como atualizar:** `npm install -g @nathanramorim/forge-sdd` e, nos projetos existentes, `forge update`.

### Versão 4.7.7 — Fila e Painel Acompanham a Aprovação do Job (Beta)

Compatível com a 4.7.6-beta (Iniciativa 84 — `fix-84-02`).

*   **A aprovação do Reviewer agora atualiza a fila (`internal/pipeline/review.go`):** ao aplicar o veredito `conforme`, as tasks do job (`TaskIDs`, da iniciativa do job) passam a `approved` no `queue.json`, então `forge status`, `forge queue list` e o painel deixam de ficar em 0/N. A mudança é idempotente e nunca faz uma task aprovada regredir.
*   **O PR aberto entrega as tasks à revisão (`forge pipeline pr-opened`):** as tasks do job passam a `review_pending` quando o Builder registra o PR.
*   **Veredito preservado:** o Go guarda uma cópia do veredito em `sdd/discovery/<iniciativa>/verdicts/<job>.json`; o Reviewer segue somente leitura e o arquivo temporário pode ser descartado.
*   **Fila da iniciativa do job, não da branch atual (`internal/queue/taskstatus.go`):** `SetTaskStatuses` abre o `queue.json` da iniciativa pelo nome, já que Builder e Reviewer podem estar em outra branch.

### Versão 4.7.6 — Legibilidade e Alinhamento em Colunas na Lista de Tarefas (Beta)

Compatível com a 4.7.5-beta (Iniciativa 84 — `feat-84-07`).

*   **Alto contraste no cabeçalho de abas (`internal/survey/queue_drilldown.go`):** move o indicador da aba ativa (`ABA ATIVA: ✅ CONCLUÍDAS (25) │ ⏳ Na Fila / Em Andamento (0)`) para o `Title` principal em destaque, em vez do `Description` acinzentado do `huh`.
*   **Linhas limpas e alinhadas em colunas sem repetição visual:** na aba de Concluídas, remove a repetição de `[✓] Concluído` e `Disc→Bld→Rev ✓` em todas as 25 linhas e alinha o número da tarefa, o identificador (`50` colunas) e a coluna de tokens (`│ 🪙 10k tok`) verticalmente.

### Versão 4.7.5 — Troca de Aba no Topo da Lista, Sem Quebra de Linha e Dica Clara de Tela Cheia no Tmux (Beta)

Compatível com a 4.7.4-beta (Iniciativa 84 — `feat-84-07`).

*   **Botão de trocar de aba fixo no topo da lista (`internal/survey/queue_drilldown.go`):** a opção **`⇄ [Trocar Aba] Ir para Aba 1 / Aba 2`** agora é sempre o **1º item no topo da lista** (com o cursor iniciando direto na 1ª tarefa logo abaixo), permitindo alternar entre as abas com apenas uma seta para cima (`↑` + `Enter`) sem precisar rolar até o final quando há 25+ tarefas.
*   **Eliminação de repetição de ID e quebra de linha na lista (`cleanTaskDisplay`):** remove a repetição redundante quando o título em `queue.json` repete o `TaskID` (`Feature: <task_id>`), mantendo todas as linhas da fila em linha única.
*   **Linguagem clara na dica do atalho `Ctrl+b z` (`internal/pipeline/tmux.go`):** substitui o termo ambíguo `"z zoom"` por **`Ctrl+b z tela cheia/voltar`** (`[z] Tela Cheia/Voltar`), deixando claro que o atalho expande o painel atual em tela cheia e volta aos 3 painéis ao pressionar novamente.

### Versão 4.7.4 — Layout Sem Bordas Direitas e Separação em 2 Abas (Na Fila vs. Concluídas) (Beta)

Compatível com a 4.7.3-beta (Iniciativa 84 — `feat-84-07`).

*   **Blocos de detalhe abertos à direita (`internal/survey/task_detail.go`):** substitui a caixa fechada nos 4 lados (`┌─...─┐` / `│...│`) por blocos com borda apenas à esquerda (`╭───` / `│` / `├───` / `╰───`), eliminando em definitivo qualquer desalinhamento ou quebra de layout causada por emojis, acentos ou largura do terminal.
*   **Separação em 2 Abas (`1. Na Fila / Em Andamento` e `2. Concluídas`) (`internal/survey/queue_drilldown.go`):** divide a listagem interativa em duas listas independentes com alternância direta no menu (`⇄ Ver Aba 2: ✅ Concluídas` / `⇄ Ver Aba 1: ⏳ Na Fila / Em Andamento`) e formatação fluida que não quebra quando o `TaskID` é extenso.

### Versão 4.7.3 — UX dos Botões de Ação no Painel e Menu Interativo (Beta)

Compatível com a 4.7.2-beta (Iniciativa 84 — `feat-84-07`).

*   **Ações claras no card de detalhes da tarefa (`internal/survey/task_detail.go` e `cmd/forge-sdd/queue.go`):** substitui os dois botões idênticos `[ Voltar ]  [ Voltar ]` por ações distintas e identificadas: **`← Voltar à lista`** (retorna para a lista de tarefas) e **`✕ Fechar painel`** (fecha o popup/modal imediatamente).
*   **Remoção do botão duplicado na pausa do menu (`internal/survey/select.go`):** substitui o componente de confirmação com dois botões repetidos `[ Voltar ao menu ]  [ Voltar ao menu ]` por uma opção única **`← Voltar ao menu`**.

### Versão 4.7.2 — UX da Fila (Separação Ativas vs. Concluídas, Esteira Discovery→Builder→Reviewer, Tokens por Etapa e Dicas no Tmux) (Beta)

Compatível com a 4.7.1-beta (Iniciativa 84 — `feat-84-07`).

*   **Separação de tarefas `Na Fila / Em Andamento` vs. `Concluídas` (`internal/survey/queue_drilldown.go`):** as tarefas ativas ou aguardando na fila aparecem agrupadas no topo (`[FILA]`) e as concluídas ficam separadas abaixo (`[CONCLUÍDA]`), exibindo em qual etapa da esteira `Discovery ──► Builder ──► Reviewer` cada tarefa está e seu consumo de tokens (`🪙 Xk`).
*   **UX e Tokens por Etapa no Card de Detalhes da Tarefa (`internal/survey/task_detail.go` e `internal/monitor/tokens.go`):**
    *   Seção visual dedicada da esteira: `[✓ 1. Discovery] ──► [✓ 2. Builder] ──► [✓ 3. Reviewer]`.
    *   Seção de consumo de tokens discriminado por etapa (`1. Discovery`, `2. Builder`, `3. Reviewer`) e **Total da Tarefa**, além de estimativa automática gravada pelo worker (`cmd/forge-sdd/worker.go`) ao encerrar cada job.
    *   Alinhamento exato das bordas direitas (`│`) com cálculo de largura visual Unicode/emojis (78 colunas).
*   **Dicas dinâmicas de atalhos na barra inferior direita do Tmux (`internal/pipeline/tmux.go`):** exibe dicas rotativas (`💡 Dica: Ctrl+b q abre Fila`, `💡 Dica: Ctrl+b Setas navega · z zoom`, e guia imediato `⌨️ [q] Fila/Detalhes · [Setas] Painel · [z] Zoom` ao pressionar `Ctrl+b`) ao lado do resumo de tokens, usando `-t <sessão>` sem prefixo `=`.

### Versão 4.7.1 — Fix no Tmux: Correção do Alvo em status-right com Tokens Acumulados (Beta)

Compatível com a 4.7.0-beta.

*   **Correção definitiva da abertura agrupada no tmux quando há tokens acumulados:** substitui o alvo com prefixo `=` (`=forge-<projeto>-<hash>`) pelo nome direto da sessão (`forge-<projeto>-<hash>`) nos passos `tmux set-option -t <sessão> status-right` e `status-right-length` em ambos os modos (`live` e `headless`). No tmux 3.8+, `set-option -t =<sessão>` falha com `exit status 1 (no such session)`, o que derrubava a sessão recém-criada e disparava indevidamente o fallback de 3 janelas separadas do sistema sempre que `totalTokens > 0`.
*   **Teste de integração real com tmux (`FORGE_TMUX_REAL=1`):** inclui verificação ponta a ponta com métricas de tokens populadas em `sdd/.metrics/` contra um servidor tmux real e corrige a inspeção de painéis com `base-index 1`.

### Versão 4.7.0 — Painel Interativo: Stream Narrativo nos Workers, Fila com Drill-Down e Popup no Tmux (Beta)

Compatível com a 4.6.1 (Iniciativa 84). Sem breaking changes.

*   **Stream narrativo estilo chat no Builder e no Reviewer:** o heartbeat monótono (`trabalhando há 4m40s · 3 arquivos alterados`) dá lugar a etapas legíveis (💭 analisando, 🔨 editando, 🧪 validando, ✅ concluído, ❌ falha com as últimas linhas relevantes). Há fallback ASCII para terminais sem Unicode.
*   **Fila interativa com drill-down:** `forge queue -i` e `forge status -i` listam 100% das tasks (sem o corte "... e mais N tarefas") com badge de status. Setas navegam, `Enter` abre o detalhe da task (duração, arquivos alterados, commit, laudo do Reviewer) e `Esc`/`q` volta. Usa Alternate Screen Buffer e não suja o histórico do terminal.
*   **Popup no tmux sem sair da tela:** `Ctrl+b q` abre a fila em popup (85% da janela) por cima dos 3 painéis e, ao fechar, você volta exatamente onde estava.
*   **Governança:** PR #78 aprovado pela Camada B na tentativa 2 de 3 (duplicação de `bind-key` corrigida, `COD-01`).

### Versão 4.6.0 — Unificação Canônica do Comando `forge`, Painel Vivo Executivo e Gestão Suave de Tokens

Compatível com a 4.5.2-beta (Iniciativas 80, 81 e 82).

*   **Unificação e Padronização do Comando `forge` (Iniciativa 82):**
    *   Comando raiz Cobra padronizado para `rootCmd.Use = "forge"` (`cmd/forge-sdd/main.go`), garantindo que todas as mensagens de usage e help usem unicamente `forge`.
    *   Padronização de todas as mensagens de dicas e erros (ex: `forge ps --kill-zombies`).
    *   Templates de scaffold (`internal/scaffold/templates/`), golden files, prompts de agentes (`GEMINI.md`, `CLAUDE.md`, `.agents/rules/`, `.agents/skills/`) e documentação oficial (`docs/comandos.md`, `README.md`) instruindo 100% o comando canônico `forge`.
*   **Painel Executivo Vivo e Status Tríplice (Iniciativa 80):**
    *   Separação clara entre `forge status` (snapshot instantâneo na CLI) e `forge status --live` (living dashboard atualizado em tempo real a cada 2s).
    *   Monitoramento transparente de CPU % e RAM (MB) por sessão do projeto (`forge-discovery`, `forge-builder`, `forge-reviewer`) e seus subprocessos.
    *   Contabilidade acumulada de tokens consumidos por papel.
    *   Barra de progresso visual DAG (`[████████████████████] 100%`) com checklist detalhado de status das tarefas.
    *   Nova opção direta no menu interativo `forge`: `"Painel vivo da esteira (status --live)"`.
*   **Contabilidade de Tokens por Janela, Auto-Archive e Reset Suave (Iniciativa 81):**
    *   Monitoramento contínuo de consumo de tokens por janela de contexto dos modelos.
    *   Auto-archive automático de iniciativas quando todas as tarefas da esteira são concluídas com sucesso.
    *   Reset suave in-place nos painéis de agentes sem necessidade de reiniciar o terminal ou recriar sessões tmux.

### Versão 4.5.2 — Fix no Monitor ps: Isolamento Estrito de Processos entre Projetos (Beta)

Compatível com a 4.5.1-beta.

*   **Isolamento Estrito no `forge ps`:** impede o vazamento de processos de outros projetos que compartilham o mesmo servidor daemon do Tmux. Ao inspecionar processos de um projeto, o comando obtém a correlação exata de sessão via `tmux list-panes -a -F "#{session_name}|#{pane_pid}|..."` e nunca ingere processos de outras sessões nem o processo raiz compartilhado do daemon Tmux como raiz de busca de filhos.

### Versão 4.5.1 — Fix no Tmux: Correção na sintaxe do set-option (Beta)

Compatível com a 4.5.0-beta.

*   **Correção de prefixo em comandos de estilização do Tmux:** substitui o alvo com prefixo de igualdade (`=session`) pelo nome direto da sessão nos comandos `tmux set-option -t <session> status-left` e `status-left-length`, prevenindo o erro `exit status 1: no such session` em versões modernas do tmux (ex: tmux 3.8 no macOS) e garantindo que o launcher abra os 3 painéis integrados no tmux sem recair indevidamente para janelas nativas avulsas do sistema.

### Versão 4.5.0 — Clareza no Pipeline, Identificação Visual no Tmux, Menu Direto, DAG e Monitor ps (Beta)

Compatível com a 4.4.1-beta (Discovery 79, features `79-01` a `79-07`).

*   **Diretrizes Pipeline-First nos Prompts e Skills (`79-01`):** eliminação definitiva da confusão cognitiva sobre subagentes; os prompts e skills instruem os agentes a utilizarem os painéis especializados da esteira (`forge-builder` e `forge-reviewer`) por meio da fila determinística, reservando subagentes estritamente para tarefas efêmeras de leitura e pesquisa em paralelo.
*   **Identificação Visual do Projeto no Tmux (`79-02`):** inclusão automática do identificador do projeto no `status-left` do tmux (`[forge:meu-projeto]`), formatação dos títulos de borda dos painéis (`pane-border-format`) e padronização do nome da janela ativa (`forge:<projeto>`), evitando alternâncias acidentais entre múltiplos projetos abertos.
*   **Menu Unificado e Direto (`79-03`):** simplificação da interface do comando `forge`, eliminando a divisão artificial entre "Pipeline multi-sessão" e "Estrutura padrão". As ações principais agora aparecem diretamente no primeiro nível com números de atalho claros e diretos.
*   **Alertas Visuais e Fluxo de Entrega Não Bloqueante (`79-04`):** mecanismo de feedback em tempo real para a sessão de Discovery durante o despacho para o Builder, evitando loops ociosos de terminal e garantindo que o desenvolvedor tenha a linha de comando sempre liberada.
*   **Paralelismo de Fila por DAG e Ondas de Execução (`79-05`):** suporte nativo ao atributo `depends_on` no `queue.json`, cálculo determinístico de grafos de dependência e liberação automática de tarefas em ondas paralelas quando suas dependências são satisfeitas.
*   **Monitor Nativo de Processos `forge-sdd ps` (`79-06`):** novo comando CLI para inspecionar em tempo real os processos, servidores em background (ex: dev servers, workers, compilações) e threads ativas associadas à sessão e ao repositório, com flags `--json` e `--kill`.
*   **Status Executivo Tríplice Live (`80-01` a `80-03`):** subcomando `forge status --live` para consolidação instantânea (< 100ms e < 200 tokens) combinando captura de tela do worker ativo no tmux, commits git recentes e fila de tarefas da esteira.
*   **Documentação Encantadora e Simulador Interativo Atualizado (`79-07`):** atualização do guia do pipeline (`docs/pipeline.md`, `LEIA-ME.md.tmpl`), documentação de comandos (`docs/comandos.md`) e simulação em tempo real no emulador web da landing page (`site/src/data/emulator.ts`).

### Versão 4.4.1 — Fix no Pipeline: Gemini abre CLI agy e auto-cura em instalações anteriores (Beta)

Compatível com a 4.4.0-beta (Fix 78).

*   **Mapeamento Gemini -> agy (Antigravity CLI):** ao selecionar o agente Gemini na pipeline ou no menu, o Forge-SDD garante a invocação do executável oficial `agy` em vez da CLI descontinuada `gemini`.
*   **Tratamento de flags interativas:** omite flags de prompt interativo soltas (`-i`) quando a sessão inicializa sem prompt inicial (como nos painéis de Builder e Reviewer em modo `live`), evitando encerramento abrupto da CLI.
*   **Auto-cura e migração de instalações anteriores:** ao atualizar a versão (`forge-sdd update`) ou ao carregar qualquer configuração do pipeline (`LoadForgeConfig`), o Forge-SDD detecta perfis com `command: "gemini"` legado e normaliza/persiste automaticamente o arquivo `.forge/config/forge.json` no disco com `command: "agy"`.

### Versão 4.4.0 — Sessões com a CLI Aberta (Builder e Reviewer ao Vivo) (Beta)

Compatível com a 4.3.0-beta (Discovery 77, features `77-01` a `77-05`). Sem alteração em `forge.json`, o comportamento padrão permanece `headless`.

*   **Modo `live` de sessão (`session_mode: live`):** em vez de inicializar um novo processo da CLI a cada job, o Builder e o Reviewer mantêm seus terminais interativos abertos nos painéis do tmux, eliminando a sobrecarga de boot e permitindo acompanhar o raciocínio do agente ao vivo na tela.
*   **Despachante de entrega ao vivo (`worker --deliver <target>`):** executado em janela oculta de controle (`forge-ctl`), entrega o prompt ao painel alvo via buffers raw do tmux (`tmux load-buffer` + `paste-buffer -p` + `Enter`), garantindo integridade de aspas, quebras de linha e caracteres especiais.
*   **Limpeza de contexto automática (`context: clear`):** envia o comando de reset do perfil (`/clear` para Claude, Gemini, Copilot e Agy; `/new` para Codex) via buffer entre jobs e aguarda a estabilização do painel antes da próxima tarefa. Suporta também `context: continuous` para manter o histórico de raciocínio.
*   **Conclusão por estado compartilhado:** Builder conclui quando registra o PR no barramento (`UpdatePR` / `forge-sdd pipeline pr-opened`), enfileirando a revisão; Reviewer conclui quando aplica o veredito via `bus review` (`ApplyVerdict`).
*   **Detecção de falhas lidas da tela:** inspeciona o terminal para identificar limites de cota (`DetectUsageLimit` → requeue e pausa), agente indisponível (`DetectAgentUnavailable` → alerta de login/tier no inbox) ou painel fechado inesperadamente.
*   **Contingência suave:** quando configurado em `live` mas sem tmux ou em terminal nativo, executa fallback transparente para `headless` com aviso no terminal.

Ver `sdd/spec/adr/adr-0008-sessoes-com-cli-aberta-no-tmux.md`.

### Versão 4.3.0 — Contexto do Projeto na Discovery, Briefing e Contingência de Terminal (Beta)

Compatível com a 4.2.0-beta (Discovery 75, features `75-01` a `75-06`).

*   **`forge-sdd brief` e `--check`:** comando determinístico que lê a missão da constituição (`sdd/memory/constitution.md`), módulos (`sdd/spec/modules.md`), fluxos (`sdd/spec/flows.md`) e decisões (`sdd/spec/decisions.md`) sem alterar arquivos. O flag `--check` sai com código 0 (`pronta`) ou 3 (`rascunho`), validando se o projeto tem missão e arquitetura preenchidas antes de novas frentes.
*   **Protocolo de abertura da Discovery:** toda sessão de Discovery agora inicia executando `forge-sdd brief` para assimilar decisões anteriores, e toda especificação gerada passa a registrar explicitamente a seção `## Decisões do projeto aplicadas`.
*   **Constituição como primeiro passo (`/constitution`):** em projetos recém-criados ou com constituição em rascunho, o menu interativo do `forge` e o `forge-sdd doctor` destacam `/constitution` como o passo número 1 para evitar avanço sem diretrizes arquiteturais. Os templates de comandos de agentes foram otimizados dentro do orçamento de 300 bytes (`P-24`).
*   **Instalação assistida do tmux:** em modo `auto`, quando o tmux não está no PATH, o Forge detecta o gerenciador de pacotes do sistema (Homebrew no macOS; apt-get, dnf, pacman, apk ou zypper no Linux) e oferece instalá-lo com confirmação interativa e sudo quando necessário.
*   **Contingência suave de terminal (graceful fallback):** se o usuário recusar a instalação do tmux ou se ela falhar, as sessões abrem em janelas nativas do sistema e o Forge oferece salvar a escolha em `forge.json` (`terminal: "native"`). No Windows com Windows Terminal (`wt.exe`), as três sessões abrem em abas/painéis divididos na mesma janela. No WSL, o tmux funciona nativamente dentro do Linux.
*   **Suporte ao CLI oficial Antigravity (`agy`):** o agente Gemini passa a mapear para o binário oficial `agy` com flags correspondentes.

Ver `sdd/spec/adr/adr-0007-contexto-do-projeto-e-contingencia-tmux.md`.

### Versão 4.2.0 — Menu Navegável, Agente por Sessão e Visibilidade do Pipeline (Beta)

Compatível com a 4.1.0-beta: um `forge.json` da 4.1 continua válido e escolhe o mesmo agente nas três sessões (Discovery 71, features `71-01` a `71-05`, e Discovery 72, features `72-01` a `72-05`). Sem `forge.json` o fluxo de implementação segue como na 4.0.0-beta.

*   **`forge` abre um menu navegável (setas, Enter, Esc volta):** dois caminhos, **Pipeline multi-sessão** (iniciar as 3 sessões, ver os comandos, reconfigurar, fila e inbox, recuperar jobs presos, diagnóstico, guia) e **Estrutura padrão** (status, painel da fila, gate, doctor, instalar ou atualizar). Num projeto sem Forge a primeira opção é instalar. Sem terminal interativo, `forge` imprime a ajuda curta e sai, sem travar.
*   **Um agente por sessão:** Claude, Gemini, Copilot ou Codex em `forge-discovery`, `forge-builder` e `forge-reviewer`, escolhidos no menu (a última escolha vem marcada e é gravada em `sessions` de `forge.json`) ou por flags: `forge-sdd up --discovery claude --builder codex --reviewer gemini`.
*   **Checagem antes de abrir:** a CLI escolhida está no PATH? O projeto tem o arquivo de instruções dela? CLI ausente bloqueia; arquivo ausente avisa e indica `forge-sdd update --agent <x>`.
*   **Permissões em dois níveis:** `project` (padrão: edição e só os comandos de `allow_commands`) e `full` (bypass da CLI, só em ambiente isolado); o menu mostra o que cada um libera antes de abrir.
*   **Correção:** o worker agora usa exatamente o agente da própria sessão (`--cli` explícito). Na 4.1, abrir a Discovery com `--cli agy` deixava Builder e Reviewer no agente do `forge.json`.
*   **Cada sessão mostra o que está fazendo:** no terminal do Builder e do Reviewer aparecem linhas curtas (`✎ arquivo`, `$ comando`, batimento com o tempo decorrido) em vez de silêncio; a saída completa continua em `.forge/runtime/logs/`. Vale para qualquer agente (acompanhamento do `git status`) e, para Claude, Gemini e Codex, também pelos eventos do próprio agente. Segredos em comandos aparecem mascarados; `forge-sdd worker --raw` mostra a saída bruta.
*   **Abre pelo tmux, em três painéis:** com `tmux` instalado, `forge` e `forge-sdd up` criam uma tela com `forge-discovery`, `forge-builder` e `forge-reviewer`, cada painel com o nome da sessão (`--terminal tmux|native|auto`).
*   **Limite de uso não queima mais o job:** quando o agente avisa que bateu o limite (como o de 5 horas do Claude), o job volta à fila sem gastar tentativa, o painel mostra quando o worker retoma, o inbox avisa e o worker espera sozinho (até 6 horas; no máximo 3 devoluções por job, e limite semanal ou com data falha com o motivo). Toda falha agora traz a última linha útil do agente, não só "código 1".
*   **A Discovery não executa o build:** em modo pipeline, o `/split-features` termina entregando o job ao Builder (`forge-sdd dispatch`), e `queue next` e `queue complete` só funcionam sob um worker (ou com `--local`). Com `pm_mcp.require_existing_card: false`, o despacho não pede card nem evidência (antes exigia o arquivo mesmo assim).
*   **Codex:** o scaffold do agente `openai` passa a gerar `AGENTS.md`, que é o arquivo que o Codex lê; `OPENAI.md` vira ponteiro. Um `AGENTS.md` seu nunca é sobrescrito.

**Observações:** os perfis de Gemini, Copilot e Codex seguem a documentação oficial das CLIs, mas **nenhuma delas foi executada de ponta a ponta com o worker**, só a montagem dos comandos foi testada. No Gemini, o nível `project` libera só edição: o Builder com Gemini precisa de `full` para rodar testes. Ver `sdd/spec/adr/adr-0005-menu-e-agente-por-sessao.md` e `sdd/spec/adr/adr-0006-visibilidade-tmux-e-entrega-ao-builder.md`. **O tmux foi verificado contra o tmux 3.8 no macOS** (painéis, títulos, reconexão, `pane-base-index 1`), mas não o `attach` interativo num terminal real nem outras versões; os formatos de evento e as mensagens de limite de uso do Gemini, do Copilot e do Codex estão a confirmar. Um `forge.json` que já existe mantém os argumentos antigos dos perfis: a visão cai no acompanhamento por git até você atualizar `cli_profiles`.

### Versão 4.1.0 — Pipeline Multi-Sessão: Discovery, Builder e Reviewer em Terminais Separados (Beta)

Compatível com a 4.0.0-beta: **sem `.forge/config/forge.json` o fluxo de implementação não muda**. O pipeline só liga com `forge-sdd pipeline init`. Em contrapartida, `init` e `update` passam a instalar, em todo projeto, a pasta `.forge/` (launcher e `.gitignore` do runtime), os comandos `/inbox` e `/implement`, o agente `reviewer` e, para Claude, o hook do inbox em `.claude/settings.json` (mesclado sem sobrescrever o seu) (Discovery 70, features `70-01` a `70-07`).

*   **Três sessões que se falam por uma fila local:** `forge-discovery` (você conversa e decide), `forge-builder` e `forge-reviewer` (workers em laço) trocam jobs em `.forge/runtime/queues`. A reivindicação é atômica, com lease e recuperação de jobs presos; `high` (rework) passa na frente de `normal`.
*   **`/implementar <feature>` com gate pré-build:** confirma spec e quebra prontas, ADRs, rules e IDs existentes e exige a **evidência de que o card existe**: o agente consulta o gerenciador pelo MCP (ClickUp, GitHub Projects, Azure DevOps ou Jira) e grava `card-evidence.json`, que o Go valida (formato, provider, feature e prazo). É uma checagem de processo, não de autenticidade: quem escreve no disco pode forjar o arquivo. Sem a evidência o despacho é bloqueado e as pendências são listadas; com ela, o status é movido e o job entra na fila do Builder.
*   **Builder paralelo:** planeja ondas de tarefas independentes pelo cabeçalho `**Depende de:**`, orienta o agente a executar em paralelo (subagentes e, com `use_git_worktrees`, `forge-sdd pipeline worktree add|remove`) até `max_parallel_tasks`, valida build, lint e testes e abre o PR ligado ao card.
*   **Reviewer com ciclo de correção limitado:** confere o PR contra spec, ADRs, rules e padrões. Não conforme: devolve ao Builder com feedback estruturado (`pr_rework`, prioridade alta) até `max_rework_attempts`; no limite, ou em dúvida, escala para você. Conforme: move o card e avisa.
*   **Notificação onde você está:** o PR revisado chega ao inbox da sessão Discovery (hook no Claude, `/inbox` no Gemini e no agy) com o link, e opcionalmente toast do sistema, e-mail, webhook e comentário no card. Segredos só por variável de ambiente.
*   **`forge-up`:** `.forge/forge-up.sh` (macOS, Linux, WSL e Git Bash) e `.forge/forge-up.ps1` (Windows) abrem as três sessões nomeadas, com `claude` ou `agy`.

**Prévia dos comandos**
```bash
forge-sdd pipeline init                       # ativa o modo pipeline (forge.json e notifications.json)
.forge/forge-up.sh --cli claude               # abre as três sessões (ou .forge\forge-up.ps1)
forge-sdd dispatch auth-oauth                 # gate pré-build e despacho
forge-sdd worker --role builder               # sessão forge-builder
forge-sdd bus review --id <job> --verdict-file v.json   # aplica o veredito do Reviewer
forge-sdd inbox                               # PR revisado pronto para aprovação
```
No chat: `/implementar` e `/implement` (despacho), `/inbox` (para Claude em `.claude/commands/`, Gemini em `.gemini/prompts/` e Copilot em `.github/prompts/`) e o agente `reviewer`.

**Observações:** o ciclo completo foi testado com agente falso; **nem `claude` nem `agy` foram executados de ponta a ponta**, e o perfil padrão não traz flags de permissão (o worker precisa que o agente possa editar arquivos e rodar comandos em modo não interativo: ajuste `cli_profiles` ao seu ambiente). Os argumentos de `agy` precisam ser confirmados. O launcher de Windows e WSL só teve a geração dos comandos testada; a abertura real dos terminais depende do sistema (`forge-sdd up --dry-run` mostra os comandos).

### Versão 4.0.0-beta — Estrutura por Iniciativa, Skills por Estação e Orçamento de Contexto (Beta, mudança incompatível)

Primeira versão da linha 4.x. **Contém mudanças incompatíveis** (veja "Como migrar"). Reestrutura o fluxo para trabalhar com várias frentes em paralelo sem conflito de arquivos de estado e para consumir muito menos contexto por comando (Discovery 69, features `69-01` a `69-07`).

*   **Estado por iniciativa, sem conflito entre branches (`forge-sdd status`, `forge-sdd next-id`):** tudo de uma demanda vive em `sdd/discovery/<id>-<nome>/` (`discovery.md`, `criteria.md`, `plan.md`, `status.md`, `queue.json`, `features/` e `fixes/`). O `index.md` e o `progress.md` globais saem do fluxo; a visão geral é calculada na leitura e `--all-branches` enxerga frentes ainda não mescladas. `next-id` consulta todas as branches e não repete número. O estado de execução fica em `sdd/.runtime/`, fora do git.
*   **5 skills por estação e o comando `/implementar [feature]`:** os 13 comandos e 7 papéis viram `sdd-concepcao`, `sdd-planejamento`, `sdd-build`, `sdd-governanca` e `sdd-operacao` em `.agents/skills/`, com referências carregadas sob demanda e adaptadores finos para Claude, Gemini e Copilot. `/implementar` executa a fila da iniciativa da branch atual ou a feature indicada (`/proxima-feature` continua como alias).
*   **Menos contexto por comando:** o conjunto de leitura do `/discovery` cai de cerca de 66 KB para 22 KB e o do Builder de cerca de 32 KB para cerca de 13 KB (medido em bytes, ADR 0003). `forge-sdd context <task>` entrega só a spec, os IDs citados da Constituição, as rules e as skills da task. O check `P-24` do gate verifica os orçamentos.
*   **Migração segura (`forge-sdd update --dry-run`):** o `update` move discoveries soltos e `sdd/features/` para `sdd/archive/` com backup em `sdd/backups/`, sem sobrescrever e recusando links simbólicos, e remove comandos e papéis antigos só quando idênticos ao template anterior.
*   **Constituição enxuta:** cada regra escrita uma vez, por ID (45 IDs preservados), em até 9 KB. ADRs 0001, 0002 e 0003 registram as decisões.

**Prévia dos comandos**
```bash
forge-sdd status --all-branches      # iniciativas de todas as branches
forge-sdd next-id                    # próximo ID sem colidir com outras branches
forge-sdd context <task>             # contexto mínimo de uma task
forge-sdd update --dry-run           # plano da migração, sem gravar
```
No chat: `/implementar` (para Claude em `.claude/commands/`, Gemini em `.gemini/prompts/` e Copilot em `.github/prompts/`).

**Mudanças incompatíveis**
*   O **Forge Studio foi removido**: o comando `forge-sdd studio` não existe mais. O ACP (`forge-sdd acp`) permanece e passa a manter o heartbeat do pool.
*   `.agents/commands/` e `.agents/roles/` deixam de existir (viraram skills); `sdd/features/`, `sdd/memory/progress.md` e a fila global `sdd/.queue/` deixam de ser o fluxo.
*   A fila e o status passam a ficar na pasta da iniciativa; `sdd/.queue/{activity,stations}` migram para `sdd/.runtime/`.

**Como migrar:** rode `forge-sdd update --dry-run` para ver o plano e `forge-sdd update --upgrade` para aplicar. Arquivos de comando ou papel que você editou são preservados e listados.

### Versão 3.2.1-beta — Mascotes 3D Three.js no Studio e Visualização de Tarefa Ativa por Agente (Beta)

Atualização incremental da linha v3.2 (versão 3.2.1-beta) trazendo melhorias visuais e ergonômicas ao **Forge Studio**:

*   **Motor 3D Three.js Embarcado para os 5 Mascotes:** Integração nativa do Three.js embutido em `internal/studio/assets/three.min.js` via `embed.FS` (100% offline). Renderização 3D idêntica à do site oficial com floating bob, sombra dinâmica, olhar reativo ao mouse (`mousemove`), piscadas naturais, oscilação de antena, reações de salto (*hop*) e fallback SVG 2D automático (`CLS = 0`).
*   **Visualização de Atividade Viva por Agente:** Cada card das 5 estações agora conta com uma caixa destacada indicando exatamente o que o agente está executando no momento (`EM EXECUÇÃO`, `RETRABALHO SOLICITADO`, `AUDITANDO` ou `STANDBY`), com ID da tarefa, título e ponto pulsante em tempo real.
*   **Modo DEMO Enriquecido:** A simulação percorre sequencialmente o ciclo de vida real demonstrando o trabalho de cada um dos 5 especialistas com contratos de transição e animações dedicadas.
*   **Porta Dinâmica em Testes:** Servidor HTTP agora suporta `Port: 0` para portas efêmeras do SO, eliminando colisões de bind quando o usuário está com o Studio aberto durante execuções de teste.

### Versão 3.2.0-beta — Forge Studio (Módulo Visual Plugável), Filas Atômicas por Estação e Handoff Determinístico (Beta)

Entrega do ciclo v3.2 (versão 3.2.0-beta) integrando o módulo visual plugável do Forge Studio e o motor de filas atômicas com handoff determinístico entre as 5 estações (Feature 59, 4 entregas: `feat-59-01` a `feat-59-04`).

*   **Forge Studio & Servidor Read-Only HTTP/SSE (`forge-sdd studio`):** Servidor local isolado em `127.0.0.1:4321` sem nenhuma dependência Go externa (`net/http` e `embed.FS` nativos da stdlib — `ARQ-03`, `ARQ-04`). Rejeita mutações com `405 Method Not Allowed` (`SEG-01`, `SEG-06`) e distribui snapshots via Server-Sent Events (`/api/events`).
*   **Interface Web Embarcada com 5 Mascotes & Trilho de Handoff:** Frontend completo pré-embutido em `internal/studio/assets/` com visualização dos 5 mascotes (`Líder`, `PM & Arquiteto`, `Planejador`, `Builder` e `Governança`) usando fallback SVG 2D de alta fidelidade e `CLS = 0`, trilho processual animado com pacote em trânsito e loop de retrabalho `05 ↺ 04`, cards de status e chaveador de modo `LIVE / DEMO`.
*   **Filas Individuais por Estação com Idempotência Estrita (`forge-sdd queue handoff` e `stations`):** Persistência atômica via arquivo temporário + `os.Rename` em `sdd/.queue/stations/<station>.json`, cálculo de `IdempotencyKey` via SHA-256 e sincronização bidirecional com a fila do Builder mantendo total retrocompatibilidade com `sdd/.queue/queue.json`.
*   **Auditoria Contínua da Governança:** Cartão do Inspetor de Governança apresentando o parecer em tempo real da Camada B e conformidade determinística com os 7 pilares constitucionais (`ARQ`, `SEG`, `DUP`, `COD`, `TST`, `FLX`, `GOV`).

### Versão 3.0.1-beta.1 — Site Estático Oficial (Astro 5 SSG), Vídeo Player e Correções Visuais (Beta)

Segunda entrega beta da linha v3.0 baseada na branch `release/v3.0.1` (Feature 60 e Fixes 61 e 62). Entrega a aplicação estática oficial em `/site` para `https://forge-sdd.org`, com zero impacto sobre o binário Go (`ARQ-04`).

*   **Aplicação Estática Astro 5 SSG em `/site` (`https://forge-sdd.org`):** Arquitetura pré-renderizada no build com Core Web Vitals otimizados (`LCP < 1.2s`, `CLS = 0`), eliminação de scripts CDN externos bloqueantes e hidratação progressiva (`interactions.ts` e `mascot-3d.ts` com tree-shaking ESM e pausa via `IntersectionObserver`).
*   **SEO Técnico Completo & Schemas JSON-LD:** Canonical tags, OpenGraph, Twitter Cards, `robots.txt`, `sitemap-index.xml`, `llms.txt` e schemas Schema.org (`SoftwareApplication`, `WebSite`, `FAQPage`).
*   **Player de Vídeo Nativo Oficial:** Nova seção 06 com demonstração em vídeo (1080p Full HD, áudio stereo e controles nativos) e atalho de navegação no Header com ScrollSpy.
*   **Fix 61 & Fix 62 (Handoff Responsivo & Limpeza):** Barra viva de handoff reformulada com empilhamento fluido (`max-width: 1180px`), eliminando qualquer sobreposição horizontal entre a rota dos agentes e os artefatos; link oficial do Instagram atualizado para `@nathan.ramorim` e player de vídeo limpo sem metadados redundantes.
*   **Borda Cloudflare Workers:** Configuração declarativa em `site/wrangler.jsonc` com Static Assets e cabeçalhos de segurança HTTP com cache imutável de 1 ano para bundles em `/_astro/*`.

### Versão 3.0.0-beta — Agentes Independentes, Fila do Builder, Portão de Governança (A/B/C), Constituição por IDs e Auto-Skills (Beta)

Inaugura o ciclo major **v3.0.0-beta** (Discovery 58, 7 entregas: `feat-58-01` a `feat-58-07`), consolidando e substituindo os discoveries 53 e 56 sem dependência de modelos externos e incorporando ao core do Forge-SDD os mecanismos universais validados em `busize-solutions/planning-brain-governanca`. Publicada como Beta diretamente na branch `feat/58-orquestracao-autonoma-governanca-skills` com Pull Request mantido aberto para estabilização (Regra 11).

*   **Topologia de 5 Estações Independentes (`.agents/roles/` para Claude, Gemini e Copilot):** os papéis do Forge-SDD agora têm fonte canônica única em `.agents/roles/` (`lider`, `pm-architect`, `planner`, `builder`, `governance`, `archivist`, `migrator`), com adaptadores nativos em `.claude/agents/*.md`, `.gemini/skills/*.chatmode.md` e `.github/chatmodes/*.chatmode.md`. O **Líder** coordena o fluxo, o **PM + Arquiteto** gera `discovery` e `criteria` sujeitos ao Gate obrigatório de Revisão de Spec (`FLX-01`), o **Planejador** gera o `plan` mapeando rules por task, o **Builder** executa pela fila e o **Analista de Governança** audita em modo somente leitura.
*   **Constituição por IDs Estáveis + Rules Modulares (`GOV-04` e `DUP-10`):** `sdd/memory/constitution.md` passa a declarar "o quê e por quê" com IDs canônicos estáveis (`ARQ-*`, `SEG-*`, `DUP-*`, `COD-*`, `TST-*`, `FLX-*`, `GOV-*`), enquanto `.agents/rules/sdd-*.md` explicam "como cumprir" citando os IDs no frontmatter sem duplicar o texto da Constituição. Inclui no scaffold o Catálogo de Conceitos (`sdd/spec/concepts.md`), modelo de ADR (`sdd/spec/adr/adr-0000-modelo.md`) e template de PR com bloco de exceção com prazo (`constitution-exception`).
*   **Reuse Check Obrigatório na Spec (`/discovery`, `/split-features` e `/nova-feature` para Claude, Gemini e Copilot):** toda especificação exige as seções `Modelo do módulo` (`completo | enxuto` — `ARQ-11`), `O que já existe` (`DUP-02` — decisão de reusar, estender ou criar com justificativa) e `Dependências novas` (`SEG-07`).
*   **Motor Determinístico da Fila do Builder (`forge-sdd queue`):** novo comando CLI (`forge-sdd queue enqueue|next|complete|review|list|panel`) que gerencia `sdd/.queue/queue.json`, bloqueando o enfileiramento de specs sem Reuse Check e coordenando o ciclo `queued → building → review_pending → approved | changes_requested`.
*   **Portão de Governança em 3 Camadas (`forge-sdd gate` + `/revisar` + `/status` para Claude, Gemini e Copilot):**
    *   *Camada A (Determinística):* `forge-sdd gate --mode observacao|bloqueio` verifica automaticamente convenção de branch (`P-01`), existência e Reuse Check da spec (`P-02`/`P-03`), segredos (`P-13`), dependências novas (`P-14`), exceções dentro do prazo (`P-20`), orçamento de `progress.md` (`P-21`) e integridade de IDs entre `.agents/rules/` e a Constituição (`P-23`).
    *   *Camada B (Analista de Governança Semântico):* audita Arquitetura, Boas Práticas e Segurança (`S-01..S-07`) com proteção contra prompt injection (`FLX-08`), exigindo evidência concreta (`arquivo`, `linha`, `evidencia`, `regra`) validada por `forge-sdd queue review`.
    *   *Camada C (Painel Executivo no Líder):* `/status` para Claude, Gemini e Copilot (e `forge-sdd queue panel`) devolve ao humano a visão consolidada do que já foi feito e aprovado pela Governança, como está cada etapa ativa e o que ainda não foi desenvolvido.
*   **Motor de Auto-Skills (`forge-sdd skills`):** atividades padronizadas que se repetem pela Regra de Três (`DUP-05`) ou na revisão de Fim de Onda (`GOV-03` em `/archive` para Claude, Gemini e Copilot) são propostas e aprovadas via `forge-sdd skills propose|approve|sync|list`, gerando a skill canônica em `.agents/skills/<slug>/SKILL.md` e sincronizando automaticamente para `.claude/skills/` e `.gemini/skills/`.
*   **Importação Idempotente de Governança Externa (`forge-sdd governance`):** suporte nativo ao padrão `manifest.yaml` (`bloco` demarcado na `constitution.md`, `substituir`, `criar_se_ausente`, `mesclar`, `criar_uma_vez` e registro em `docs/governanca/VERSAO`).

### Versão 2.4.0 (Estável) — Telemetria com Cobertura Total e Relatório de Métricas

Promovida direto a estável (2026-09-05), sem passar por tag beta — desvio pontual da Regra 11, autorizado explicitamente pelo usuário; PR #53 mergeado em `main` via rebase com bypass de review (`--admin`). Revisão de código (`/code-review`) no diff antes do merge encontrou e corrigiu 4 achados: 4 prompts do Copilot (`discovery`/`archive`/`nova-feature`/`split-features`) estavam com conteúdo antigo duplicado (nunca migrado para o padrão de adaptador fino, faltando o passo de telemetria), `forge-sdd report` escrevia parte da saída fora do writer configurável do comando, `ClassifySessionType` classificava por substring em vez de prefixo (risco de falso positivo tipo `feat-42-fix-race-condition.md`), e um teste sem `gofmt`.

*   **Nenhuma sessão perdida:** `/discovery`, `/split-features`, `/nova-feature` e `/archive` agora gravam telemetria automaticamente (junto de `/proxima-feature`, `/revisar` e `/novo-fix`, que já gravavam) — antes, qualquer sessão que passasse só por esses quatro comandos não deixava rastro nenhum em `sdd/.metrics/`.
*   **Novo comando `forge-sdd report`:** mostra, por feature/fix/discovery, quantos tokens foram gastos, quais modelos de IA foram usados, quanto durou cada sessão, e há quanto tempo (medido pela telemetria) o projeto está ativo — sem precisar abrir cada arquivo de métrica manualmente.

### Versão 2.3.0 (Estável) — Ergonomia de Comandos e Sincronização

Promove para `main` (2026-09-05) todo o ciclo beta acumulado desde a v1.9.4: v2.0.0-beta (Forge-SDD Slim), v2.2.0-beta (Agent Rules e branch por feature) e esta entrega (fix-52 + discovery-03, feat-03, 6 entregas: comando do Claude quebrado, `/status` sem sincronização remota, clarify ausente, e confirmação de delegação a subagente). PRs #47, #48 e #50 mergeados em sequência via rebase merge, com bypass de review (`--admin`) autorizado explicitamente pelo usuário. Antes da promoção, uma revisão de código (`/code-review`) no diff acumulado encontrou e corrigiu 3 problemas: descrição de comando quebrada no cheat-sheet do `init` (regressão visível a todo usuário), corte de orçamento de `lessons.md` que não truncava uma entrada única grande demais, e sobrescrita silenciosa de telemetria quando duas gravações caem no mesmo segundo.

*   **`.agent/` renomeada para `.agents/` (fix-52):** ajuste de nome pedido antes de qualquer publicação estável — a fonte única de agente (`v2.2.0-beta`) nunca chegou a ser publicada com o nome antigo. `forge-sdd update` migra automaticamente projetos que já tinham `.agent/`, preservando `rules/` do usuário sem perda de conteúdo.
*   **`/nova-feature` para Claude:** `.claude/commands/*.md` (sem `.prompt`) — o Claude Code descobre slash commands pelo nome do arquivo sem `.md`, então `.claude/commands/nova-feature.prompt.md` registrava `/nova-feature.prompt`, não `/nova-feature`, quebrando o comando recomendado por todo handoff (`/nova-feature`, `/status`, etc.). Gemini (`.gemini/prompts/*.prompt.md`) e Copilot (`.github/prompts/*.prompt.md`) não mudam — mantêm a extensão correta de cada ferramenta. `forge-sdd update` remove o nome antigo automaticamente.
*   **`/status` para Claude/Gemini/Copilot:** roda `git fetch` e compara ahead/behind da branch atual e de `main` contra `origin` antes do relatório; se o VCS configurado for GitHub, cruza `gh pr list` com `sdd/features/index.md` e reporta em uma nova seção "Divergência Remota" branches órfãs ou PRs abertos não referenciados no índice — achado real desta sessão: uma branch remota com uma correção completa ficou sem PR nem entrada no índice.
*   **Clarify em `/nova-feature`, `/novo-fix` e `/discovery` (Claude/Gemini/Copilot):** os três comandos avaliam a descrição recebida contra sinais objetivos (critério de aceitação ausente, escopo com mais de uma leitura plausível, dependência externa não mencionada) e só perguntam ao usuário quando detectam lacuna real — heurística única em `sdd/memory/clarify.md`, referenciada pelos três, nunca copiada.
*   **Confirmação de delegação a subagente (Claude/Gemini/Copilot/OpenAI):** o passo `PLAN` do lifecycle (`CLAUDE.md`/`GEMINI.md`/`OPENAI.md`/`copilot-instructions.md`) passa a perguntar objetivamente, antes de cada próxima atividade/comando, se deve ser delegada a um subagente — decisão deixa de ser implícita, com critério documentado e fallback "não aplicável" para ferramentas sem esse conceito.
*   **Política de retenção de releases (feat-51):** só as 3 versões estáveis mais recentes ficam visíveis nas Releases do GitHub (mais qualquer beta ativa publicada depois delas) — limpeza automática a cada nova release. Toda versão beta passa a exibir o selo "Pre-release" e é obrigada a trazer uma lista real do que foi melhorado.

### Versão 2.2.0-beta — Agent Rules e Branch por Feature (Beta)

Pacote da discovery-02: elimina a duplicação de conteúdo de comandos entre agentes e formaliza a estratégia de branch para features quebradas em subpastas. Publicado como beta (Regra 11) sobre a `v2.0.0-beta`, ainda não promovida.

*   **`.agent/rules/*.md`:** pasta neutra na raiz do projeto para regras de domínio (design system, arquitetura, acessibilidade, ...) — qualquer agente configurado (Claude, Gemini, Copilot, OpenAI) consulta os mesmos arquivos, sem duplicar conteúdo entre `.claude/`, `.gemini/`, `.github/`. `forge-sdd update` cria a pasta se ausente e nunca sobrescreve regra já existente.
*   **`.agent/commands/*.md`:** os 13 comandos SDD passam a ter um corpo de instrução canônico único. `.claude/commands/`, `.gemini/prompts/` e `.github/prompts/` continuam existindo — é o mecanismo de descoberta de cada ferramenta (`/comando` no autocomplete de cada agente não muda) — mas agora contêm só o frontmatter/sintaxe específicos e uma referência ao corpo compartilhado. Uma mudança de comportamento de comando passa a ser feita uma vez, não três.
*   **Branch única por pasta de feature quebrada:** `/nova-feature`, `/proxima-feature` e `/novo-fix` agora tratam `sdd/features/<prefixo>-ID-<nome>/` como uma única unidade de branch, agrupando todas as subtarefas — nova Regra 15 da Constituição.
*   **Pergunta obrigatória de branch de partida e retomada:** antes de criar uma branch, os três comandos acima perguntam de onde partir (default `main`) e checam (`git branch --list <prefixo>/*`) se já existe uma branch da mesma feature/fix de sessão anterior a retomar.

### Versão 2.0.0-beta — Forge-SDD Slim (Beta)

Pacote completo de simplificação e aprendizado contínuo, resultado da discovery-01 (análise como Eng. de Software Sênior + UX Sênior). **Breaking change controlado** — publicado como beta antes de promover a versão estável.

*   **Telemetria que não falha mais em silêncio:** a gravação de `sdd/.metrics/session-*.json` deixou de depender de um passo tardio de um prompt longo — agora é feita por um comando determinístico do próprio binário (`forge-sdd session record`), disparado em `/proxima-feature`, `/revisar` e `/novo-fix`. Quem já tinha "telemetria ativada" mas via o arquivo não aparecer vai notar a diferença.
*   **`forge-sdd doctor` agora lê a telemetria, não só grava:** novo resumo agregado (sessões aprovadas/reprovadas/bloqueadas) direto no diagnóstico do projeto.
*   **Os agentes aprendem com os próprios fixes:** novo `sdd/memory/lessons.md`, atualizado automaticamente a cada correção aprovada (`forge-sdd lessons add`) e consultado por Builder/Revisor antes de implementar ou revisar — o mesmo tipo de erro não precisa ser redescoberto duas vezes.
*   **MCPs e VCS configuráveis por projeto:** a Constituição agora tem um campo para declarar se o projeto usa GitHub, Azure DevOps ou nenhum VCS automatizado, e se MCPs como `context7`/`git` estão de fato respondendo — sem mais assumir `gh pr create` e MCPs sempre disponíveis.
*   **Um fluxo, uma fonte da verdade:** `sdd/FLOW.md` passa a ser a referência única do pipeline por feature (Discovery → Split → Branch → Especificação → Build → Revisão → PR), citado por `CLAUDE.md`/`GEMINI.md`/`copilot-instructions.md` em vez de reescrito em três lugares divergentes.
*   **Menos duplicação, mesma capacidade:** a lógica de nomenclatura (sequencial/hash/workitem), antes copiada em ~14 lugares, agora vive em um único arquivo referenciado pelos três agentes.
*   **Auditoria de comandos publicada:** mapeamento dos 12 comandos de chat com recomendações de simplificação para uma próxima rodada (sem remoção nesta versão).

### Versão 1.9.4 (Estável)

**Telemetria funcionando para todos os agentes:** Antes, a gravação de métricas de uso ao final de uma sessão só acontecia de fato ao usar o agente Gemini — Claude e Copilot silenciosamente deixavam de registrar telemetria mesmo com a opção ativada no projeto. Agora os três agentes gravam a telemetria corretamente ao concluir uma feature ou correção.

### Versão 1.9.3 (Estável)

Release apenas de documentação: sincroniza a seção "Novidades" do `README.md`/`npm/README.md` (que estava travada na v1.9.0-beta) com o estado real do projeto, para que a página do pacote no NPM reflita as últimas mudanças. Sem alteração de código/comportamento.

### Versão 1.9.2 (Estável)

Esta release traz duas correções pontuais no comando `update`/scaffold.

*   **Correção na Troca de Convenção de Nomenclatura:** Agora é possível trocar a convenção de nomenclatura (`sequencial`, `hash` ou `workitem`) de um projeto já inicializado usando `forge-sdd update --naming-convention <valor>` — antes essa opção era aceita mas silenciosamente ignorada em projetos existentes.
*   **Comando `/novo-fix` disponível para Copilot:** O comando `/novo-fix`, disponível desde a v1.9.1 para Claude e Gemini, também passa a existir para o agente Copilot (o default do CLI) — antes o arquivo nunca era gerado para esse agente.

### Versão 1.9.1 (Estável)

Esta release estável consolida todo o ciclo de betas desde a v1.7.0: nomenclatura configurável, redução da curva de aprendizado para quem está começando, correções de robustez na telemetria e no diagnóstico do projeto, e correções no comando `update`.

*   **Convenção de Nomenclatura Configurável:** Escolha entre nomenclatura `sequencial`, `hash` ou `workitem` no `init`, com auto-healing e detecção de deriva de convenção no `doctor` para projetos existentes.
*   **Onboarding Mais Simples:** `init` agora imprime um cheat-sheet dos comandos disponíveis, `/status` sempre sugere o próximo passo, e um novo comando `/tutorial` guia um ciclo SDD completo fictício para quem está começando.
*   **Modo Iniciante:** `/constitution` pode gerar explicações em linguagem simplificada, com exemplos no lugar de jargão técnico.
*   **Comando `forge-sdd autopilot`:** Ativa o modo autopilot somente após um número mínimo de ciclos completos registrados em telemetria, com bypass consciente via flag.
*   **Comando `/novo-fix`:** Fluxo dedicado para criar branches e especificações de correção (`fix-`).
*   **Telemetria Mais Confiável:** Estimativa real de tokens de entrada/saída e ativação/desativação dinâmica baseada no `.sddrc`.
*   **Diagnósticos Adicionais no `doctor`:** Detecção de nome padrão de projeto não alterado (`"meu-projeto"`), de métricas granulares corretamente referenciadas em subpastas, e verificação do arquivo de métricas no local correto do projeto.
*   **Atualização Confiável para Versões Beta:** Agora é possível atualizar o CLI diretamente para a última versão beta publicada usando `update --upgrade`, sem precisar informar o número da versão manualmente. Falhas de conexão ao verificar novas versões passam a ser avisadas claramente, em vez de serem ignoradas silenciosamente.

### Versão 1.9.1-beta (Beta)

Esta release beta adiciona convenção de nomenclatura configurável, auto-healing no doctor e melhorias na telemetria.

*   **Convenção de Nomenclatura Configurável:** Configuração de nomenclatura (`sequencial`, `hash` ou `workitem`) no `init` e preservação/auto-healing nos comandos do `doctor`.
*   **Melhorias na Telemetria:** Estimativa real do input/output de tokens e ativação/desativação dinâmica de telemetria baseada no `.sddrc`.
*   **Comando `/novo-fix`:** Adicionado o comando `/novo-fix` e melhor suporte a branches e arquivos `fix-` no fluxo SDD.

### Versão 1.9.0-beta (Beta)

Esta release beta reduz a curva de aprendizado do Forge-SDD para quem está começando, na era dos agentes de IA autônomos (Discovery 5ae2).

*   **Cheat-Sheet de Comandos:** O `forge-sdd init` agora imprime a lista completa dos comandos SDD disponíveis para os agentes escolhidos ao final da inicialização.
*   **`/status` Prescritivo:** O comando `/status` (Copilot, Claude e Gemini) agora sempre sugere o próximo comando a ser executado, com base no estado real do progresso do projeto.
*   **Diagnóstico de Deriva de Nomenclatura:** O comando `forge-sdd doctor` passa a detectar quando um projeto mistura a nomenclatura sequencial (`feat-NN`) com a nomenclatura por hash (`feat-xxxx`), alertando o usuário sobre a inconsistência.
*   **Onboarding Guiado:** Novo comando `/tutorial` (Copilot, Claude e Gemini) guia o usuário por um ciclo SDD completo e fictício, isolado dos dados reais do projeto.
*   **Comando `forge-sdd autopilot`:** Novo comando CLI que ativa o modo autopilot somente após um número mínimo de ciclos completos registrados em telemetria, com bypass consciente disponível via flag (independente do loop de autopilot em si, que segue em teste na branch `feat/cli-autopilot-autonomy`).
*   **Modo Iniciante:** O comando `/constitution` (Copilot, Claude e Gemini) passa a perguntar, opcionalmente, se o usuário prefere explicações em linguagem simplificada, com exemplos concretos no lugar de jargão técnico.

### Versão 1.7.1-beta.5 (Beta)

Esta release beta traz correções e alinhamento no fluxo de descobertas (discovery).

*   **Plano de Discovery Padronizado:** O prompt de `/discovery` de todos os agentes (Copilot, Claude e Gemini) foi atualizado para gerar obrigatoriamente o arquivo `plan-XX-*.md` na pasta `sdd/discovery/` contendo o roadmap e sugestão de quebra de tarefas/features.

### Versão 1.7.1-beta.4 (Beta)

Esta release beta traz atualizações na governança de releases de teste.

*   **Agrupamento Opcional de Releases Beta:** Flexibilizada a Regra 11 da Constituição para permitir, de forma opcional, agrupar e acumular múltiplos fixes ou features na mesma branch ou versão beta antes de gerar um novo bump ou tag, otimizando o fluxo.

### Versão 1.7.1-beta.3 (Beta)

Esta release beta traz melhorias de diagnósticos da integridade do projeto.

*   **Diagnóstico de Nome Padrão do Projeto:** O comando `doctor` e os prompts `/doctor` dos agentes passam a verificar se o projeto ainda utiliza o nome genérico `"meu-projeto"`, listando as correções e os cabeçalhos de agentes recomendados a serem renomeados.

### Versão 1.7.1-beta.2 (Beta)

Esta release beta traz a correção e robustez no mapeamento de métricas de telemetria das sessões.

*   **Métricas Granulares em Subpastas:** O Orquestrador agora referencia o caminho relativo completo da feature ou subtask (ex: `sdd/features/feat-1234-auth/task-01.md`) nas métricas registradas.
*   **Registro Incondicional de Sessões:** Métricas são gravadas incondicionalmente no encerramento de sessão, inclusive cobrindo timeouts, inatividade ou encerramentos sem progresso, registrando o esforço de telemetria.

### Versão 1.7.0 (Estável)

Esta release oficial e estável consolida o ciclo de desenvolvimento de diagnósticos, refinamento e agrupamento físico de especificações.

*   **Comandos `doctor` e `destroy`:** Novo utilitário CLI para diagnóstico de saúde da estrutura SDD do projeto (`doctor`) e purga segura e interativa dos scaffolds (`destroy`).
*   **Refinamento do Comando `init`:** Criação automática e isolamento de pastas de projetos com base nos parâmetros ou formulários interativos, além de sumário de fechamento visual das stacks configuradas.
*   **Agrupamento de Features/Discoveries:** Suporte completo para agrupar fisicamente tarefas e subfeatures complexas em pastas nomeadas para organizar o escopo de entregas e planos de discovery (Regra 13 da Constituição).
*   **Prompts de IA Atualizados:** Templates de comandos (`/split-features`, `/nova-feature`, `/discovery`) e instruções de sistema atualizados para todos os 4 agentes de IA suportados (Gemini, Claude, Copilot, OpenAI).

### Versão 1.6.1-beta.3 (Beta)

- **Fase 41 — Agrupamento de Features e Discovery**:
  - **Agrupamento Físico de Features/Tasks:** As subfeatures e tarefas geradas por quebra de plano ou features complexas agora são agrupadas em subpastas com o nome da feature (ex: `sdd/features/feat-XX-nome-feature/task-YY.md`).
  - **Agrupamento pelo Discovery:** Ao quebrar um plano de discovery, a subpasta de feature criada sob `sdd/features/` reflete exatamente o nome do discovery original (ex: `sdd/features/feat-XX-nome-discovery/`).
  - **Varredura Recursiva no CLI:** O comando CLI `doctor` foi refatorado para varrer recursivamente todas as subpastas em busca de arquivos de feature (`feat-`) e task (`task-`).
  - **Instruções e Prompts Atualizados:** Ajustados os prompts de sistema e chat (`/split-features`, `/nova-feature`, `/discovery`) nos 4 agentes suportados (Gemini, Claude, Copilot e OpenAI) para impor a nova regra física.

### Versão 1.6.1-beta.2 (Beta)

- **Fase 40 — Refinamento do Comando `init` e Relatórios**:
  - **Inteligência de Pastas no CLI:**
    - `forge-sdd init meu-projeto`: Cria a subpasta `./meu-projeto/` e inicializa o scaffolding dentro dela.
    - `forge-sdd init` (sem argumentos): Abre o formulário interativo e, ao final, cria uma subpasta com o nome digitado para o projeto, inicializando nela.
    - `forge-sdd init .`: Inicializa na pasta atual, detectando automaticamente o nome do projeto com base no nome do diretório físico.
  - **Relatórios de Fechamento:** Ao concluir `init` ou `update`, exibe um resumo visual consolidado das escolhas (Nome do projeto, Stack, BD, Idioma, Agentes e Telemetria).

### Versão 1.6.1-beta.1 (Beta)

- **Fase 39 — Comandos doctor e destroy no CLI**: 
  - Adicionado o comando `doctor` para diagnóstico completo de saúde dos componentes da metodologia, detecção de arquivos faltantes e progresso de features locais.
  - Adicionado o comando `destroy` para remover com segurança e de forma interativa a estrutura inteira e configurações de agentes do repositório (com suporte a `--dry-run` e `--yes`).
- **Ajustes de UI de Update**: O prompt de atualização de agentes agora exibe os agentes existentes desmarcados com o sufixo `(Já instalado)`, evitando sobrescritas acidentais e permitindo a seleção seletiva.
- **Purga de Arquivos Obsoletos**: O CLI apaga automaticamente arquivos de comandos descontinuados (como o `/install-skill`) para evitar incompatibilidades.

### Versão 1.6.1-beta.0 (Beta)

- **Fase 38 — Detecção Inteligente e Upgrade no CLI**: O CLI agora detecta automaticamente se o diretório alvo já possui a metodologia estruturada de SDD e redireciona para a interface de upgrade.
- **Consulta ao NPM Registry**: O CLI consulta de forma assíncrona as versões oficiais (`latest`) e de teste (`beta`) direto no repositório NPM para que o usuário selecione para qual deseja atualizar.

### Versão 1.6.0 (Estável)

- **Fase 36 — Documentação Estruturada**: Estruturação de diagramas conceituais Mermaid detalhados para visualização clara de fluxos e arquitetura.
- **Fase 35 — Remoção de Skill Incompleta**: Limpeza completa da funcionalidade de instalação de skill (`/install-skill`) em todos os prompts, agentes e documentação.
- **Fase 34 — Reestruturação de Prompts por Agente**: Migração dos prompts do Copilot e unificação dos prompts de sistema e habilidades customizadas específicas para Gemini, Claude e Copilot.
- **Fase 33 — Sincronização Automática da Wiki**: A documentação oficial (diretório docs/ e README) agora é enviada e atualizada automaticamente na wiki do repositório lp-forge-sdd a cada nova tag publicada.
- **Fase 32 — Geração de Release Notes**: Agora o agente documenta as entregas de cada feature de forma automática e em linguagem clara de produto ao encerrar as tarefas.
- **Fase 31 — Preservação de Domínio no Upgrade**: As atualizações do Forge-SDD ou do CLI protegem e preservam todas as suas especificações e arquivos de domínio do usuário.
- **Fase 30 — Correções de Fluxo de Branches**: Ajustado o fluxo de desenvolvimento automático do agente para garantir criação prévia de branches e integração robusta de PRs via `gh` CLI.

### Versões Anteriores (v1.5.3 para trás)
- **Fase 29 — Consolidação de Distribuição NPM**: Remoção do suporte ao Homebrew para focar a distribuição e execução do CLI inteiramente via `npx` simplificando pipelines.
- **Fase 28 — Guia de Fluxo de Desenvolvimento**: Lançamento do Guia de Fluxo do SDD (`sdd/FLOW.md`) detalhando boas práticas de splits de feature e discovery.
- **Fase 27 — Atualização de Node no CI**: Upgrade dos workflows do GitHub Actions para utilizar Node 24 para garantir o pipeline livre de depreciation warnings.
- **Fase 26 — Posicionamento Open Source**: Nova documentação e README estruturado que estabelece formalmente o forge-sdd como código aberto para controle de fluxos IA.
- **Fase 24 — Handoff Automático**: Encerramento automático de features com geração de commit semântico e criação direta de Pull Request via linha de comando.
- **Fase 23 — MCP e Habilidades por Agente**: Configurações de ferramentas MCP e habilidades específicas isoladas e customizadas para Gemini e Claude.
- **Fase 22 — Detecção Inteligente de Instalação**: Comando `/upgrade-sdd` detecta automaticamente se o CLI foi instalado via NPX ou Brew, instruindo a forma certa de atualizar.
- **Fase 21 — Instalação de Skills via URL**: Novo comando `/install-skill` para baixar e adaptar skills de IA diretamente de links públicos do GitHub para o seu projeto.
- **Fase 20 — Refinamento C4 Model**: Diagramas Mermaid C4 simplificados e padronizados para garantir perfeita compatibilidade de renderização visual.
- **Fase 19 — Integração de Arquitetura C4**: Capacidade de descrever arquiteturas complexas usando diagramas de fluxo e sequência C4 Model representados via Mermaid.
- **Fase 18 — Protocolo de Handoff**: Mecanismo de transição estruturado entre fases de desenvolvimento para prevenir perda de contexto e memória entre agentes.
- **Fase 17 — Onboarding Simplificado**: Guias rápidos ("Getting Started") reestruturados para facilitar o onboarding em repositórios novos e já existentes.
- **Fase 16 — Comando de Constituição Automática**: Comando `/constitution` para varredura do codebase do projeto, gerando regras e o stack tecnológico automaticamente.
- **Fase 15 — Guardrails de SDD**: Validações automáticas para escrita de especificações e features mantendo a qualidade técnica das fases.
- **Fase 14 — Comando /discovery**: Introdução do `/discovery` para criar automaticamente especificações de produto e critérios técnicos refinados a partir de breves ideias.
- **Fase 13 — Documentação Multi-Agente**: Atualização dos READMEs principais e do wrapper NPM para documentar e apoiar o uso do Gemini, Claude e Copilot.
- **Fase 12 — Deploy Automatizado da Landing Page**: Pipeline automatizado no Vercel e NPM que garante a publicação contínua da landing page e a atualização do pacote NPM.
- **Fase 11 — Estruturas Unificadas de Agentes**: Padronização dos diretórios de MCP, prompts e skills entre Gemini, Claude e Copilot.
- **Fase 10 — Landing Page Oficial**: Criação da landing page oficial em `site/` para visualização online do forge-sdd e seus comandos.
- **Fase 9 — Suporte Multi-Agente**: Possibilidade de escolher Claude, Gemini ou GitHub Copilot durante o scaffold inicial para gerar configurações focadas no agente escolhido.
- **Fase 8 — Execução via NPX**: Wrapper NPM que possibilita executar o CLI via `npx forge-sdd init` sem necessidade de ambiente local com Go pré-instalado.
- **Fase 7 — Compilação Multi-Plataforma**: Automação com GoReleaser para gerar binários e publicar em GitHub Releases a partir de tags Git.
- **Fase 6 — Teste de Conformidade (Self-test)**: Cobertura de testes automatizados com golden files para atestar que atualizações não quebram o layout do scaffolding.
- **Fase 5 — Arquivos de Configuração de Versão**: Geração e controle da versão via `.sdd-version` e configurações do projeto no arquivo `.sddrc`.
- **Fase 4 — Pré-visualização com Dry-run**: Flag `--dry-run` para listar quais arquivos seriam gerados no disco sem de fato gravá-los.
- **Fase 3 — Execução Silenciosa com Flags**: Flag `--yes` para execução não interativa e simplificada do CLI ideal para automações.
- **Fase 2 — Prompt Interativo Moderno**: Interface amigável baseada em TUI (usando a biblioteca `huh`) para coletar parâmetros durante o `init`.
- **Fase 1 — Templates Embutidos no Executável**: Uso de `embed.FS` para carregar todos os templates no binário compilado eliminando dependência externa de assets.
- **Fase 0 — Base Estrutural**: Estruturação inicial do projeto Go, CLI integrado via Cobra CLI e definição dos stubs internos.
