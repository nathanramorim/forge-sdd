# ADR-0038: Execução de módulos externos

- **Data:** 2026-12-02
- **Status:** `aceito` (decisões do dono de 2026-11-20 na iniciativa 109 e aprovação da spec em 2026-12-02; vale com o merge do PR da feat-109-01 pelo dono)
- **Regras afetadas (IDs da constitution):** `ARQ-06` (acrescenta `modulo` à lista de comandos); `SEG-03` (exceção deliberada, descrita na D-6). Aplica `FLX-05`, `GOV-01`, `SEG-02`, `SEG-04`, `SEG-05`, `SEG-08` e `ARQ-04`.
- **Autor / Responsável:** Builder (feat-109-01), dono do projeto

## Relação com ADRs vigentes
- **ADR-0036: convive.** O `gh` do forge segue por argv e com prazo; o módulo chama o `gh` por conta própria, fora do controle do core.
- **ADR-0028: convive.** O campo `Módulos permitidos` já chega aos projetos por acréscimo.
- **ADR-0032: convive.** A linha nova da `ARQ-06` cabe no teto de 10.240 bytes da Constituição.

## Contexto
A 109 tira do core a operação de integrações opcionais (o primeiro caso é o quadro do GitHub Project) e a entrega como módulo: um binário de terceiros, em repositório próprio, que o forge executa. Hoje os únicos subprocessos são `git` e `gh`, por lista fixa e argv explícito (`SEG-03`). Rodar um programa que o core não escreveu quebra essa lista de propósito, e isso exige ADR antes do código (`FLX-05`, `GOV-01`). A regra inegociável da iniciativa (RN-1) é que, sem módulo, o forge fique byte a byte igual ao de hoje; a feat-109-01 trava esse comportamento com goldens antes de qualquer mudança.

## Opções Consideradas
1. **A. Módulo achado no PATH ou na pasta do projeto:** simples, mas um repositório clonado planta o binário e o agente que escreve no projeto o autoriza sozinho.
2. **B. Pasta do usuário, lista na Constituição, `sha256` e autorização por versão:** duas travas que o agente não controla (a lista versionada e o registro fora do repositório).
3. **C. Código do módulo dentro do core:** sem terceiros, mas o ciclo de lançamento e a licença ficam presos ao core, e o custo vai a todo projeto.
4. **D. Sandbox do sistema ou assinatura:** não há sandbox portável na stdlib (`ARQ-04`), e distribuir a chave de assinatura é o problema difícil; adiados.

