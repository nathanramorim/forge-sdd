# feat-111-04: as lições funcionam? (aba Lições)

**Iniciativa:** 111-painel-de-metricas
**Origem:** `plan.md`, task 111-17 (efeito) e a parte de tela da 111-16. As tasks 111-13, 111-14 e 111-15 ficam obsoletas (ver `plan.md`, revisão de 02/12/2026)
**Repositório:** `forge-sdd-metricas` (privado). Os critérios rodam na raiz desse repositório.
**Status:** Aprovação da spec pendente (aguarda o repositório do painel); proposta no PR #383
**Tamanho:** M
**Depende de:** feat-111-02

## Problema

O norte da 111 era ensinar os agentes a não repetir erros. Desde a 5.3.4 o próprio core faz a maior parte: grava a lição quando a mesma assinatura aparece na segunda feature, propõe uma skill na terceira e entrega as lições ao Builder pelo `forge context`. Falta responder "a lição funcionou?". Esta feature mostra as lições e skills propostas e mede a taxa da regra antes e depois de cada lição.

## Regras de negócio

- Só leitura: o módulo não grava lição nem aprova skill. Aprovar continua `forge skills approve` (dono).
- Efeito: taxa da regra por 10 revisões antes e depois da data da lição, com `n` dos dois lados; "efeito: sem dado" até haver 10 revisões depois. Associação, não causa: a tela diz isso.
- Lição sem efeito aparece como "não funcionou" para o dono revisar; nada é revertido sozinho.

## Modelo do módulo

**Enxuto** (`ARQ-11`): leitor de `sdd/memory/licoes/<regra>.md` e de `.agents/skills/reincidencia-*/SKILL.md`; cálculo de efeito sobre os pareceres da feat-111-02.

## Decisões do projeto aplicadas

- **106-41 (5.3.4):** o Go grava a lição e propõe a skill; o dono aprova.
- **GOV-03:** lições por regra em `sdd/memory/licoes/`.
- **Decisão 3 do Gate da 111** ("o módulo propõe, o core grava"): superada pelo core; pede confirmação do dono (decisão pendente 4).

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Gravação da lição | `internal/licoes/licoes.go:68` (`Registrar` com assinatura; 106-41a, #354) | entregue | não duplicar |
| Reincidência na 3ª feature | `internal/skills/reincidencias.go:64` (`ProporReincidencias`; 106-41b, #358) | entregue | não duplicar; só mostrar |
| Lista de assinaturas | `forge lessons padroes --json` (`cmd/forge-sdd/lessons.go:116`) | entregue | mesma semântica, lida dos arquivos |
| Lições ao Builder | `forge context`, seção "Lições das regras" (106-41d, #357) | entregue | fora do escopo |

## Dependências novas

Nenhuma.

## Rules e IDs da Constituição Aplicáveis

`DUP-01`, `GOV-01`, `GOV-03`, `FLX-08`, `SEG-01`, `TST-03`, `TST-04`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
# raiz do repositório forge-sdd-metricas
go build ./... && go vet ./...
go test ./... -list 'TestLicoesLidasPorRegra' | grep -F 'TestLicoesLidasPorRegra'
go test ./... -list 'TestEfeitoAntesEDepoisComN' | grep -F 'TestEfeitoAntesEDepoisComN'
go test ./... -count=1
# negativo: o módulo não escreve no core e não mostra efeito sem amostra
go test ./... -list 'TestPainelNaoEscreveLicaoNemSkill' | grep -F 'TestPainelNaoEscreveLicaoNemSkill'
go test ./... -list 'TestEfeitoSemDadoAbaixoDe10' | grep -F 'TestEfeitoSemDadoAbaixoDe10'
go test ./... -run 'TestPainelNaoEscreveLicaoNemSkill|TestEfeitoSemDadoAbaixoDe10' -count=1
```

**Teste negativo (`TST-03`):** `TestPainelNaoEscreveLicaoNemSkill` compara o hash de `sdd/` e `.agents/` antes e depois do `gerar` e falha se mudar. `TestEfeitoSemDadoAbaixoDe10` falha se uma lição com 4 revisões depois mostrar porcentagem.
