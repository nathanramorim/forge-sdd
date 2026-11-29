# Critérios: 124 Regra de frontend e UX no template

## Modelo do módulo
**Enxuto** (`ARQ-11`): uma lista de prefixos e dois limites no `internal/gate`, templates Markdown (Constituição e rule) e um passo de acréscimo no `update`, que reusa o padrão da ADR-0028 sem estado novo.

## Decisões do projeto aplicadas
- **ADR-0031 (proposta):** IDs `UXI` no template, reconhecimento do prefixo e acréscimo seguro nos projetos existentes.
- **ADR-0032 (proposta):** novos limites de orçamento; supersede em parte a ADR-0003.
- **ADR-0003:** orçamento verificado pelo `P-24` e pelos testes do scaffold.
- **ADR-0028:** padrão de acréscimo seguro na Constituição do usuário (nunca reescrever, idempotente, `writeFileSafe`).
- `GOV-04` (rule cita IDs), `SEG-02` (gravação segura), `ARQ-03` (template via `embed.FS`), `TST-02` (golden), `DUP-06` (texto dos IDs só no template; lista de prefixos só em um ponto do código).

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| rule de frontend ou UX | `internal/scaffold/templates/.agents/rules/` | só as 5 `sdd-*` de governança | **criar** `sdd-frontend-e-ux.md.tmpl` | nada cobre telas |
| IDs de frontend | `constitution.md.tmpl`, seção `## IDs Canônicos da Constituição` | `ARQ`, `SEG`, `DUP`, `COD/TST`, `FLX`, `GOV` | **criar** seção `UXI` | nenhum ID cobre navegação, linguagem ou acessibilidade |
| listas fixas de prefixos | `internal/gate/gate.go` (`ruleIDRegex`) e `internal/gate/context.go` (`constitutionIDLine`) | as duas únicas listas no código Go de produção, sem `UXI` | **estender** com definição única em `gate` | `context`, `rules`, `brief`, `P-23` e o `dispatch` dependem delas (`DUP-04`, `DUP-06`) |
| leitura genérica de IDs | `internal/gate/brief.go`, `cmd/forge-sdd/lessons.go`, `scripts/licoes.py`, `scripts/validar_entrega.py` | casam qualquer prefixo de três letras | **reusar** | `UXI` entra sem mudar esses pontos |
| lista de IDs do repositório | `internal/gate/p24_budget_test.go` (`TestConstitutionDoRepositorioMantemTodosOsIDs`) | 46 IDs da Constituição deste repositório | **reusar** | a adoção aqui está fora do escopo (G6) |
| limite da Constituição | `internal/gate/gate.go` `MaxConstitutionSize` | 9.216 bytes | **estender** para 10.240 | ADR-0032 |
| limite de leitura de `/discovery` | `internal/scaffold/budget_test.go` `maxDiscoveryReadSet` | 22.528 bytes | **estender** para 24.576 | ADR-0032 |
| entrega da rule no `update` | `internal/scaffold/regras.go` `regraGerenciada` | prefixo `sdd-` já é gerenciado | **reusar** | sem código novo para a rule |
| acréscimo na Constituição | `scaffold.AcrescentaCamposDeModo` e `PlanoCamposDeModo` (ADR-0028) | acrescenta linhas que faltam, idempotente, mesma decisão no `--dry-run` | **estender** o padrão para a seção | mesma garantia, alvo diferente (seção inteira) |
| plano do `--dry-run` | `cmd/forge-sdd/update_plan.go` `printPlanoCompleto` | lista "Serão acrescentados na Constituição" | **estender** | a seção aparece na mesma lista (`ARQ-05`) |
| guarda contra teste inexistente | `internal/gate/criteria.go` (`P-25`) | exige `go test -list` para o teste negativo | **reusar** | os critérios aplicam a mesma guarda a todo teste novo |
| README das rules | `README.md.tmpl` | lista das rules nativas | **estender** com uma linha | descoberta pela pessoa |

## Dependências novas
Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
| Rule | IDs |
|---|---|
| `sdd-arquitetura` | `ARQ-01`, `ARQ-03`, `ARQ-05`, `ARQ-11` |
| `sdd-seguranca` | `SEG-02`, `SEG-07` |
| `sdd-reuso-e-duplicacao` | `DUP-02`, `DUP-04`, `DUP-06`, `GOV-04` |
| `sdd-codigo-e-testes` | `COD-02`, `TST-01`, `TST-02`, `TST-03`, `TST-04`, `TST-05` |
| `sdd-fluxo-e-portao` | `FLX-01`, `FLX-05`, `GOV-01` |

