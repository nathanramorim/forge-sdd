# feat-104-21d: aviso do cache no launcher npm e guia da 5.3.5-beta

**Iniciativa:** 104-pipeline-em-subagentes
**Origem:** `fix-104-21` (`fixes/fix-104-21-versao-unica-nas-janelas.md`), item 7 do Desenho e a nota de atualização
**Versão alvo:** 5.3.5-beta
**Status:** enfileirada
**Tamanho:** P
**Depende de:** nenhuma

## Objetivo

O launcher do npm (`npm/bin/run.js`) guarda cada versão em `<cache>/forge-sdd/<versão>/` e nunca diz que há outras ao lado (na máquina do dono, cinco). Esta feature faz o launcher avisar, uma vez, que existem binários de outras versões no cache e que uma janela antiga pede `forge up --reiniciar`. O cache não é apagado (Decisão do dono 3). A feature também escreve, em `docs/atualizar.md`, a seção `## 5.3.5-beta` com os passos do fix-104-21.

## Modelo do módulo

**Enxuto** (`ARQ-11`): uma função a mais no launcher (Node, só módulos nativos) e uma seção no guia. Nada no binário Go.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `npm/bin/run.js` | `avisarOutrasVersoes(base, versao, stderr)`: lista as pastas irmãs de `cacheDir()` (`:39`), ignora a atual e o que não parece versão, e imprime uma linha no stderr. Chamada depois de `ensureBinary()` (`:122`), dentro de `try/catch` silencioso. A execução principal passa a rodar só com `require.main === module`, e o arquivo exporta a função para o teste |
| `npm/test/run.test.js` (novo) | `node --test`, com `fs.mkdtempSync(os.tmpdir())`, sem rede e sem baixar binário |
| `docs/atualizar.md` | seção nova `## 5.3.5-beta`, acima de `## 5.3.4-beta`; ajuste do passo 1 de "Em toda atualização" para citar `forge up --reiniciar` |

### Regras do aviso

- Texto: `forge-sdd: há binários de outras versões em <pasta> (5.3.1-beta, 5.3.4-beta); se uma janela ainda usa um deles, rode forge up --reiniciar`.
- **Uma vez:** depois de avisar, grava o marcador `.avisado-<versão antiga>` na pasta da versão atual, um por versão listada. Na próxima execução só entram as versões ainda não avisadas; sem nenhuma, nada é impresso.
- Só pastas cujo nome casa com `^\d+\.\d+\.\d+(-[0-9A-Za-z.]+)?$` contam. Nada é executado nem apagado.
- Qualquer erro (pasta ilegível, sem permissão para o marcador) é silencioso e nunca muda o código de saída do comando.
- O `npm/package.json` não muda: `files` continua publicando só `bin/run.js`, `bin/postinstall.js` e o README; `npm/test/` não vai para o pacote.

### Seção `## 5.3.5-beta` do guia

Passos mínimos (texto final do Builder, no tom das seções da 5.3.2 a 5.3.4):

1. **Antes de atualizar:** feche as janelas e os workers abertos por versões anteriores. Os binários 5.3.1 a 5.3.4 não conhecem a guarda nova da fila e ainda podem apagar `pr` e `merged_at`.
2. **Depois de atualizar:** se o `forge up` recusar abrir porque há workers de outra versão, rode `forge up --reiniciar` (a flag vem da feat-104-21c).
3. **Para conferir:** `forge doctor --harness` lista a versão de cada worker do projeto (feat-104-21a).
4. **Cuidados:** um comando 5.3.5+ não grava mais uma fila gravada por versão mais nova e pede para atualizar; o launcher do npm avisa uma vez quando há outras versões no cache, sem apagar nada.

### Coordenação com a iniciativa 118 (fix-118-06)

