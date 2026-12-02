# feat-109-02: instalar, autorizar e remover um módulo com segurança

**Iniciativa:** 109-modulos-externos
**Origem:** `plan.md`, tasks 109-02 (contrato), 109-03 (confiança) e a parte de instalação da 109-08
**Status:** proposta (PR draft de 02/12/2026), aguarda leitura do dono; não enfileirada
**Tamanho:** L
**Depende de:** feat-109-01

## Problema

Hoje o forge só executa binários que ele mesmo escolhe. Para aceitar um módulo sem abrir uma porta a binário plantado, o dono precisa instalar a partir de um arquivo conferido por `sha256`, ver o que o módulo pede e autorizar uma vez por versão. Esta feature entrega esse caminho completo, do arquivo ao registro de confiança. Ainda não executa o módulo (feat-109-03), mas já é usável: `forge modulo instalar`, `listar`, `aprovar` e `remover`.

## Regras de negócio

- RN-4 (parte): só vale binário na pasta do usuário `<os.UserConfigDir>/forge-sdd/modulos/<nome>/<versão>/`, nunca PATH nem pasta do projeto.
- RN-5: quem autoriza é o dono, por menu, uma vez por versão. Sem terminal, com `--yes` ou com `Modo de revisão humana = sem-humano`, não autoriza.
- RN-6: contrato v1 só aditivo; campo desconhecido ignorado; fora da faixa `min`/`max`, recusa com "o módulo X exige o contrato N; este forge fala o contrato M".
- Hash do binário ou do manifesto diferente do registrado: recusa e pede nova autorização.
- `--dry-run` não grava nada (`ARQ-05`).

## Modelo do módulo

**Completo** (`ARQ-11`): pacote novo `internal/modulo` (estado em disco, borda externa e fronteira de segurança). `cmd/forge-sdd/modulo.go` só liga flags e o menu (`ARQ-01`).

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/modulo/manifesto.go` (novo) | `Manifesto`, `ContratoAtual = 1` (constante única, `DUP-04`), `Validar` |
| `internal/modulo/confianca.go` (novo) | `confianca.json` na pasta do usuário, gravado com `atomico.GravarArquivo` |
| `internal/modulo/instalar.go` (novo) | `Instalar(de, sha256, dryRun)`: arquivo local ou `https` público; plano validado inteiro antes de gravar |
| `cmd/forge-sdd/modulo.go` (novo) | comando `modulo` com `Hidden: true`: `listar`, `instalar --de --sha256 [--dry-run]`, `aprovar`, `remover` |

## Decisões do projeto aplicadas

- **Decisões 1, 2, 3 e 4 do dono (20/11):** pasta do usuário; comando oculto; repositório privado (o convidado baixa o asset com o próprio acesso e instala com `--de <arquivo>`); sem registro de módulos oficiais no core.
- **ADR da feat-109-01:** contrato e confiança.
- **ADR-0018:** gravação segura. **ADR-0025:** instalação com plano validado antes de gravar.
- Memória do dono: autorização é menu.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Gravação atômica | `internal/atomico/atomico.go:14` (`GravarArquivo`) | serve | reusar |
| Registro com nome e versão validados | `internal/monitor/workers.go:37,75` (regex de versão, `GravarRegistro`, 104-21a, #367) | padrão | reusar a técnica; extrair só na 3ª repetição (`DUP-05`) |
| Comparação de versão | `internal/config/config.go:120` (`CompareVersions`) | serve | reusar para versão do módulo |
| Instalação com plano tudo-ou-nada | `internal/scaffold/instalar_skill.go:142,165` (`validarDestino`, `planejar`) | padrão da ADR-0025 | reusar a técnica |
| `sha256` de arquivo conhecido | `internal/scaffold/pr_guard_script.go:77` | técnica | reusar |
| Leitor do modo de revisão | `internal/vcs/modos.go:21,182` (`LeModos`) | serve | reusar para recusar em `sem-humano` |

## Dependências novas

Nenhuma (`ARQ-04`: `crypto/sha256`, `encoding/json`, `net/http` da stdlib).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-04`, `ARQ-05`, `ARQ-11`, `DUP-01`, `DUP-04`, `SEG-01`, `SEG-02`, `SEG-04`, `TST-03`, `TST-04`. Rules: `sdd-arquitetura`, `sdd-seguranca`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./... && go vet ./...
go test ./internal/modulo -list 'TestManifestoValidoAceito' | grep -F 'TestManifestoValidoAceito'
go test ./internal/modulo -list 'TestContratoForaDaFaixaRecusaComMensagem' | grep -F 'TestContratoForaDaFaixaRecusaComMensagem'
go test ./internal/modulo -list 'TestCampoDesconhecidoNoManifestoEIgnorado' | grep -F 'TestCampoDesconhecidoNoManifestoEIgnorado'
go test ./internal/modulo -list 'TestAutorizacaoPorVersao' | grep -F 'TestAutorizacaoPorVersao'
go test ./internal/modulo -list 'TestDryRunNaoGravaNada' | grep -F 'TestDryRunNaoGravaNada'
go test ./internal/modulo -list 'TestRemoverApagaPastaERegistro' | grep -F 'TestRemoverApagaPastaERegistro'
go test ./internal/modulo -count=1
go test ./cmd/forge-sdd -run 'TestSemModuloHelpIdentico|TestModulo' -count=1
# negativo: hash errado, caminho fora, link para fora, manifesto sem contrato, sem-humano e sem terminal são recusados
go test ./internal/modulo -list 'TestSha256DivergenteRecusaSemGravar' | grep -F 'TestSha256DivergenteRecusaSemGravar'
go test ./internal/modulo -list 'TestCaminhoForaDoUsuarioRecusado' | grep -F 'TestCaminhoForaDoUsuarioRecusado'
go test ./internal/modulo -list 'TestLinkSimbolicoParaForaRecusado' | grep -F 'TestLinkSimbolicoParaForaRecusado'
go test ./internal/modulo -list 'TestManifestoSemContratoRecusado' | grep -F 'TestManifestoSemContratoRecusado'
go test ./internal/modulo -list 'TestModoSemHumanoNaoAutorizaModulo' | grep -F 'TestModoSemHumanoNaoAutorizaModulo'
go test ./internal/modulo -list 'TestSemTerminalNaoAutoriza' | grep -F 'TestSemTerminalNaoAutoriza'
go test ./internal/modulo -run 'TestSha256DivergenteRecusaSemGravar|TestCaminhoForaDoUsuarioRecusado|TestLinkSimbolicoParaForaRecusado|TestManifestoSemContratoRecusado|TestModoSemHumanoNaoAutorizaModulo|TestSemTerminalNaoAutoriza' -count=1
```

**Teste negativo (`TST-03`):** cada teste acima falha se o arquivo for gravado ou o registro mudar. A pasta do usuário é `t.TempDir()` injetada; o `https` usa `httptest` em loopback (`TST-04`).
