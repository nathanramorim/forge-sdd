# feat-125-01 — ADR-0033: Aprovação da spec

**Depende de:** nenhuma. **Tamanho:** `P`. **Status:** `spec`

## Objetivo
Registrar a troca do nome "Gate 1" por **Aprovação da spec**, o marcador novo e a leitura do legado.

## Modelo do módulo
**Enxuto** (`ARQ-11`): um documento de decisão, sem código.

## Decisões do projeto aplicadas
- `FLX-05` e `GOV-01`: mudança de texto da Constituição registrada em ADR.
- ADR-0028: a Constituição do usuário não é reescrita.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| ADR do portão | `sdd/spec/adr/` | ADR-0022 (PR da spec em draft) | **reusar** como base | o fluxo não muda |
| número livre | `sdd/spec/adr/`, todas as branches | 0033 livre | **criar** | próxima numeração |

## Dependências novas
Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`sdd-fluxo-e-portao`: `FLX-01`, `FLX-05`, `GOV-01`.

## Critérios de Aceitação Executáveis
- `test -f sdd/spec/adr/adr-0033-aprovacao-da-spec.md`
- `grep -q "Aprovação da spec" sdd/spec/adr/adr-0033-aprovacao-da-spec.md`
