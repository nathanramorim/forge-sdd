# Critérios: 129 Repositório de referência e harness na instalação

## Modelo do módulo
**Enxuto** (`ARQ-11`): um pacote novo, `internal/referencia`, dono de "repositório de referência" (`DUP-01`): valida a origem, confere o acesso, lê o índice RAG e responde opções e documentos. Não faz rede nem grava: o clone vem de fora do Go (ADR-0025) e a gravação é do `internal/scaffold`. `internal/survey` pergunta; `cmd/forge-sdd` só liga flags (`ARQ-01`). Nenhum subcomando de topo novo (`ARQ-06`): flags `--referencia` e `--sem-referencia` em `init` e `update`.

## Decisões do projeto aplicadas
- **ADR-0025:** o Go não faz rede; origem é diretório já clonado; `WriteFileSafe`, `EvalSymlinks` e recusa de link simbólico.
- **ADR-0018 e `ARQ-03`:** o que o binário traz continua por `embed.FS`; a referência externa é dado, não template.
- **128 (decisão do dono, 01/12/2026):** listar só o que tem harness, mais "Outro".
- **IDs:** `ARQ-01`, `ARQ-02`, `ARQ-05` (`--dry-run` não grava nem clona), `ARQ-10`, `DUP-01`, `DUP-02`, `SEG-01`, `SEG-02`, `SEG-03`, `SEG-04`, `SEG-05`, `SEG-08`, `FLX-08`, `COD-03`, `TST-01` a `TST-05`.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Ler diretório de origem | `internal/scaffold/instalar_origem.go` | `LerOrigemInstalacao` (ignora `.git`, recusa link e não regular) | **reusar** | a referência clonada entra por ela |
| Gravar com segurança | `internal/scaffold/instalar_skill.go`, `hooks.go` | `WriteFileSafe`, `checkSafeTarget`, `Resultado` | **reusar** | mesmo contrato de preservar e gravar atômico |
| Preservar edição do usuário | `internal/scaffold/scaffold.go` | `shouldPreserve` | **estender** | `.agents/arsenal/` passa a ser preservado se editado |
| Perguntas do `init` | `internal/survey/survey.go` | stack e banco fixos (Go, Node, Python, Rust, Outro) | **estender** | referência vem antes; opções saem do índice |
| Config do projeto | `.sddrc`, `internal/config` | linha de stack e banco | **estender** | guarda só escolhas; origem privada vai para `.forge/config/` (RN-8) |
| Catálogo embutido do arsenal | `sdd/discovery/128-navegacao-do-cli` (onda 5, backlog) | `internal/catalogo` planejado | **reusar o plano** | vira o padrão sem referência (D1) |
| Origem e commit no `doctor` | `internal/doctor` | checagens por módulo | **estender** | mostra origem, commit e data do harness |
| Leitor de índice RAG | busca por `index.json` em `internal/` | não achei | **criar** | conceito novo (`internal/referencia`) |

## Dependências novas
Nenhuma (`SEG-07`): `encoding/json` e `os/exec` (`git` com argumentos explícitos, `SEG-03`) da stdlib.

## Critérios de aceitação
Cada critério vira teste (`go test`).
1. **CA-1 Pergunta primeiro:** `init` interativo pergunta a referência antes de stack; as opções de stack e plataforma vêm do índice quando há referência.
2. **CA-2 Sem referência:** "Nenhum" (ou `--sem-referencia`) instala sem tocar em rede e não cria `.agents/arsenal/` além do embutido.
3. **CA-3 Sem acesso:** origem que falha por permissão mostra a mensagem "peça acesso" e a instalação termina com código 0, sem referência. Nenhuma credencial aparece na saída, no log nem em arquivo (`SEG-04`, `SEG-05`).
4. **CA-4 Índice:** `index.json` válido lista só opções com documento mais "Outro"; sem `index.json`, a origem vale como "sem índice" e pede escolha por pasta ou "Nenhum"; campo desconhecido é ignorado, campo consumido ausente é recusado com o nome do campo.
5. **CA-5 Harness segue a Constitution:** com a Constitution escolhendo Go e PostgreSQL, só os documentos roteados para elas, mais os fundamentos, vão para `.agents/arsenal/`, com `ORIGEM.json` (origem sem credencial, commit, data, sha256 por arquivo).
6. **CA-6 `--dry-run`:** lista o que seria gravado, sem clonar, gravar nem criar pasta (`ARQ-05`).
7. **CA-7 Atualização:** `forge update` mostra os arquivos mudados desde o commit gravado e só troca o commit com confirmação; arquivo editado pela pessoa fica preservado e o novo vai como `.novo.md`.
8. **CA-8 Segurança:** caminho com `..`, absoluto ou link simbólico no repositório é recusado; texto do repositório é saneado antes de ir ao terminal (`SEG-08`) e nunca é executado.
9. **CA-9 Privacidade:** o endereço de repositório privado fica em `.forge/config/`, nunca em arquivo versionado sem confirmação (RN-8).
10. **CA-10 `doctor`:** mostra origem, commit e data do harness, e avisa quando o commit gravado está atrás do informado.

## Diagramas

### Contexto
```mermaid
flowchart LR
  P[Pessoa] -->|forge init / update| F[forge]
  F -->|git clone raso, credencial da pessoa| R[(Repositório de referência)]
  F -->|grava| H[.agents/arsenal e ORIGEM.json]
  F -->|escolhas| C[Constitution e .sddrc]
```

### Contêineres
```mermaid
flowchart TB
  CMD[cmd/forge-sdd: flags] --> SV[internal/survey: perguntas]
  CMD --> REF[internal/referencia: valida, acesso, índice]
  SV --> REF
  CMD --> SC[internal/scaffold: grava com segurança]
  REF -->|diretório clonado| SC
  DOC[internal/doctor] --> REF
```

### Sequência do `init`
```mermaid
sequenceDiagram
  participant P as Pessoa
  participant S as survey
  participant R as referencia
  participant G as git (fora do Go)
  participant C as scaffold
  P->>S: informa origem ou "Nenhum"
  S->>R: Validar(origem)
  R->>G: clone raso (argumentos explícitos)
  G-->>R: diretório ou erro de acesso
  R-->>S: opções do índice, ou aviso "peça acesso"
  S->>P: stack, arquitetura, plataforma, banco
  P->>C: escolhas
  C->>C: grava harness, ORIGEM.json, Constitution
```
