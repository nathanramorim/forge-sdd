# feat-130-01: forge-dev e sandbox para testar a instalação no PC

**Iniciativa:** 130-instalacao-guiada-e-referencias
**Origem:** 130 RN-9, D5 (`plan.md`, onda 1)
**Status:** aprovada em 06/12/2026 (spec mesclada em 390ce24)
**Tamanho:** M
**Depende de:** nenhuma

## Objetivo

O dono não tem como experimentar uma versão no próprio PC sem mexer no `forge` do npm. Esta feature entrega `scripts/forge-dev.sh`, que compila o binário de teste em `.forge-dev/bin/forge-dev` (pasta no `.gitignore`; a primeira linha da saída avisa "binário de teste"), e `scripts/sandbox-instalacao.sh <um-projeto|monorepo|varios-repositorios|referencias|todos> [--sem-interacao] [--limpar]`, que monta os cenários em `$TMPDIR/forge-sandbox/` (repositórios de referência locais de tipos diferentes e um sem acesso), imprime a pasta e o comando, e com `--sem-interacao` roda `forge-dev init . --yes` em cada um (sem o `.`, o `init` criaria `./meu-projeto`).

## Modelo do módulo

**Enxuto** (`ARQ-11`): só scripts em `scripts/` e testes Go no pacote `scripts` (padrão de `ci_local_test.go`); nada entra no binário.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `scripts/forge-dev.sh` (novo) | `go build -o .forge-dev/bin/forge-dev ./cmd/forge-sdd`; nunca escreve fora de `.forge-dev/` (exceto o cache do Go) |
| `scripts/sandbox-instalacao.sh` (novo) | cenários em `$TMPDIR/forge-sandbox/<cenário>/`; `--limpar` apaga só essa pasta; recusa rodar dentro do repositório do forge |
| `.gitignore` | `.forge-dev/` |
| `scripts/sandbox_instalacao_test.go` (novo) | testes nomeados abaixo |

## Decisões do projeto aplicadas

- **130 D5:** o binário de teste se chama `forge-dev`.
- **130 RN-9:** nenhuma beta da iniciativa sai sem `scripts/sandbox-instalacao.sh todos --sem-interacao` verde; o cenário `referencias` serve à onda 3 e, até ela, só monta os repositórios.
- **ADR-0025:** os cenários ficam fora do projeto aberto, só em `$TMPDIR`.
- **Exceção de fatia vertical:** feature só de infraestrutura de teste (scripts), sem camada de domínio (`plan.md`).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Binário de teste local | `scripts/` | só `ci-local.sh` e `lp-deploy.sh` | **criar** | `forge-dev.sh` |
| Teste Go de script | `scripts/ci_local_test.go`, `scripts/lp_deploy_test.go` | padrão de teste de shell em `t.TempDir()` | **reusar** | mesmo pacote e estilo |
| Cenários de instalação | busca por `sandbox` em `scripts/` e `internal/` | não achei | **criar** | `sandbox-instalacao.sh` |

## Dependências novas

`Nenhuma` (`SEG-07`): bash, `git` e `go` já exigidos pelo `ci-local.sh`.

## Rules e IDs da Constituição Aplicáveis

`TST-02`, `TST-03`, `SEG-02`, `SEG-03`, `COD-05`.

Rules: `sdd-codigo-e-testes`, `sdd-seguranca`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
scripts/forge-dev.sh && test -x .forge-dev/bin/forge-dev && git check-ignore -q .forge-dev
go test ./scripts -run '^(TestSandboxCriaCenarios|TestSandboxNaoEscreveForaDoTmp|TestForgeDevNaoSubstituiForge)$' -count=1
# negativo: o sandbox recusa gravar fora do TMPDIR
go test ./scripts -list '^TestSandboxNaoEscreveForaDoTmp$' | grep -x TestSandboxNaoEscreveForaDoTmp >/dev/null
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestSandboxNaoEscreveForaDoTmp` falha se algum cenário ou o `--limpar` tocar caminho fora de `$TMPDIR/forge-sandbox/`; `TestForgeDevNaoSubstituiForge` falha se o script gravar em `PATH`, no prefixo do npm ou fora de `.forge-dev/`.

## Contrato para quem reusa (131-04, 130-02, 130-03)

Nomes e comportamento estáveis; mudar exige atualizar quem consome.

- `scripts/forge-dev.sh`: sem argumentos; grava só `.forge-dev/bin/forge-dev`; primeira linha da saída contém "binário de teste".
- `scripts/sandbox-instalacao.sh <cenário|todos> [--sem-interacao] [--limpar]`: pasta do projeto de cada cenário em `$TMPDIR/forge-sandbox/um-projeto`, `.../monorepo`, `.../varios-repositorios` e `.../referencias/projeto` (referências em `.../referencias/refs/{padroes-go,design-node,sem-acesso}`). Saída por cenário: `pasta: <dir>` e `comando: cd "<dir>" && "<bin>" init .`.
- `--sem-interacao` roda `<bin> init . --yes` na pasta (log em `$TMPDIR/forge-sandbox/<cenário>.init.log`); `FORGE_DEV=<binário>` só troca o `<bin>` rodado dentro do sandbox (padrão `.forge-dev/bin/forge-dev`).
- `--limpar` sozinho apaga `$TMPDIR/forge-sandbox/`; com cenário, só a pasta dele. Saída diferente de 0 com "recusado:" quando o sandbox e o repositório estão um dentro do outro, quando o sandbox, o cenário ou o log do init é link simbólico, quando o sandbox é de outro usuário ou quando falta o binário.

## Fica para depois

Roteiro com referências tipadas de verdade: onda 3 (130-06, 130-07).
