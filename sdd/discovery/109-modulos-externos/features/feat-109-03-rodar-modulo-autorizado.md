# feat-109-03: `forge <módulo>` roda o módulo autorizado

**Iniciativa:** 109-modulos-externos
**Origem:** `plan.md`, tasks 109-04 (só o que falta), 109-05, a parte de comandos dinâmicos da 109-08, a seção "Módulos" do `--help` (109-09) e o texto mínimo da 109-11
**Status:** proposta (PR draft de 02/12/2026), aguarda leitura do dono; não enfileirada
**Tamanho:** L
**Depende de:** feat-109-02

## Problema

Com o módulo instalado e autorizado, falta o forge chamá-lo. Esta é a fatia que entrega valor visível: `forge metricas abrir` (111) ou `forge project status` (quadro) passam a funcionar pelo forge, com as quatro travas juntas. Quem não lista módulo na Constituição não paga nada: nenhuma leitura da pasta do usuário, nenhum processo.

## Regras de negócio

- RN-1: `Módulos permitidos = nenhum` (ou campo ausente) não toca disco do usuário nem processo; `--help` idêntico.
- RN-2: módulo ausente, quebrado ou incompatível é ignorado em silêncio; a mensagem só aparece no `doctor` (feat-109-04).
- RN-4: roda só com as quatro coisas juntas: nome na Constituição da branch base, binário na pasta do usuário, hash igual ao autorizado, contrato compatível.
- RN-7: ambiente **só** por lista (`PATH`, `HOME`, `LANG`, `TERM`, `GH_TOKEN` só se declarado, `FORGE_CONTRATO`, `FORGE_DIR`, `FORGE_MODULO_DIR`, `FORGE_MODULO_CONFIG`). Nenhum outro segredo chega.
- Comando do módulo usa o terminal herdado e sem prazo (é a pessoa quem conduz); saída de evento e de `doctor` tem prazo (feat-109-04 e 109-05).
- `--help` ganha a seção "Módulos" só com pelo menos um módulo ok.

## Modelo do módulo

**Completo** (`ARQ-11`): `internal/modulo` ganha carregador e execução; `cmd/forge-sdd/main.go` só registra os comandos dinâmicos (`DisableFlagParsing`).

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/modulo/carregar.go` (novo) | `Ativos(dir, deps)`: lê `vcs.LeModos`, `ModulosLista()`; vazio retorna sem tocar disco |
| `internal/modulo/executar.go` (novo) | ambiente por lista, códigos 0 a 5, `LookPath` nunca usado |
| `cmd/forge-sdd/main.go` | registra um comando por módulo ativo e a seção "Módulos" do `--help` |
| `sdd/spec/concepts.md` | linha do conceito "módulo externo" (dono: `internal/modulo`) |
| `docs/wiki.html` e doc do CLI | seção curta "Módulos externos (opcionais)": o que é, o campo, `forge modulo`, a autorização; nada do quadro |

## Decisões do projeto aplicadas

- **Decisão 1 do dono:** PATH fora. **Decisão 2:** `--help` idêntico sem módulo.
- **ADR da feat-109-01:** quebra da lista fixa `git`/`gh`.
- **ADR-0022:** campos de modo lidos da branch base.
- **ADR-0036:** o módulo chama o `gh` por conta própria; o core não repassa token não declarado.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Leitor do campo | `internal/vcs/modos.go:26,161,208` (`ModulosPermitidos`, `ModulosLista`, `LeModosDaBranchBase`; 106-05, #184) | entregue | reusar; a antiga 109-04 vira só o teste de custo zero |
| Executor com prazo | `internal/ferramentas/github.go:69` (`RodarSemTerminalComPrazo`) | herda `os.Environ()` (`:78`) | não reusar direto; criar com ambiente por lista |
| Saneamento | `internal/notify/notify.go:122` (`Sanitize`) | serve | reusar (`SEG-08`) |
| Comando oculto | `cmd/forge-sdd/hook.go:12` (`Hidden: true`) | padrão | reusar |

## Dependências novas

Nenhuma (`ARQ-04`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-11`, `DUP-01`, `SEG-03`, `SEG-04`, `SEG-05`, `SEG-08`, `TST-02`, `TST-03`, `TST-04`, `GOV-01`. Rules: `sdd-arquitetura`, `sdd-seguranca`, `sdd-modos-de-projeto`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./... && go vet ./...
go test ./internal/modulo -list 'TestCampoNenhumNaoTocaDiscoNemProcesso' | grep -F 'TestCampoNenhumNaoTocaDiscoNemProcesso'
go test ./internal/modulo -list 'TestCampoAusenteVaiNenhumSemAviso' | grep -F 'TestCampoAusenteVaiNenhumSemAviso'
go test ./internal/modulo -list 'TestAmbienteSoComListaPermitida' | grep -F 'TestAmbienteSoComListaPermitida'
go test ./internal/modulo -list 'TestHashDoBinarioConferidoAntesDeExecutar' | grep -F 'TestHashDoBinarioConferidoAntesDeExecutar'
go test ./cmd/forge-sdd -list 'TestHelpMostraModulosSoComModuloOk' | grep -F 'TestHelpMostraModulosSoComModuloOk'
go test ./cmd/forge-sdd -list 'TestComandoDoModuloRepassaArgumentos' | grep -F 'TestComandoDoModuloRepassaArgumentos'
go test ./internal/modulo -count=1
go test ./cmd/forge-sdd -run 'TestSemModulo|TestHelpMostraModulos|TestComandoDoModulo' -count=1
grep -F 'Módulos externos (opcionais)' docs/wiki.html
# negativo: módulo fora da lista, PATH, binário trocado, segredo e módulo ausente não passam
go test ./internal/modulo -list 'TestModuloNaoListadoNaConstituicaoNaoRoda' | grep -F 'TestModuloNaoListadoNaConstituicaoNaoRoda'
go test ./internal/modulo -list 'TestPATHNaoEPesquisado' | grep -F 'TestPATHNaoEPesquisado'
go test ./internal/modulo -list 'TestBinarioAlteradoERecusado' | grep -F 'TestBinarioAlteradoERecusado'
go test ./internal/modulo -list 'TestSegredoNaoDeclaradoNaoChega' | grep -F 'TestSegredoNaoDeclaradoNaoChega'
go test ./internal/modulo -list 'TestModuloAusenteIgnoradoSemSaida' | grep -F 'TestModuloAusenteIgnoradoSemSaida'
go test ./internal/modulo -run 'TestModuloNaoListadoNaConstituicaoNaoRoda|TestPATHNaoEPesquisado|TestBinarioAlteradoERecusado|TestSegredoNaoDeclaradoNaoChega|TestModuloAusenteIgnoradoSemSaida' -count=1
```

**Teste negativo (`TST-03`):** o módulo falso é o próprio binário de teste (`TestMain` que se reexecuta). `TestCampoNenhumNaoTocaDiscoNemProcesso` conta as chamadas às funções injetadas de disco e de processo e falha se passar de zero. `TestSegredoNaoDeclaradoNaoChega` põe `AWS_SECRET_ACCESS_KEY` e `GH_TOKEN` no ambiente e falha se o módulo sem `GH_TOKEN` declarado os receber.