## Diagramas
### Contexto
```mermaid
C4Context
Person(dono, "Pessoa do projeto", "roda init e update")
System(forge, "forge-sdd", "CLI Go que gera a estrutura SDD")
System_Ext(proj, "Projeto do usuário", "Constituição e rules")
Rel(dono, forge, "forge init / update / context / rules")
Rel(forge, proj, "entrega a rule e a seção UXI")
```
### Contêineres
```mermaid
C4Container
Container(cmd, "cmd/forge-sdd", "Go", "update, dry-run, context, rules")
Container(gate, "internal/gate", "Go", "prefixos de ID e orçamento")
Container(scaf, "internal/scaffold", "Go", "renderiza e acrescenta")
Container(tmpl, "templates", "embed.FS", "Constituição e rule")
ContainerDb(const, "constitution.md", "arquivo do usuário", "recebe a seção UXI")
Rel(cmd, scaf, "chama")
Rel(cmd, gate, "chama")
Rel(scaf, tmpl, "lê")
Rel(scaf, const, "acrescenta se faltar")
Rel(gate, const, "lê os IDs")
```
### Sequência do update
```mermaid
sequenceDiagram
participant P as Pessoa
participant U as update
participant S as scaffold
participant C as constitution.md
P->>U: forge update --upgrade
U->>S: Run (grava a rule sdd-*)
U->>S: acrescentar seção UXI
S->>C: ler
alt seção "### Frontend e UX" já existe
S-->>U: nada a fazer
else sem "## IDs Canônicos"
S-->>U: aviso em stderr, nada gravado
else falta a seção
S->>C: gravação atômica
end
```

## Texto dos IDs (aguarda revalidação do Gate 1)

O texto vai para o template como está abaixo, sob o título ``### Frontend e UX (`UXI`)``.

### Frontend e UX (`UXI`)
Vale quando o projeto tem interface (web, desktop ou mobile).
- **UXI-01:** A navegação preserva o contexto: voltar leva à tela e ao estado de origem (aba, filtros, seleção, rolagem), e uma tela aberta a partir de outra sabe para onde voltar.
- **UXI-02:** O texto da interface está no nível do público do produto; tela para leigo não usa termo técnico.
- **UXI-03:** O frontend é modular e em camadas: uma casca (menu, rotas, tema) mais módulos de tela, que falam com o back-end só por contrato publicado; código que roda no cliente nunca acessa o banco diretamente (a leitura no lado servidor é permitida).
- **UXI-04:** Acessibilidade básica: elementos interativos nativos (botão, link, campo com rótulo), contraste de texto de pelo menos 4,5:1 (3:1 em texto grande) e área de toque de pelo menos 44 px em telas de toque (24 px no desktop).

## Como cumprir (resumo da rule `sdd-frontend-e-ux.md`)
- **UXI-01:** guardar o estado da tela de origem no endereço (query ou rota) ou num store que sobrevive à troca de tela; abrir a tela filha por cima da origem (painel ou modal) quando for detalhe; o rótulo do Voltar diz para onde volta ("Voltar para Fluxos"); critério de aceite de toda tela com navegação inclui "voltar restaura o estado".
- **UXI-02:** glossário curto do produto; revisar textos de tela no Portão B; mensagens de erro dizem o que houve e o que fazer.
- **UXI-03:** pastas por módulo de tela; cliente de API gerado do contrato (por exemplo OpenAPI); nenhum import de driver de banco no código que roda no cliente; leitura no lado servidor (por exemplo Next.js, Rails, Django, Laravel) é permitida.
- **UXI-04:** nada de `onClick` em `div` ou `span`; `aria-label` em botão só de ícone; checar contraste ao escolher cores.

