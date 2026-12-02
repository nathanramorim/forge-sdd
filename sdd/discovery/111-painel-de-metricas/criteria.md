# Critérios — Iniciativa 111 (painel de métricas e aprendizado)

Revisto em 02/12/2026 com o Reuse Check contra a main `ea564ce` (5.3.6-beta) e a divisão em `features/feat-111-01` a `feat-111-06`. O texto de 20/11 fica no histórico do git. Legenda: **HUMANO** (decisões do dono), **IA** (agentes), **AUTOMÁTICO** (código do forge, sem LLM).

## Restrições (Constitution)
- `ARQ-01`, `ARQ-02` (o módulo não importa `internal/` do core; regras do core copiadas e travadas por teste de paridade), `ARQ-04` (só stdlib no módulo), `ARQ-05` (`--dry-run` sem efeito), `ARQ-11`.
- `SEG-01` (fontes validadas na borda; linha ruim contada), `SEG-02` (gravação segura só em `.forge/modulos/metricas/`), `SEG-04`, `SEG-05` (só contadores e IDs de regra, sem conteúdo nem segredo), `SEG-08` (texto de fonte saneado).
- `DUP-01` (dono do esquema `forge-metricas/1`: o módulo; lição e reincidência: o core, `internal/licoes` e `internal/skills`), `DUP-02`, `DUP-04`, `DUP-06`.
- `FLX-01`, `FLX-08` (achado é dado, não instrução), `GOV-01` e `GOV-03` (lição e skill só com aprovação do dono, pelo core).
- `TST-01`, `TST-02`, `TST-03`, `TST-04` (sem rede), `COD-03`, `COD-05`, `UXI-04` (acessibilidade básica).
- O core não muda por causa da 111: teto da Constituição em **10.240** bytes (ADR-0032), sem campo novo.

## Modelo do módulo
**Completo** (`ARQ-11`): módulo externo da 109 em repositório privado próprio (`forge-sdd-metricas`): leitores versionados (fila nos dois layouts, pareceres, sessões, lições, depreciados), agregação, gerador da pasta estática e painel HTML com 5 abas. Só lê arquivos públicos do core e só escreve em `.forge/modulos/metricas/`. **Nenhuma feature toca o core**: a v1 do contrato não tem canal de volta, e o painel não grava lição nem aprova skill.

