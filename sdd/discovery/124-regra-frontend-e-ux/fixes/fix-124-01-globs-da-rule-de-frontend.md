# fix-124-01 — `globs` da rule de frontend erram `.ts`/`.js` e pegam back-end em `.kt`/`.swift`

**Branch deste ajuste:** `fix/124-01-globs-da-rule-de-frontend`; **da correção:** uma branch própria, a partir da principal
**Origem:** iniciativa 124, feat-124-03 (pendência no `status.md`)
**Tamanho:** `S`
**Status:** `spec` aprovada pelo dono em 30/11/2026 (D1 a D3 = sim; D4 não se aplica); entra na 5.3.1-beta. Critérios reforçados depois, por parecer do Reviewer, sem mudar os `globs`

## Pré-condição

A correção entra **antes da primeira release que levar a rule**. Em 29/11/2026, `git tag --contains a6a407c` (#313) volta vazio e a última release é a `v5.3.0-beta`, sem a rule. Se alguma tag já contiver o `a6a407c` quando a correção começar, o Builder para e reporta: passa a valer a D4.

## Sintoma

- `src/components/Botao.ts` e `src/pages/home.js` não casam: não há glob para `.ts` nem `.js`.
- `UsuarioController.kt`, `UsuarioRepository.kt`, `UsuarioController.swift` e `Package.swift` casam, mesmo sendo back-end ou manifesto.

## Feature Correlacionada

- **Arquivo de origem:** `internal/scaffold/templates/.agents/rules/sdd-frontend-e-ux.md.tmpl`, linha `globs` (`../features/feat-124-03-secao-e-rule-no-template.md`).
- **Causa-raiz:** a lista foi montada só por extensão (`**/*.<ext>`). Em `.ts`, `.js`, `.kt` e `.swift` a extensão não separa tela de servidor. A spec da 124 não definia os `globs` nem critério para eles.
- **Evidência:** a linha atual tem `**/*.html`, `css`, `scss`, `jsx`, `tsx`, `vue`, `svelte`, `erb`, `cshtml`, `swift`, `kt`, `dart` e `xaml`.

## Como o código lê `globs`

- **Nenhum código Go ou script do forge lê `globs`.** `parseRuleFrontmatterRegras` (`internal/gate/gate.go`) lê só `regras:`; `forge brief` lê também `description`; `forge context` e o `dispatch` escolhem a rule por ID citado ou nome de arquivo na spec (`internal/gate/context.go`). `globs` aparece em Go só em dados de teste.
- Quem usa é o agente, que lê o frontmatter (`sdd-planejamento`, README das rules, Constituição). É indicação de escopo, sem sintaxe definida pelo projeto.
- Logo, o fix não muda `forge context`, `gate` nem `dispatch`.

## Comportamento esperado

Convenção da lista: `**/` vale zero ou mais pastas, `*` não atravessa `/`, maiúsculas contam e padrão sem `**/` parte da raiz. Sem chaves `{a,b}` e sem exclusão (`!`), porque o suporte dos agentes não é garantido.

Ambíguo só entra por **pasta ou nome de arquivo** típico de tela. A linha `globs` passa a ter exatamente estes padrões (numa linha só):

| Grupo | Padrões |
|---|---|
| mantidos, só por extensão | `**/*.html`, `**/*.css`, `**/*.scss`, `**/*.jsx`, `**/*.tsx`, `**/*.vue`, `**/*.svelte`, `**/*.erb`, `**/*.cshtml`, `**/*.dart`, `**/*.xaml` |
| Angular e Ionic | `**/*.component.ts` |
| pastas de tela, `.ts` e `.js` | `**/components/**/*.ts`, `**/components/**/*.js`, `**/pages/**/*.ts`, `**/pages/**/*.js`, `**/views/**/*.ts`, `**/views/**/*.js`, `**/screens/**/*.ts`, `**/screens/**/*.js`, `**/ui/**/*.ts`, `**/ui/**/*.js` |
| pastas de frontend, `.ts` e `.js` | `**/frontend/**/*.ts`, `**/frontend/**/*.js`, `**/app/javascript/**/*.ts`, `**/app/javascript/**/*.js` |
| só na raiz (e `apps/web`) | `web/**/*.ts`, `web/**/*.js`, `apps/web/**/*.ts`, `apps/web/**/*.js`, `client/**/*.ts`, `client/**/*.js` |
| Kotlin | `**/ui/**/*.kt`, `**/MainActivity.kt`, `**/*Fragment.kt`, `**/*Screen.kt` |
| Swift | `**/UI/**/*.swift`, `**/Views/**/*.swift`, `**/Screens/**/*.swift`, `**/*View.swift`, `**/*ViewController.swift`, `**/*Screen.swift` |

`web` e `client` partem da raiz porque `.../web/` e `.../client/` no meio do caminho costumam ser servidor.

Só a linha `globs` muda: `description`, `regras` e corpo ficam iguais.

### Passam a casar

`src/components/Botao.ts`, `src/pages/home.js`, `web/src/api.ts`, `apps/web/src/lib/formatar.ts`, `frontend/src/store.ts`, `client/main.js`, `src/app/login/login.component.ts`, `app/javascript/controllers/menu_controller.js`.

### Continuam casando

`src/App.tsx`, `app/src/main/java/com/ex/ui/Tema.kt`, `app/src/main/java/com/ex/MainActivity.kt`, `app/src/main/java/com/ex/PerfilScreen.kt`, `Loja/PerfilView.swift`, `Loja/LoginViewController.swift`, `Sources/App/Views/Lista.swift`.

### Deixam de casar (o objetivo)

`src/main/kotlin/com/ex/web/UsuarioController.kt`, `src/main/kotlin/com/ex/UsuarioRepository.kt`, `Sources/App/Controllers/UsuarioController.swift`, `Package.swift`.

### Seguem sem casar

`src/server.ts`, `src/users/users.service.ts`, `scripts/build.js`, `src/http/client/pagamentos.ts`, `build.gradle.kts`.

### Limites aceitos

- **Telas que deixam de casar:** `LoginActivity.kt` fora de `ui/` (`**/*Activity.kt` pegaria *activities* de orquestradores de workflow no servidor), `PerfilViewModel.kt` fora de `ui/`, `LojaApp.swift` e outro `.kt`/`.swift` fora da convenção.
- **Frontend que segue sem casar:** `.ts`/`.js` fora das pastas, como `src/lib/formatar.ts`, `src/App.ts` ou um `.service.ts` do Angular.
- **Falsos positivos:** `pages/api/usuarios.ts` (servidor no Next.js), `tests/pages/login.ts` (teste) e `server/views/relatorio.js` (`**/views/**/*.js`, e a de `.ts`, pegam *views* de servidor, como as de um MVC em Node). O texto da rule já permite leitura no servidor.
- Quem tem outra estrutura ajusta os `globs`; a rule passa a ser tratada como editada (ver abaixo).

## Efeito no `forge update`

A rule é gerenciada pelo prefixo `sdd-`; só os caminhos com versão nova (`--upgrade`, `--version` ou escolha interativa) a regravam. `arquivoDoForge` reconhece o template atual e o da 5.0, ignorando CRLF; a rule de frontend não existe na 5.0.

| Situação no projeto | Resultado |
|---|---|
| sem a rule (todo projeto de release publicada) | criada já com os `globs` novos |
| rule igual ao template novo | nada muda |
| rule igual ao template antigo (só build da `main` posterior ao #313) | **tratada como editada:** mantida, com aviso e `sdd-frontend-e-ux.novo.md` |
| rule editada pela pessoa | mantida byte a byte, com aviso e `.novo.md`; a pessoa copia a linha |

- `--dry-run` lista a rule preservada como `mantido`, sem gravar.
- No terceiro caso o aviso diz "você o editou" sem ser verdade. Remédio: apagar a rule e rodar o `update` de novo. O `.novo.md` também é `.md` com `regras:`, então `brief` e `context` o listam até ser apagado (comportamento atual das rules gerenciadas).
- Neste repositório a rule não é adotada (G6): nada em `.agents/rules/` muda.

## Convivência com o fix-118-05

A spec do fix-118-05 (PR #324, `83c792c`) declara que **esta correção entra antes**. Aqui não se registra sha256: o `4072595f` fica fora da tabela de textos publicados (D3) e o fix-118-05, mesclado depois, registra o do template novo e apaga a dispensa do teste dele. A tabela acima não muda.

## Alternativas

| Opção | A favor | Contra | Veredito |
|---|---|---|---|
| A. pasta e nome (esta spec) | sem código; corta o grosso do back-end | lista longa; depende de convenção | **recomendada** |
| B. somar `**/*.ts` e `**/*.js` e manter `kt`/`swift` | pega todo o frontend | todo servidor Node casa; não corrige `kt`/`swift` | rejeitada |
| C. tirar `ts`, `js`, `kt`, `swift` | zero falso positivo nelas | Android e iOS nativos ficam sem a rule | rejeitada |
| D. `globs: ["**/*"]` e decidir pela descrição | nada a manter | carrega em projeto sem interface | rejeitada |
| E. avaliador de `globs` em Go, com exclusões | comportamento definido | não há consumidor; escopo de feature | rejeitada |
| F. gerar `globs` conforme a stack no `init` | mais preciso | stack é texto livre, falha em monorepo e complica o `update` | rejeitada |

## Modelo do módulo

**Enxuto** (`ARQ-11`): uma linha de template, o golden e um arquivo de teste.

## Arquivos que toca

- `internal/scaffold/templates/.agents/rules/sdd-frontend-e-ux.md.tmpl` (linha `globs`).
- `internal/scaffold/testdata/golden/.agents/rules/sdd-frontend-e-ux.md` (`TST-02`).
- Arquivo de teste novo em `internal/scaffold`, que lê a linha `globs` do template embutido. `TestGlobsDaRuleDeFrontendConjuntoExato` compara com o conjunto exato dos 42 padrões de `Comportamento esperado`, escritos no teste: reprova padrão a menos, a mais, trocado ou repetido. `TestGlobsDaRuleDeFrontend` e `TestGlobsDaRuleDeFrontendNaoPegaBackend` aplicam a convenção acima a duas tabelas de caminhos; o conversor de padrão fica só no teste (`path.Match` não entende `**`).

## Decisões do projeto aplicadas

- ADR-0031: rule gerenciada pelo prefixo `sdd-`, preservada quando difere; a ADR não fixa `globs`, então não há ADR nova.
- ADR-0032: nenhum limite muda.
- `ARQ-03` (template via `embed.FS`), `GOV-04` (a rule segue citando os IDs), `DUP-06` (em produção a lista fica só no template; as do teste e dos critérios são o valor esperado, como o golden), `TST-02` (golden no mesmo PR).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| leitura de `globs` | `internal/gate`, `internal/scaffold`, `scripts/` | nenhuma | **criar** só no teste | sem consumidor em produção |
| entrega no `update` | `internal/scaffold/regras.go` | `regraGerenciada`, `arquivoDoForge` | **reusar** | sem código novo |
| preservação de rule editada | `regras_test.go` | `TestRuleEditadaFicaIntocadaEGeraNovo`, `TestRegrasComCRLFNaoViramEditadas` | **reusar** | garantia já coberta |
| golden | `golden_test.go` | `TestGoldenInit` | **estender** o golden | `TST-02` |

Ao rodar `-update` no golden, apagar `internal/scaffold/testdata/golden/.gitattributes`.

## Dependências novas

Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

Rules `sdd-arquitetura.md`, `sdd-codigo-e-testes.md`, `sdd-reuso-e-duplicacao.md`, `sdd-seguranca.md`.
IDs: `ARQ-03`, `ARQ-11`, `DUP-02`, `DUP-06`, `GOV-04`, `SEG-07`, `TST-02`, `TST-03`, `TST-04`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
r=internal/scaffold/templates/.agents/rules/sdd-frontend-e-ux.md.tmpl
g=internal/scaffold/testdata/golden/.agents/rules/sdd-frontend-e-ux.md

go test ./internal/scaffold -list '^TestGlobsDaRuleDeFrontend$' | grep -x TestGlobsDaRuleDeFrontend >/dev/null
go test ./internal/scaffold -run '^TestGlobsDaRuleDeFrontend$' -count=1

# negativo: caminho de back-end não casa e os padrões só por extensão ambígua saem
go test ./internal/scaffold -list '^TestGlobsDaRuleDeFrontendNaoPegaBackend$' | grep -x TestGlobsDaRuleDeFrontendNaoPegaBackend >/dev/null
go test ./internal/scaffold -run '^TestGlobsDaRuleDeFrontendNaoPegaBackend$' -count=1
for e in ts js kt swift; do ! grep -qF "\"**/*.$e\"" "$r" || exit 1; done

# negativo: só o conjunto exato dos 42 padrões passa (nenhum a menos, a mais, trocado ou repetido)
go test ./internal/scaffold -list '^TestGlobsDaRuleDeFrontendConjuntoExato$' | grep -x TestGlobsDaRuleDeFrontendConjuntoExato >/dev/null
go test ./internal/scaffold -run '^TestGlobsDaRuleDeFrontendConjuntoExato$' -count=1
esperado=$(printf '"%s"\n' \
  '**/*.html' \
  '**/*.css' \
  '**/*.scss' \
  '**/*.jsx' \
  '**/*.tsx' \
  '**/*.vue' \
  '**/*.svelte' \
  '**/*.erb' \
  '**/*.cshtml' \
  '**/*.dart' \
  '**/*.xaml' \
  '**/*.component.ts' \
  '**/components/**/*.ts' \
  '**/components/**/*.js' \
  '**/pages/**/*.ts' \
  '**/pages/**/*.js' \
  '**/views/**/*.ts' \
  '**/views/**/*.js' \
  '**/screens/**/*.ts' \
  '**/screens/**/*.js' \
  '**/ui/**/*.ts' \
  '**/ui/**/*.js' \
  '**/frontend/**/*.ts' \
  '**/frontend/**/*.js' \
  '**/app/javascript/**/*.ts' \
  '**/app/javascript/**/*.js' \
  'web/**/*.ts' \
  'web/**/*.js' \
  'apps/web/**/*.ts' \
  'apps/web/**/*.js' \
  'client/**/*.ts' \
  'client/**/*.js' \
  '**/ui/**/*.kt' \
  '**/MainActivity.kt' \
  '**/*Fragment.kt' \
  '**/*Screen.kt' \
  '**/UI/**/*.swift' \
  '**/Views/**/*.swift' \
  '**/Screens/**/*.swift' \
  '**/*View.swift' \
  '**/*ViewController.swift' \
  '**/*Screen.swift' | LC_ALL=C sort)
[ "$(grep -o '^globs: \[.*\]$' "$r" | wc -l)" -eq 1 ]
achado=$(grep '^globs:' "$r" | sed 's/^globs: \[//; s/\]$//' | tr ',' '\n' | sed 's/^ *//' | LC_ALL=C sort)
[ "$achado" = "$esperado" ]

# negativo: description, regras e corpo da rule não mudam (sha256 do template com o valor de globs apagado)
resto=$(sed 's/^globs:.*/globs:/' "$r" | shasum -a 256 | cut -d' ' -f1)
[ "$resto" = 68d43c4e233f7fd4f009119b54d005637cdadf0aa5da46bf301f0732d4740108 ]

# golden e garantias de entrega
cmp "$r" "$g"
test ! -e internal/scaffold/testdata/golden/.gitattributes
go test ./internal/scaffold -run '^(TestGoldenInit|TestRuleEditadaFicaIntocadaEGeraNovo|TestRegrasComCRLFNaoViramEditadas)$' -count=1

go vet ./...
go test ./... -count=1
```

Cobertura esperada: `TestGlobsDaRuleDeFrontend` cobre todos os caminhos de `Passam a casar` e `Continuam casando`; `TestGlobsDaRuleDeFrontendNaoPegaBackend`, os de `Deixam de casar` e `Seguem sem casar`; `TestGlobsDaRuleDeFrontendConjuntoExato`, os 42 padrões. O sha256 é o do template da `main` em 30/11/2026 (`a6df0d8`): se outra mudança aprovada alterar o resto da rule antes, a spec é atualizada.

## Decisões do dono

Respondidas em 30/11/2026. D4 não se aplica: nenhuma tag leva a rule.

| # | Pergunta | Recomendação | Decisão |
|---|---|---|---|
| D1 | Adotar a opção A? | sim | **sim** |
| D2 | Aceitar as perdas e os falsos positivos de `Limites aceitos`, em vez de `**/*Activity.kt` ou `**/*App.swift`? | sim | **sim** |
| D3 | Entrar antes da próxima release, sem reconhecer o template antigo por hash? | sim | **sim** |
| D4 | Só se a rule sair numa release antes: o `update` reconhece o template antigo por sha256, como na 5.0? | sim, ajustando esta spec antes do código | **não se aplica** |

## Fora do escopo

- `.astro`, `.razor`, layouts XML do Android, `.storyboard`, `.mjs`, `.cjs`, `.less`, `.sass` e afins.
- Rever `.erb` e `.dart`, que também aparecem fora de telas.
- Avaliar `globs` no `forge`; mudar texto, IDs ou entrega da rule.
- Réplica na linha 6.0 (leva a lista nova junto com a rule); release.
