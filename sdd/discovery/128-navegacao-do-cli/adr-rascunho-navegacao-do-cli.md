# ADR-0039 (rascunho): Navegação do CLI, huh v1 e escolha guiada pelo harness

- **Data:** 2026-11-30 (ajustada em 2026-12-01 com o [Ajustar] do dono)
- **Status:** `proposto` (rascunho da iniciativa 128; vira `aprovado` com a Aprovação da spec e é movido para `sdd/spec/adr/` na task 128-09; número 0039 (a 0036, 0037 e 0038 já existem em `sdd/spec/adr/`))
- **Regras afetadas (IDs da constitution):** `ARQ-03` (catálogo do arsenal em `embed.FS`), `ARQ-04` (cumprido: bibliotecas Go puras e conteúdo embutido), `ARQ-06` (códigos de saída e `--non-interactive` passam a ser contrato da ajuda), `DUP-01`, `SEG-07`, `FLX-05`, `GOV-01` (nenhum ID criado ou removido)
- **Substitui em parte:** `D3` de `sdd/spec/decisions.md` (huh v0.3 vira huh v1.0.1); ADR-0011, opção 3 (a fila deixa de ser "huh com abas por item" e vira modelo bubbletea, sem TUI completa própria); ADR-0005 D-7 permanece.
- **Autor / Responsável:** Líder (discovery 128)

## Contexto
A navegação do `forge` não segue o arsenal do dono (`principios/construcao-de-cli.md`, `CLI-06` e `CLI-07`): Esc e Ctrl+C fazem a mesma coisa, há um atalho escondido (← → no menu principal), a ajuda é a do cobra em inglês e sem grupos, não há `--non-interactive` e todo erro sai com 1. A escolha de stack e banco no `init` oferece opções sem harness (Rust, MongoDB) e não instala nada conforme a escolha. A huh está na v0.3.0 (jan/2024) e a bubbletea na v0.25, importada direto em `internal/survey/gesture.go` mas marcada como indireta. Referência: `sdd/discovery/128-navegacao-do-cli/`.

## Opções Consideradas
1. **Manter huh v0.3 + cobra v1.9.1:** sem risco de dependência, mas sem teste do formulário real sem TTY e com a bubbletea antiga no Windows.
2. **huh v1.0.1 + bubbletea v1 + cobra v1.9.1 (escolhida):** mesma família, API estável, `go` 1.23.
3. **charm.land v2 (huh v2.0.3, bubbletea v2.2.0):** linha nova, exige `go` 1.25.8 a 1.26 e reescrita maior.
4. **TUI própria só com bubbletea:** recusada pela ADR-0011 e por `DUP-03`.

Para a lista de stacks: (a) manter a lista fixa no código; (b) **catálogo embutido do arsenal, só opções com harness mais "Outro" (escolhida)**; (c) baixar o arsenal da rede sempre no `init` (recusada: o `init` funciona sem rede); (d) **referência externa opcional**, só quando a pessoa a informa, por `git` em subprocesso (aceita, D-11; estende a ADR-0025, que fixa o clone fora do Go).