## Decisões do projeto aplicadas
- **Gate 1 da 111 (20/11):** nome `forge metricas`; leitura de arquivos do core na v0; onda 1 com Visão geral e Erros e retornos; repositório privado.
- **Revisão de 02/12 (pede confirmação do dono):** a decisão 3 ("o módulo propõe, o core grava") é superada pelo core da 5.3.4, que grava a lição e propõe a skill; "voltas" (nova-feature, novo-fix) são inferidas no módulo, com rótulo "inferido", sem evento novo no core.
- **Discovery 109:** contrato v1, RN-1 byte a byte, RN-7 sem canal de volta.
- **ADR-0011:** "painel" é o painel do terminal; o comando é `metricas`.
- **ADR-0012:** o parecer gravado pelo Go é a fonte. **ADR-0017/0018:** fonte é dado não confiável; gravação segura.
- **ADR-0019:** a Edição Missões não fornece tokens de design; vale `docs/index.html:13-36`.
- **ADR-0021:** catálogo de depreciados.
- **Discovery 110:** fronteira estimar x medir; `tool` e `sessao.registrada` são da 110 (K-01, K-02).
- **Memória do dono:** todo handoff é menu.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Regra de concluída | `internal/queue/mesclada.go:22`, `internal/pipeline/classificar.go` (#376) | entregue | reusar a regra (cópia com paridade) | Go proíbe importar `internal/` de outro repositório |
| Estado por feature | `state/<sid>.json` (#169) | entregue | reusar (ler já na feat-111-01) | o esquema já está definido |
| Assinatura do achado | `internal/licoes/assinatura.go:20,72` (#354) | entregue | reusar a regra de contagem | um critério só de reincidência (`DUP-01`) |
| Lição e reincidência | `internal/licoes/licoes.go:68`, `internal/skills/reincidencias.go:64` (#354, #358) | entregue | reusar (só mostrar e medir efeito) | o core já grava e propõe; duplicar criaria dois donos |
| Depreciados | `internal/deprecation/deprecation.go:29,117` (#129) | entregue | reusar (ler o CSV) | fonte única do uso |
| Sessões e bloco `spec` | `internal/monitor/session_record.go`, `spec_metrics.go` (#131) | entregue | reusar (ler) | mesmo esquema da 110 |
| `achados.csv` (105-08) | não existe | a 105 foi arquivada sem ele | não reusar | não há o que ler |
| Painel HTML e esquema `forge-metricas/1` | nada no core | — | criar no módulo | é o produto do módulo |
| Teste de HTML | `internal/scaffold/pipeline_scaffold_test.go` | leitura estática em Go | reusar o padrão | sem ferramenta nova |

## Dependências novas
Nenhuma no core. O módulo usa só a stdlib (`ARQ-04`); `SEG-07` não se aplica.

## Divisão (features)
| Feature | Entrega | Depende de |
|---|---|---|
| feat-111-01 | bootstrap e Visão geral no navegador | o dono criar o repositório |
| feat-111-02 | Erros e retornos por regra e assinatura | 111-01 |
| feat-111-03 | Tokens com mediana, faixa e `n` | 111-01 |
| feat-111-04 | Lições e efeito antes/depois | 111-02 |
| feat-111-05 | `forge metricas` pelo forge (manifesto, `doctor`, `resumo`) | 111-01, feat-109-03, feat-109-04 |
| feat-111-06 | Depreciados e economia estimada | 111-01 |
As tasks antigas 111-13, 111-14, 111-15, o menu de aprovação da 111-16, a 111-C2 e a 111-C3 caíram (ver `plan.md`, revisão de 02/12/2026).

## Diagramas
`diagramas/forge-111-fontes-ao-painel.png`, `diagramas/forge-111-laco-de-aprendizado.png` e `diagramas/forge-111-wireframe.png`.

## Critérios de Aceitação Executáveis
Dois grupos. **A** confere esta pasta e o core neste repositório, agora. **B** são os testes do módulo, que rodam na raiz de `forge-sdd-metricas` (nomes das features; ficam como comentário aqui porque o repositório ainda não existe).

```bash
set -o pipefail
D=sdd/discovery/111-painel-de-metricas
# A: estrutura da pasta e divisão
test -s "$D/discovery.md"
test -s "$D/plan.md"
test -s "$D/status.md"
test "$(wc -c < "$D/status.md")" -le 1024
for n in 01 02 03 04 05 06; do test -n "$(ls "$D"/features/feat-111-"$n"-*.md 2>/dev/null)"; done
grep -F '**Depende de:**' "$D"/features/feat-111-0*.md
grep -F 'Revisão de 02/12/2026' "$D/plan.md"
test -s "$D/diagramas/forge-111-fontes-ao-painel.png"
test -s "$D/diagramas/forge-111-laco-de-aprendizado.png"
test -s "$D/diagramas/forge-111-wireframe.png"
# A: o core não muda por causa da 111
test "$(wc -c < sdd/memory/constitution.md)" -le 10240
go test ./internal/licoes/... ./internal/skills/... -count=1
# A: nenhuma assinatura pessoal nos diagramas
if grep -liE 'linkedin|nathan' "$D"/diagramas/*.svg "$D"/diagramas/*.json 2>/dev/null; then exit 1; fi
# B (na raiz de forge-sdd-metricas):
# go test ./... -run 'TestFilaClassificaComORegraDoCore|TestLeQueueJsonEStateSid|TestGerarEhIdempotente|TestHTMLTemLandmarksECaption'
# go test ./... -run 'TestRetornosPorRegraAgrupa|TestAssinaturaContaComoOCore|TestPaginacaoParidadeComVetores'
# go test ./... -run 'TestTokensMedianaFaixaEN|TestLicoesLidasPorRegra|TestEfeitoAntesEDepoisComN|TestManifestoCumpreContratoV1'
# B negativos: TestLinhaRuimEContadaNaoDescartada, TestSemURLExternaNoPainel, TestAchadoComHTMLESaneado,
#   TestSessaoSemTokenNaoContaComoZero, TestPainelNaoEscreveLicaoNemSkill, TestContratoDesconhecidoSaiComCodigo3, TestCelulaComFormulaViraTexto
# negativo: o portão rejeita critério sem teste negativo e com grep -c, e os testes existem de fato
go test ./internal/gate/... -list 'TestCriteriaVerifyExigeNegativo' | grep -F 'TestCriteriaVerifyExigeNegativo'
go test ./internal/gate/... -list 'TestCriteriaVerifyRejeitaGrepC' | grep -F 'TestCriteriaVerifyRejeitaGrepC'
go test ./internal/gate/... -run 'TestCriteriaVerifyExigeNegativo|TestCriteriaVerifyRejeitaGrepC' -count=1
```

## Fora do escopo
- Criar o repositório `forge-sdd-metricas` e decidir a licença (dono).
- Qualquer mudança no core: evento `volta.registrada` (inferido no módulo), campo `tool` e `sessao.registrada` (são da 110, K-01/K-02).
- Gravar lição, propor ou aprovar skill: já é do core (106-41); aprovar segue `forge skills approve`.
- Contar reincidência por conta própria (N = 3) e ler `achados.csv`: obsoletos.
- Previsão de custo e histórico estimado x real (110); sugerir mudança de skill automática; ler transcrições de conversa.
- Enviar qualquer dado para fora da máquina; CDN, fonte remota ou biblioteca de terceiros no painel.