## Decisão
Opção B.
- **D-1 Contrato v1.** O módulo traz um manifesto `modulo.json` ao lado do binário, lido sem executar nada, com `contrato.min`/`contrato.max`, `nome`, `versao`, `binario`, `comandos`, `eventos`, `capacidades` e `permissoes`. O core fala os contratos que conhece (v1); fora da faixa, recusa com "o módulo X exige o contrato N; este forge fala o contrato M", visível só no `doctor`. Eventos vão em JSON no stdin do binário e a resposta em JSON no stdout; campo desconhecido é ignorado nos dois sentidos, e só se remove ou renomeia com novo número de contrato (mudança só aditiva dentro do v1). Códigos de saída do módulo: 0 ok; 2 uso inválido; 3 contrato incompatível; 4 recusado por configuração; 5 falha externa. Para o core, qualquer código diferente de 0 vira aviso, nunca falha da esteira.
- **D-2 Onde o módulo vive.** Só na pasta do usuário (`<os.UserConfigDir>/forge-sdd/modulos/<nome>/<versão>/`). O core nunca procura no PATH, na pasta do projeto nem por caminho relativo. Roda só se o nome está em `Módulos permitidos` na Constituição da branch base, o binário está instalado, o `sha256` do binário e do manifesto bate com o registro e o contrato é compatível.
- **D-3 Confiança por `sha256`.** A instalação (`forge modulo instalar --de <arquivo|https> --sha256 <hash>`; sem registro de módulos oficiais no core) grava o par de hashes em `confianca.json`, na pasta do usuário, fora do git. Binário com hash diferente do registrado é recusado e pede nova autorização.
- **D-4 Autorização por versão.** Quem autoriza é o dono, por menu, uma vez por versão, vendo nome, versão, hash e as `permissoes` declaradas. Sem resposta ou com "não", não executa. O modo `sem-humano` não autoriza módulo, e agente não autoriza: instalar é sempre ato humano (`SEG-02`).
- **D-5 Ambiente por lista.** O processo do módulo recebe diretório de trabalho igual à raiz do projeto e só `PATH`, `HOME`, `LANG`, `TERM`, `GH_TOKEN` quando declarado, `FORGE_CONTRATO`, `FORGE_DIR`, `FORGE_MODULO_DIR` e `FORGE_MODULO_CONFIG`. Nenhum outro segredo do ambiente é herdado (`SEG-04`, `SEG-05`). Tempo limite de 10 s (até 30 s se o manifesto pedir), stdout limitado a 64 KB, stderr saneado e limitado (`SEG-08`). A entrega de eventos é melhor esforço e nunca bloqueia a fila nem a esteira.
- **D-6 Quebra da lista fixa de comandos externos.** Até aqui só `git` e `gh` eram executados (`SEG-03`). Passa a existir uma segunda classe: o binário de um módulo autorizado, executado por argv explícito, sem shell, a partir do caminho absoluto da pasta do usuário e depois de conferido o `sha256` (nunca por `LookPath` no PATH). A exceção vale só para essa classe e só depois da D-2 a D-4; os demais subprocessos seguem pela lista fixa. O módulo, uma vez autorizado, pode chamar o `gh` por conta própria (ADR-0036 não o alcança).
- **D-7 `forge modulo` é comando oculto, mas exposto.** Entra na lista da `ARQ-06`; não aparece no `--help`. Sem módulo permitido (`nenhum` ou campo ausente), nada acontece: nenhuma leitura de disco do usuário, nenhum processo, nenhuma linha nova de saída. `--help` e `doctor` só mudam quando há módulo permitido; a falha de um módulo é só aviso no `doctor` e nunca altera o código de saída.
- **D-8 Linha de base.** Os goldens de `forge --help`, `doctor --harness --json`, `status --compact`, do comando desconhecido e dos códigos de saída, em `cmd/forge-sdd/testdata/sem-modulo`, travam o comportamento sem módulo antes de qualquer mudança de código (RN-1).

## Consequências
- **Positivas:** o core fica neutro e sem custo para quem não instala módulo; a integração do quadro evolui em ritmo próprio; o contrato aditivo permite outros módulos.
- **Negativas / Trade-offs:** o core passa a executar código de terceiros. Honestidade: nada disto impede um módulo autorizado de agir mal; protege contra binário trocado, repositório hostil e agente que se autoriza. Não há confinamento de leitura, escrita ou rede (as `permissoes` são declaradas e exibidas, não impostas).
- **Limite da conferência de hash (feat-109-03):** o `sha256` do binário é conferido imediatamente antes do exec e o processo é criado com o caminho exato conferido, mas sobra uma janela entre a leitura e o `execve` do sistema. Fechá-la exige executar por descritor de arquivo já conferido (`fexecve`/`memfd`, só Linux), que a stdlib não oferece de forma portável (`ARQ-04`). Quem consegue escrever na pasta do usuário já tem o poder do próprio usuário; o risco aceito é o de um processo desse usuário trocar o binário nessa janela.
- **Download (feat-109-03):** `forge modulo instalar --de https://...` recusa destino interno (privado, loopback, link-local, IPv4 mapeado) na conexão, não só pelo nome, e não usa proxy do ambiente.
- **`GH_TOKEN` declarado é entregue (feat-109-03):** o manifesto que declara `GH_TOKEN` (ou `env:GH_TOKEN`) nas permissões recebe o token do usuário; o menu de autorização diz "este módulo receberá o seu `GH_TOKEN`". As demais permissões seguem só declaradas.
- **Base e custo (feat-109-03):** a Constituição da base é lida só da principal pela leitura única do gate (`origin/<base>`, base vinda do `forge.json` da própria principal, sem fallback para branch local e sem rede no `--help`). O hash do binário é calculado por stream a cada `--help` com módulo permitido (até 512 MiB lidos do disco, sem carregar na memória); só `--help`, ausência de comando e nome desconhecido pagam. Enquanto o módulo roda, o forge ignora SIGINT e SIGTERM e espera o filho terminar.
- **Ações de acompanhamento:** sandbox do sistema, assinatura (`crypto/ed25519`) e escrita imposta ficam adiados. A execução em si (109-05) e o comando (109-08) entram em PRs seguintes e citam esta ADR. Os goldens de `--help` e `status --compact` mudam quando outras features alteram essas saídas; a atualização é revisada à mão, nunca às cegas.
