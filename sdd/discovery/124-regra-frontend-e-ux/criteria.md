# Critérios: 124 Regra de frontend e UX no template

## Modelo do módulo
**Enxuto** (`ARQ-11`): templates Markdown (Constituição e rule) mais um passo de acréscimo no `update`, que reusa o padrão da ADR-0028 sem estado novo.

## Decisões do projeto aplicadas
- **ADR-0031 (aceita):** IDs `UX` no template e acréscimo seguro nos projetos existentes.
- **ADR-0028:** padrão de acréscimo seguro na Constituição do usuário (nunca reescrever, idempotente, `writeFileSafe`).
- `GOV-04` (rule cita IDs), `SEG-02` (gravação segura), `ARQ-03` (template via `embed.FS`), `TST-02` (golden), `DUP-06` (texto dos IDs em um lugar só: o template).

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| rule de frontend ou UX | `internal/scaffold/templates/.agents/rules/` | só as 5 `sdd-*` de governança | **criar** `sdd-frontend-e-ux.md.tmpl` | nada cobre telas |
| IDs de UX | `constitution.md.tmpl`, seção `## IDs Canônicos` | `ARQ`, `SEG`, `DUP`, `COD/TST`, `FLX`, `GOV` | **criar** seção `UX` | nenhum ID cobre navegação, linguagem ou acessibilidade |
| entrega da rule no `update` | `internal/scaffold/regras.go` `regraGerenciada` | prefixo `sdd-` já é gerenciado | **reusar** | sem código novo para a rule |
| acréscimo na Constituição | `scaffold.AcrescentaCamposDeModo` (ADR-0028) | acrescenta linhas que faltam, idempotente | **copiar o padrão** | mesma garantia, alvo diferente (seção inteira) |
| README das rules | `README.md.tmpl` | lista das rules nativas | **acrescentar uma linha** | descoberta pela pessoa |

## Dependências novas
Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
| Rule | IDs |
|---|---|
| `sdd-arquitetura` | `ARQ-01`, `ARQ-03`, `ARQ-05`, `ARQ-11` |
| `sdd-seguranca` | `SEG-02`, `SEG-07` |
| `sdd-reuso-e-duplicacao` | `DUP-02`, `DUP-06`, `GOV-04` |
| `sdd-codigo-e-testes` | `COD-02`, `TST-01`, `TST-02`, `TST-03`, `TST-04`, `TST-05` |
| `sdd-fluxo-e-portao` | `FLX-01`, `FLX-05`, `GOV-01` |

## Diagramas
### Contexto
```mermaid
C4Context
Person(dono, "Pessoa do projeto", "roda init e update")
System(forge, "forge-sdd", "CLI Go que gera a estrutura SDD")
System_Ext(proj, "Projeto do usuário", "Constituição e rules")
Rel(dono, forge, "forge init / update")
Rel(forge, proj, "entrega a rule e a seção UX")
```
### Contêineres
```mermaid
C4Container
Container(cmd, "cmd/forge-sdd", "Go", "update e dry-run")
Container(scaf, "internal/scaffold", "Go", "renderiza e acrescenta")
Container(tmpl, "templates", "embed.FS", "Constituição e rule")
ContainerDb(const, "constitution.md", "arquivo do usuário", "recebe a seção UX")
Rel(cmd, scaf, "chama")
Rel(scaf, tmpl, "lê")
Rel(scaf, const, "acrescenta se faltar")
```
### Sequência do update
```mermaid
sequenceDiagram
participant P as Pessoa
participant U as update
participant S as scaffold
participant C as constitution.md
P->>U: forge update
U->>S: Run (grava a rule sdd-*)
U->>S: acrescentar seção UX
S->>C: ler
alt sem "## IDs Canônicos"
S-->>U: aviso em stderr, nada gravado
else seção UX já existe
S-->>U: nada a fazer
else falta a seção
S->>C: gravação atômica
end
```

## Texto aprovado dos IDs (Gate 1, G1 e G3)

### Frontend e UX (`UX`)
Vale quando o projeto tem interface (web, desktop ou mobile).
- **UX-01:** A navegação preserva o contexto: voltar leva à tela e ao estado de origem (aba, filtros, seleção, rolagem), e uma tela aberta a partir de outra sabe para onde voltar.
- **UX-02:** O texto da interface está no nível do público do produto; tela para leigo não usa termo técnico.
- **UX-03:** O frontend é modular e em camadas: uma casca (menu, rotas, tema) mais módulos de tela, que falam com o back-end só por contrato publicado; código que roda no cliente nunca acessa o banco diretamente.
- **UX-04:** Acessibilidade básica: elementos interativos nativos (botão, link, campo com rótulo), contraste de texto de pelo menos 4,5:1 (3:1 em texto grande) e área de toque de pelo menos 44 px em telas de toque (24 px no desktop).

## Como cumprir (resumo da rule `sdd-frontend-e-ux.md`)
- **UX-01:** guardar o estado da tela de origem no endereço (query ou rota) ou num store que sobrevive à troca de tela; abrir a tela filha por cima da origem (painel ou modal) quando for detalhe; o rótulo do Voltar diz para onde volta ("Voltar para Fluxos"); critério de aceite de toda tela com navegação inclui "voltar restaura o estado".
- **UX-02:** glossário curto do produto; revisar textos de tela no Portão B; mensagens de erro dizem o que houve e o que fazer.
- **UX-03:** pastas por módulo de tela; cliente de API gerado do contrato (por exemplo OpenAPI); nenhum import de driver de banco no código que roda no cliente.
- **UX-04:** nada de `onClick` em `div` ou `span`; `aria-label` em botão só de ícone; checar contraste ao escolher cores.

## Critérios de aceitação executáveis
```bash
# a Constituição do template tem a seção e os quatro IDs
grep -q '### Frontend e UX (`UX`)' internal/scaffold/templates/sdd/memory/constitution.md.tmpl
for id in UX-01 UX-02 UX-03 UX-04; do grep -q "\*\*$id:\*\*" internal/scaffold/templates/sdd/memory/constitution.md.tmpl; done

# a rule existe, é gerenciada (prefixo sdd-) e cita os IDs no frontmatter
test -f internal/scaffold/templates/.agents/rules/sdd-frontend-e-ux.md.tmpl
grep -q 'regras: \[UX-01, UX-02, UX-03, UX-04\]' internal/scaffold/templates/.agents/rules/sdd-frontend-e-ux.md.tmpl

# o README das rules lista a nova
grep -q 'sdd-frontend-e-ux.md' internal/scaffold/templates/.agents/rules/README.md.tmpl

# golden atualizado e esteira verde
test -f internal/scaffold/testdata/golden/.agents/rules/sdd-frontend-e-ux.md
go test ./...

# update num projeto 5.x acrescenta a seção uma vez só (teste Go novo)
go test ./internal/scaffold -run 'TestAcrescentaSecaoUX'

# negativo: Constituição sem "## IDs Canônicos" não é gravada e o update avisa
go test ./internal/scaffold -run 'TestAcrescentaSecaoUXSemIDsCanonicos'

# arquivo com CRLF recebe a seção sem duplicar
grep -q 'func TestAcrescentaSecaoUXCRLF' internal/scaffold/*_test.go
go test ./internal/scaffold -run 'TestAcrescentaSecaoUXCRLF'

# update --dry-run mostra a seção e não grava nada (ARQ-05)
grep -q 'func TestUpdateDryRunSecaoUX' cmd/forge-sdd/*_test.go
go test ./cmd/forge-sdd -run 'TestUpdateDryRunSecaoUX'
```
