# Critérios — Iniciativa 109 (módulos externos do forge-sdd)

Revisto em 02/12/2026 com o Reuse Check contra a main `ea564ce` (5.3.6-beta) e a divisão em `features/feat-109-01` a `feat-109-05`. O texto de 20/11 fica no histórico do git. Legenda dos diagramas: **HUMANO** (decisões e aprovações do dono), **IA** (agentes) e **AUTOMÁTICO** (código do forge, sem LLM).

## Restrições (Constitution)
- `ARQ-01`, `ARQ-02` (a lógica fica em `internal/modulo`; `cmd/` só adapta flags; `queue` e `pipeline` chamam a emissão por função injetada e não importam o módulo), `ARQ-04` (só stdlib: `crypto/sha256`, `os/exec`, `encoding/json`, `net/http`), `ARQ-05` (`forge modulo instalar --dry-run` sem efeito), `ARQ-06` (`modulo` entra na lista pela feat-109-01, coberta pela ADR), `ARQ-11`.
- `SEG-01` (manifesto, evento e saída do módulo validados na borda), `SEG-02` (caminhos só na pasta do usuário, sem link simbólico para fora, gravação atômica do registro), `SEG-03` (argumentos explícitos; a lista fixa `git`/`gh` é quebrada de propósito, com ADR), `SEG-04`, `SEG-05` (ambiente por lista; nenhum segredo não declarado chega ao módulo), `SEG-08` (saída do módulo saneada).
- `DUP-01` (dono do conceito: `internal/modulo`), `DUP-02`, `DUP-04` (versão do contrato definida uma vez), `DUP-05`, `DUP-06`.
- `FLX-01`, `FLX-05` (ADR antes da execução), `GOV-01` (a linha da `ARQ-06` muda no PR da ADR).
- `TST-02` (goldens), `TST-03` (casos conformes e negativos), `TST-04` (sem rede, `t.TempDir()`), `COD-03`, `COD-05`.
- Orçamento da Constituição: teto de **10.240** bytes (`internal/gate/gate.go:814`, ADR-0032); hoje são 9.206. A conta antiga de 9.216 está obsoleta.
- O campo `| Módulos permitidos | nenhum |` **já existe** na Constituição (`:29`) e no template do `init` (106-08, #177; 118-03, #268). Nenhuma feature o acrescenta.

## Modelo do módulo
**Completo** (`ARQ-11`): pacote novo `internal/modulo` (manifesto, contrato v1, registro de confiança, carregador, execução, `doctor`, eventos, instantâneo), comando oculto `cmd/forge-sdd/modulo.go`, comandos dinâmicos em `cmd/forge-sdd/main.go` e uma checagem condicional em `internal/doctor`. Tem estado (registro de confiança), borda externa (processo de terceiros) e fronteira de segurança. A leitura do campo reusa `internal/vcs/modos.go` (`ModulosLista`, `LeModosDaBranchBase`).

## Decisões do projeto aplicadas
- **Decisões 1 a 6 do dono (20/11):** pasta do usuário com hash autorizado, sem PATH; `forge modulo` oculto; repositório do módulo privado; instalar só com `--de` e `--sha256`; 107-13 no core; ordem das ondas reaberta.
- **v1 sem canal de volta** (decisão 7, recomendação mantida): o módulo não aprova, não muda estado do core e não escreve em arquivo do core.
- **ADR da execução de módulos (feat-109-01):** contrato v1, confiança e quebra da lista fixa.
- **ADR-0004 e ADR-0012:** o Go decide o fluxo e grava o veredito; o módulo só reage.
- **ADR-0017 e ADR-0018:** saída do módulo é dado não confiável; registro com gravação segura.
- **ADR-0022:** campos de modo lidos da branch base. **ADR-0028:** o campo chega aos projetos por acréscimo.
- **ADR-0032:** teto da Constituição. **ADR-0033:** "Aprovação da spec" no lugar de "Gate 1". **ADR-0036:** o módulo chama o `gh` por conta própria.
- **Memória do dono:** autorização é menu.

## O que já existe
| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Campo e leitor | `sdd/memory/constitution.md:29`, `internal/vcs/modos.go:26,161,208` | entregue pela 106 | reusar; a antiga 109-04 vira só o teste de custo zero |
| Gravação atômica | `internal/atomico/atomico.go:14` | serve | reusar |
| Registro com versão validada | `internal/monitor/workers.go:37,75` (#367) | padrão | reusar a técnica |
| Comparação de versão | `internal/config/config.go:120` | serve | reusar |
| Instalação tudo-ou-nada | `internal/scaffold/instalar_skill.go:142,165` (ADR-0025) | padrão | reusar a técnica |
| Executor com prazo | `internal/ferramentas/github.go:69` | herda `os.Environ()` (`:78`) | criar com ambiente por lista |
| Saneamento | `internal/notify/notify.go:122`, `internal/doctor/harness.go:137` | serve | reusar |
| Checagens do `doctor` | `internal/doctor/harness.go:68-83` (12 hoje) | lista fechada | estender com 1 condicional |
| Merge e reconciliação | `cmd/forge-sdd/queue.go:202,381`, `internal/queue/reconciliar.go:79` | entregue (104-20, 119-01) | pontos de `pr.mesclado` |
| Eventos de domínio | `internal/bus`, `internal/notify` | outro conceito | criar em `internal/modulo` |

## Dependências novas
Nenhuma dependência de módulo Go (`ARQ-04`; `SEG-07` não se aplica).

## Divisão (features)
| Feature | Entrega | Depende de |
|---|---|---|
| feat-109-01 | ADR, `modulo` na `ARQ-06`, goldens byte a byte | nenhuma |
| feat-109-02 | instalar, autorizar e remover com `sha256` | 109-01 |
| feat-109-03 | `forge <módulo>` roda o módulo autorizado; texto mínimo da doc | 109-02 |
| feat-109-04 | checagem `modulos` do `doctor` e capacidade `doctor` | 109-03 |
| feat-109-05 | eventos v1 e `forge modulo contexto --json` | 109-03 |
A suíte final da antiga 109-10 se dilui: cada feature traz os seus testes de byte a byte.

## Diagramas
`diagramas/forge-109-fronteira.png` (core, contrato, módulo) e `diagramas/forge-109-sequencia.png` (instalar, verificar, evento, módulo age).

## Critérios de Aceitação Executáveis
Os nomes de teste são os que as features criam; o portão (`--criterios`) confere a forma, não a execução.

```bash
set -o pipefail
go build ./... && go vet ./...
# feat-109-01: ADR, Constituição e linha de base
test -n "$(ls sdd/spec/adr/adr-*-execucao-de-modulos-externos.md 2>/dev/null)"
grep -F 'FLX-05' sdd/spec/adr/adr-*-execucao-de-modulos-externos.md
grep -F 'SEG-03' sdd/spec/adr/adr-*-execucao-de-modulos-externos.md
grep -F '| Módulos permitidos | nenhum |' sdd/memory/constitution.md
grep -F '`modulo`' sdd/memory/constitution.md
test "$(wc -c < sdd/memory/constitution.md)" -le 10240
go test ./internal/gate/... -run 'TestCheckP24_RepositorioDoForgeSddPassaNoProprioPortao' -count=1
go test ./cmd/forge-sdd -list 'TestSemModuloHelpIdentico' | grep -F 'TestSemModuloHelpIdentico'
go test ./cmd/forge-sdd -list 'TestSemModuloDoctorIdentico' | grep -F 'TestSemModuloDoctorIdentico'
go test ./cmd/forge-sdd -list 'TestSemModuloStatusIdentico' | grep -F 'TestSemModuloStatusIdentico'
go test ./cmd/forge-sdd -list 'TestSemModuloComandoDesconhecidoIdentico' | grep -F 'TestSemModuloComandoDesconhecidoIdentico'
go test ./cmd/forge-sdd -list 'TestSemModuloCodigosDeSaidaIdenticos' | grep -F 'TestSemModuloCodigosDeSaidaIdenticos'
# feat-109-02: contrato e confiança
go test ./internal/modulo -list 'TestManifestoValidoAceito' | grep -F 'TestManifestoValidoAceito'
go test ./internal/modulo -list 'TestContratoForaDaFaixaRecusaComMensagem' | grep -F 'TestContratoForaDaFaixaRecusaComMensagem'
go test ./internal/modulo -list 'TestAutorizacaoPorVersao' | grep -F 'TestAutorizacaoPorVersao'
go test ./internal/modulo -list 'TestDryRunNaoGravaNada' | grep -F 'TestDryRunNaoGravaNada'
# feat-109-03: custo zero e execução
go test ./internal/modulo -list 'TestCampoNenhumNaoTocaDiscoNemProcesso' | grep -F 'TestCampoNenhumNaoTocaDiscoNemProcesso'
go test ./internal/modulo -list 'TestCampoAusenteVaiNenhumSemAviso' | grep -F 'TestCampoAusenteVaiNenhumSemAviso'
go test ./internal/modulo -list 'TestAmbienteSoComListaPermitida' | grep -F 'TestAmbienteSoComListaPermitida'
go test ./cmd/forge-sdd -list 'TestHelpMostraModulosSoComModuloOk' | grep -F 'TestHelpMostraModulosSoComModuloOk'
# feat-109-04: doctor
go test ./internal/doctor -list 'TestDoctorListaModuloAutorizado' | grep -F 'TestDoctorListaModuloAutorizado'
go test ./internal/doctor -list 'TestDoctorModuloProblemaViraAvisoNuncaFalha' | grep -F 'TestDoctorModuloProblemaViraAvisoNuncaFalha'
# feat-109-05: eventos e instantâneo
go test ./internal/modulo -list 'TestEnvelopeDoEventoV1' | grep -F 'TestEnvelopeDoEventoV1'
go test ./internal/modulo -list 'TestEventoPRMescladoNaReconciliacao' | grep -F 'TestEventoPRMescladoNaReconciliacao'
go test ./internal/modulo -list 'TestInstantaneoSomenteLeitura' | grep -F 'TestInstantaneoSomenteLeitura'
go test ./internal/pipeline -list 'TestEsteiraCompletaIdenticaSemModulo' | grep -F 'TestEsteiraCompletaIdenticaSemModulo'
go test ./internal/modulo ./internal/doctor ./internal/queue ./internal/pipeline ./cmd/forge-sdd -count=1
# negativo: cada caso deve ser recusado, e o teste existe de fato
go test ./internal/modulo -list 'TestSha256DivergenteRecusaSemGravar' | grep -F 'TestSha256DivergenteRecusaSemGravar'
go test ./internal/modulo -list 'TestCaminhoForaDoUsuarioRecusado' | grep -F 'TestCaminhoForaDoUsuarioRecusado'
go test ./internal/modulo -list 'TestManifestoSemContratoRecusado' | grep -F 'TestManifestoSemContratoRecusado'
go test ./internal/modulo -list 'TestModoSemHumanoNaoAutorizaModulo' | grep -F 'TestModoSemHumanoNaoAutorizaModulo'
go test ./internal/modulo -list 'TestModuloNaoListadoNaConstituicaoNaoRoda' | grep -F 'TestModuloNaoListadoNaConstituicaoNaoRoda'
go test ./internal/modulo -list 'TestPATHNaoEPesquisado' | grep -F 'TestPATHNaoEPesquisado'
go test ./internal/modulo -list 'TestBinarioAlteradoERecusado' | grep -F 'TestBinarioAlteradoERecusado'
go test ./internal/modulo -list 'TestSegredoNaoDeclaradoNaoChega' | grep -F 'TestSegredoNaoDeclaradoNaoChega'
go test ./internal/modulo -list 'TestModuloLentoNaoBloqueiaAFila' | grep -F 'TestModuloLentoNaoBloqueiaAFila'
go test ./internal/modulo -list 'TestModuloNaoPodeEscreverEstadoDoCore' | grep -F 'TestModuloNaoPodeEscreverEstadoDoCore'
go test ./internal/modulo -list 'TestPayloadNaoTemCaminhoDeArquivo' | grep -F 'TestPayloadNaoTemCaminhoDeArquivo'
go test ./internal/modulo -run 'TestSha256DivergenteRecusaSemGravar|TestCaminhoForaDoUsuarioRecusado|TestManifestoSemContratoRecusado|TestModoSemHumanoNaoAutorizaModulo|TestModuloNaoListadoNaConstituicaoNaoRoda|TestPATHNaoEPesquisado|TestBinarioAlteradoERecusado|TestSegredoNaoDeclaradoNaoChega|TestModuloLentoNaoBloqueiaAFila|TestModuloNaoPodeEscreverEstadoDoCore|TestPayloadNaoTemCaminhoDeArquivo' -count=1
go test ./cmd/forge-sdd -list 'TestGoldenDivergenteReprova' | grep -F 'TestGoldenDivergenteReprova'
go test ./internal/doctor -list 'TestDoctorModuloLentoNaoTrava' | grep -F 'TestDoctorModuloLentoNaoTrava'
go test ./cmd/forge-sdd -run 'TestGoldenDivergenteReprova' -count=1
go test ./internal/doctor -run 'TestDoctorModuloLentoNaoTrava' -count=1
```

## Fora do escopo
- Criar o repositório do quadro (`forge-sdd-project`, P-00 a P-10): é do dono, depois, e privado.
- Canal de volta do módulo (pedidos ao core), sandbox do sistema, assinatura do binário e permissão de escrita imposta.
- Evento `pr.pronto`: o `gh pr ready` é do dono e não passa por comando Go.
- Registro de módulos oficiais no core; token para baixar asset privado (o convidado baixa com o próprio acesso).
- Adaptador do Azure DevOps; mexer na esteira; decidir a licença.
- Editar o campo `Módulos permitidos` ou a rule de modos: já entregues pela 106.
- A ordem de ondas de 20/11 e o plano de versão 5.1.0: obsoletos (ver `plan.md`, revisão de 02/12/2026).