## Critérios de Aceitação Executáveis
```bash
set -o pipefail

# orçamento (ADR-0032): limites novos, projeto gerado e este repositório dentro deles
grep -Eq 'MaxConstitutionSize += +10240' internal/gate/gate.go
grep -Eq 'maxDiscoveryReadSet += +24 \* 1024' internal/scaffold/budget_test.go
go test ./internal/scaffold -list '^TestContextBudget_ConjuntoDeLeituraPorComando$' | grep -x TestContextBudget_ConjuntoDeLeituraPorComando >/dev/null
go test ./internal/scaffold -list '^TestContextBudget_ConstitutionDoScaffoldDentroDoLimite$' | grep -x TestContextBudget_ConstitutionDoScaffoldDentroDoLimite >/dev/null
go test ./internal/scaffold -run '^TestContextBudget_' -count=1
go test ./internal/gate -run '^TestCheckP24_|^TestConstitutionDoRepositorio' -count=1

# prefixo UXI: a lista de prefixos aparece uma única vez no código de produção (DUP-06)
test "$(grep -rhoE 'ARQ\|SEG\|DUP\|COD\|TST\|FLX\|GOV\|UXI' --include='*.go' --exclude='*_test.go' internal cmd | wc -l)" -eq 1

# prefixo UXI: context, P-23, rules e lessons (testes novos, guardados por go test -list)
go test ./internal/gate -list '^TestPrefixoUXINoContexto$' | grep -x TestPrefixoUXINoContexto >/dev/null
go test ./internal/gate -run '^TestPrefixoUXINoContexto$' -count=1
go test ./internal/gate -list '^TestCheckP23CopiaLiteralUXI$' | grep -x TestCheckP23CopiaLiteralUXI >/dev/null
go test ./internal/gate -run '^TestCheckP23CopiaLiteralUXI$' -count=1
go test ./cmd/forge-sdd -list '^TestRulesCmdListaUXI$' | grep -x TestRulesCmdListaUXI >/dev/null
go test ./cmd/forge-sdd -run '^TestRulesCmdListaUXI$' -count=1
go test ./cmd/forge-sdd -list '^TestAppendRuleLessonUXI$' | grep -x TestAppendRuleLessonUXI >/dev/null
go test ./cmd/forge-sdd -run '^TestAppendRuleLessonUXI$' -count=1

# a Constituição do template tem a seção, os quatro IDs e a leitura no servidor
grep -qF '### Frontend e UX (`UXI`)' internal/scaffold/templates/sdd/memory/constitution.md.tmpl
for id in UXI-01 UXI-02 UXI-03 UXI-04; do grep -qF "**$id:**" internal/scaffold/templates/sdd/memory/constitution.md.tmpl; done
grep -qF 'a leitura no lado servidor é permitida' internal/scaffold/templates/sdd/memory/constitution.md.tmpl

# a rule existe, é gerenciada (prefixo sdd-), cita os IDs no frontmatter e está no README
test -f internal/scaffold/templates/.agents/rules/sdd-frontend-e-ux.md.tmpl
grep -qF 'regras: [UXI-01, UXI-02, UXI-03, UXI-04]' internal/scaffold/templates/.agents/rules/sdd-frontend-e-ux.md.tmpl
grep -qF 'sdd-frontend-e-ux.md' internal/scaffold/templates/.agents/rules/README.md.tmpl

# golden atualizado, sem o .gitattributes que o -update deixa para trás
test -f internal/scaffold/testdata/golden/.agents/rules/sdd-frontend-e-ux.md
test ! -e internal/scaffold/testdata/golden/.gitattributes

# update num projeto 5.x acrescenta a seção uma vez só
go test ./internal/scaffold -list '^TestAcrescentaSecaoUX$' | grep -x TestAcrescentaSecaoUX >/dev/null
go test ./internal/scaffold -run '^TestAcrescentaSecaoUX$' -count=1

# segunda execução não grava (RN-05)
go test ./internal/scaffold -list '^TestAcrescentaSecaoUXSegundaExecucaoNaoGrava$' | grep -x TestAcrescentaSecaoUXSegundaExecucaoNaoGrava >/dev/null
go test ./internal/scaffold -run '^TestAcrescentaSecaoUXSegundaExecucaoNaoGrava$' -count=1

# arquivo com CRLF recebe a seção sem duplicar
go test ./internal/scaffold -list '^TestAcrescentaSecaoUXCRLF$' | grep -x TestAcrescentaSecaoUXCRLF >/dev/null
go test ./internal/scaffold -run '^TestAcrescentaSecaoUXCRLF$' -count=1

# update --dry-run mostra a seção e não grava nada (ARQ-05)
go test ./cmd/forge-sdd -list '^TestUpdateDryRunSecaoUX$' | grep -x TestUpdateDryRunSecaoUX >/dev/null
go test ./cmd/forge-sdd -run '^TestUpdateDryRunSecaoUX$' -count=1

# negativo: ID UXI inexistente é recusado; Constituição sem "## IDs Canônicos" não é gravada e o update avisa
go test ./internal/gate -list '^TestPrefixoUXIDesconhecidoRecusado$' | grep -x TestPrefixoUXIDesconhecidoRecusado >/dev/null
go test ./internal/gate -run '^TestPrefixoUXIDesconhecidoRecusado$' -count=1
go test ./internal/scaffold -list '^TestAcrescentaSecaoUXSemIDsCanonicos$' | grep -x TestAcrescentaSecaoUXSemIDsCanonicos >/dev/null
go test ./internal/scaffold -run '^TestAcrescentaSecaoUXSemIDsCanonicos$' -count=1
! grep -rqE 'UX-0[1-4]' internal cmd || exit 1

# esteira verde
go vet ./...
go test ./...
```