## Decisão
- **D-1 Ferramenta.** `github.com/charmbracelet/huh` v1.0.1; `bubbletea` v1.3.x como dependência direta; `cobra` v1.9.1 mantido. `internal/survey` continua o único pacote que importa `charmbracelet` (`DUP-01`).
- **D-2 Teclas.** Esc volta um nível (na raiz, sai com 0); Ctrl+C sai de qualquer tela com 130; Enter escolhe; `?` mostra as teclas. Todo formulário nasce de um construtor único que aplica o mapa de teclas, o modo acessível e o modo não interativo.
- **D-3 Modo de interação.** Interativo só com TTY na entrada e na saída e sem `--non-interactive`, `FORGE_NON_INTERACTIVE=1` ou `CI=true`. Fora disso, nenhum prompt abre: o comando usa a flag ou devolve "resposta necessária" com código 3. `FORGE_ACESSIVEL=1` ou `--acessivel` liga o `WithAccessible` da huh; `NO_COLOR` tira a cor.
- **D-4 Códigos de saída** documentados na ajuda raiz: 0 sucesso, 1 erro, 2 requisito faltando, 3 resposta necessária, 130 cancelado. Códigos existentes não mudam.
- **D-5 Menu como dados.** A árvore do menu é uma tabela em `cmd/forge-sdd`; cada folha chama `runSubcommand` (ADR-0005 D-7). O navegador de `internal/survey` guarda a pilha (trilha no título e cursor de cada tela).
- **D-6 Nada escondido.** Todo atalho aparece escrito no rodapé da tela em que vale. O gesto ← → do menu principal **fica** (→ liga e ← desliga o modo avançado) e o rodapé mostra "→ modo avançado · ← modo normal" com o estado atual; "Modo avançado" também é item de "Configurar". Os dois caminhos usam a mesma regra e a confirmação da ADR-0013 ao ligar.
- **D-7 Strangler por tela.** A troca acontece tela por tela atrás do `internal/survey`, nesta ordem: teclas e modo (sem trocar versão), menu e ajuda, troca de versão, fila, painel vivo e remoção do código antigo. Cada passo deixa a suíte verde e pode ser revertido sozinho.
- **D-8 Escolha guiada pelo harness.** No `init` (interativo e por flags) e no `/constitution`, stack, arquitetura, backend, frontend e banco vêm só de um catálogo embutido; opção sem documento no catálogo não aparece. Toda lista tem "Outro", que grava `outro:<nome>` marcado "sem harness no forge"; valor de flag fora do catálogo vira "Outro" com aviso. **Substituída em parte pelo rascunho ADR-0040 (iniciativa 130):** o `init` interativo passa a ser o assistente da 130; com a D1 dela, banco, arquitetura, backend e frontend ficam nas flags e na `/constitution`.
- **D-9 Arsenal pré-instalado, uma fonte só.** `internal/catalogo` embute, sem edição, a lista fechada de documentos do arsenal do dono (commit registrado em `ORIGEM.json` com sha256 por arquivo) e um `catalogo.json` do forge. Atualizar é rodar o sincronizador num PR; teste de hash impede edição à mão. O conteúdo vai para `.agents/arsenal/` do projeto só para as opções escolhidas, separado dos templates do harness SDD.
- **D-10 Camada de dados é fundamento e substituível.** Escolher banco instala `principios/clean-architecture.md` e grava no `stack.md` do projeto: porta com nome de negócio, um adaptador por banco, trocar banco é trocar adaptador. O banco define conector e libs sugeridos para a stack, só os citados no arsenal embutido.

## Consequências
- **Positivas:** navegação previsível e igual em toda tela; automação sem travar em prompt; formulário testável sem TTY (`TST-04`); acessibilidade básica; ajuda que se lê.
- **Negativas / Trade-offs:** mínimo de Go sobe para 1.23; binário pode crescer (teto de 15% no critério); ← → mudam de sentido por tela (modo no menu principal, aba na fila), mitigado pelo rodapé; dois códigos de saída novos; conteúdo do arsenal no binário exige licença explícita (D6 da spec) e um passo de sincronização a cada atualização do arsenal.
- **Ações de acompanhamento:** atualizar `D3` em `decisions.md` e a linha da stack em `brief`/`stack.md` na task 128-09; reavaliar charm.land v2 quando o projeto adotar Go 1.26; registrar `internal/catalogo` em `concepts.md` e `modules.md` na task 128-16.
- **D-11 Origem do catálogo (fusão com a antiga 129).** `init` e `update` perguntam a origem antes das escolhas: embutido (padrão), repositório de referência (URL ou pasta) ou nenhum. A referência é opcional e só ela usa rede: `internal/catalogo` roda `git` por `os/exec`, argumentos explícitos (`SEG-03`), clone raso com teto de tamanho, com as credenciais que a pessoa já tem; nenhuma é guardada (`SEG-04`). Estende a ADR-0025 (o clone passa a poder ser feito pelo Go quando a pessoa pede); `ARQ-04` segue cumprida (`git` já é pré-requisito do forge). Sem acesso: aviso "peça acesso" e continua com o embutido, código 0. Endereço privado só em `.forge/config/`.