- **feat-118-06d** cria o **P-30**: no commit `release: 5.3.5-beta`, o `docs/atualizar.md` do HEAD precisa ter a seção `## 5.3.5-beta` (ou `## 5.3.5`) com pelo menos um passo (item de lista ou bloco de código); sem ela, o gate reprova. Esta feature já cria essa seção com os passos do fix-104-21. O commit de release completa a seção com o que mais a 5.3.5 trouxer (a fix-118-06 deixa a escrita da seção para o release); não troque o título nem a esvazie.
- **feat-118-06e** embute o `docs/atualizar.md` no binário (`docs/atualizar.go`, `//go:embed atualizar.md`) e o `forge update` passa a imprimir as seções entre a versão anterior e a nova. Por isso: não mova nem renomeie o arquivo; mantenha o título exato `## 5.3.5-beta` (o leitor `internal/guia` separa as seções pelo `## X.Y.Z`); escreva passos que façam sentido impressos no terminal (comandos em bloco de código, sem depender de link relativo).
- Se a 06d ou a 06e já estiverem mescladas quando esta feature rodar, os testes delas que leem o guia real (`TestGuia_SecoesEPassos`, `TestGuiaEmbutidoIgualAoArquivo`) precisam continuar passando com a seção nova; o critério abaixo roda `go test ./...` para isso. Se um deles fixar a lista exata de seções, o ajuste é no teste da 118, não no guia (avise na PR).

## Decisões do projeto aplicadas

- **Decisão do dono 3 (fix-104-21):** só avisar, não apagar o cache.
- **fix-118-06** (decisões aprovadas em 2026-12-01): guia embutido e P-30 exigindo a seção da versão no release; esta feature respeita o formato.
- **FLX-07** (release notes reais): a seção do guia não substitui o `sdd/releases/history.md`, que é do commit de release.
- `ARQ-04` e `SEG-07`: o launcher usa só módulos nativos do Node (`fs`, `path`, `os`); nenhum pacote npm novo. `ARQ-05`: o aviso não tem efeito além do marcador na pasta de cache. `DUP-01`: uma regra de versão de pasta no launcher (a do Go fica no `monitor`, 21a; são runtimes diferentes). `COD-05`: textos em pt-BR.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Pasta do cache por versão | `npm/bin/run.js:39` `cacheDir` | serve | reusar | base da listagem (pasta pai) |
| Mensagens do launcher no stderr | `npm/bin/run.js:135` | padrão `forge-sdd: ...` | reusar | mesmo prefixo |
| Testes do launcher | `npm/` | não há | criar | `npm/test/run.test.js` com `node --test` |
| Guia por versão | `docs/atualizar.md` (seções 5.3.2 a 5.3.4) | serve | estender | seção `## 5.3.5-beta` |
| Passo de apagar cache no guia | `docs/atualizar.md`, "Em toda atualização", passo 3 | manual, opcional | manter | apagar à mão segue válido; o launcher não apaga |
| Leitor do guia e P-30 | `fix-118-06` (06d `internal/guia`, 06e embed) | em especificação | respeitar o formato | ver Coordenação |

## Dependências novas

`Nenhuma` (`SEG-07`). O `node --test` é nativo do Node 18+, já exigido em `npm/package.json` (`engines`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-04`, `ARQ-05`, `ARQ-11`, `COD-04`, `COD-05`, `DUP-01`, `DUP-02`, `SEG-07`, `TST-01`, `TST-03`, `TST-04`, `FLX-01`, `FLX-07`, `GOV-01`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`, `sdd-seguranca`, `sdd-fluxo-e-portao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
node --test npm/test/
grep -F 'forge up --reiniciar' npm/bin/run.js
grep -F 'require.main === module' npm/bin/run.js
grep -qE '^## 5\.3\.5-beta$' docs/atualizar.md
# a seção da 5.3.5-beta tem passo e vem antes da 5.3.4-beta
awk '/^## 5\.3\.5-beta$/{s=1;next} /^## /{s=0} s' docs/atualizar.md | grep -F 'forge up --reiniciar'
awk '/^## 5\.3\.5-beta$/{s=1;next} /^## /{s=0} s' docs/atualizar.md | grep -F 'forge doctor --harness'
[ "$(grep -n '^## 5\.3\.5-beta$' docs/atualizar.md | cut -d: -f1)" -lt "$(grep -n '^## 5\.3\.4-beta$' docs/atualizar.md | cut -d: -f1)" ]
# negativo: o launcher não apaga pasta de cache
if grep -nE 'rmSync|rmdirSync' npm/bin/run.js; then exit 1; fi
# negativo: o pacote npm não publica os testes
if grep -F 'test/' npm/package.json; then exit 1; fi
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `npm/test/run.test.js` cobre três casos com stderr falso: com outra versão no cache, avisa e grava o marcador; com só a versão atual, não imprime nada; na segunda execução com as mesmas versões, não imprime nada. Um quarto caso com a pasta pai ilegível falha se a função lançar erro. Nenhum teste baixa binário nem usa rede (`TST-04`).
