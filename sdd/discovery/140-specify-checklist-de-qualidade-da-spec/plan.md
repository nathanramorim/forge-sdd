# Plano: 140 spec só segue sem dúvida aberta e com qualidade conferida

Fatias verticais, menor impacto primeiro. Até 7 tasks por onda. Os arquivos de feature nascem no split, depois da Aprovação da spec. Cada onda deixa a `main` utilizável.

## Fatias e validação
| Onda | Task | O que o dono ganha | Tamanho | Depende de | Rules e IDs | Validação |
|---|---|---|---|---|---|---|
| 1 | 140-01 check de spec pronta no portão | a spec não chega à aprovação com dúvida aberta | S | — | `FLX-01`, `TST-03` | `TestP31SpecComDuvidaAbertaReprova`, `TestP31SecaoObrigatoriaVaziaReprova`, `TestP31SpecLimpaPassa` |
| 1 | 140-02 marca de dúvida no modelo da spec | quem escreve sabe onde e quantas dúvidas pode deixar | S | — | `DUP-10`, `TST-02` | `TestTemplateSpecTemMarcaDeDuvida` |

Paralelo: 01 e 02 juntas (arquivos disjuntos).

Como reverter: cada fatia é um PR próprio; reverter o PR volta o comando ao comportamento de hoje.

## Notas por task
- **140-01:** seguir o formato dos checks `P-xx` em `internal/gate/gate.go`; ignorar blocos e trechos de código entre crases (esta própria discovery cita a marca); mensagem com arquivo, linha e a seção.
- **140-02:** texto na skill e no template; golden atualizado no mesmo PR.

## Ordem na série 140 a 148
Sugestão: 140, 141 e 143 primeiro (pequenas, quase só texto); depois 145 e 146 (a 146 depende da 145); depois 144 e 147; por último 142 e 148 (a 148 pede ADR).
