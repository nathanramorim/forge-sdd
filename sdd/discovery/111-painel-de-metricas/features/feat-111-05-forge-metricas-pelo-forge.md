# feat-111-05: `forge metricas` pelo próprio forge

**Iniciativa:** 111-painel-de-metricas
**Origem:** `plan.md`, task 111-12 (capacidade `doctor` e `resumo`) e o manifesto da seção 6 da discovery
**Repositório:** `forge-sdd-metricas` (privado). Os critérios rodam na raiz desse repositório.
**Status:** Aprovação da spec pendente (aguarda o repositório do painel); proposta no PR #383
**Tamanho:** S
**Depende de:** feat-111-01, feat-109-03 e feat-109-04

## Problema

Até aqui o painel roda pelo binário `forge-metricas`. Com a 109 pronta, ele vira um módulo de verdade: o dono instala com `forge modulo instalar --de <arquivo> --sha256 <hash>`, autoriza uma vez e usa `forge metricas gerar`, `abrir` e `resumo`. O `forge doctor` mostra se as fontes foram achadas.

## Regras de negócio

- Manifesto: `nome: metricas`, `binario: forge-metricas`, `contrato {min: 1, max: 1}`, `permissoes {rede: false, executa: [], escreve: [".forge/modulos/metricas/"]}`, `capacidades: [doctor]`.
- Capacidade `doctor`: fontes achadas, versão do layout lida, linhas ilegíveis, idade do último `gerar`. Só avisa.
- `forge metricas resumo` imprime 5 linhas no terminal (sem linha nova no `forge status` do core).
- Release do módulo publica o `sha256` do binário junto do asset.

## Modelo do módulo

**Enxuto** (`ARQ-11`): `modulo.json`, `cmd/forge-metricas` aceita os subcomandos `doctor` e `resumo` do contrato v1.

## Decisões do projeto aplicadas

- **Discovery 109:** contrato v1, decisões 1 a 4 do dono, RN-7 (sem escrita no core).
- **Decisão 3 da 109:** repositório privado; o convidado baixa o asset com o próprio acesso.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Contrato v1 | feats 109-02 a 109-04 | proposto | consumir |
| Release com hash | `.goreleaser` do core (checksums) | padrão | reusar no módulo |

## Dependências novas

Nenhuma.

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `SEG-01`, `SEG-08`, `TST-03`, `TST-04`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
# raiz do repositório forge-sdd-metricas
go build ./... && go vet ./...
test -s modulo.json
grep -F '"rede": false' modulo.json
go test ./... -list 'TestManifestoCumpreContratoV1' | grep -F 'TestManifestoCumpreContratoV1'
go test ./... -list 'TestCapacidadeDoctorListaFontes' | grep -F 'TestCapacidadeDoctorListaFontes'
go test ./... -count=1
# negativo: contrato desconhecido é recusado com código 3
go test ./... -list 'TestContratoDesconhecidoSaiComCodigo3' | grep -F 'TestContratoDesconhecidoSaiComCodigo3'
go test ./... -run 'TestContratoDesconhecidoSaiComCodigo3' -count=1
```

**Teste negativo (`TST-03`):** `TestContratoDesconhecidoSaiComCodigo3` roda o binário com `FORGE_CONTRATO=2` e falha se o código de saída não for 3.
