# Status: 148-hooks-por-etapa

Aprovação da spec: pendente

**Status:** spec-para-revisao (rascunho, 2026-12-12).
**Próximo passo:** o dono responde as decisões abaixo e mescla; depois `/split-features`.

## A confirmar (dono)
Cada item traz a recomendação. Sim aceita a recomendação; não fica com a alternativa.

- **D1** Ganchos rodados pelo forge, chamados nos comandos (vale em qualquer CLI). Não: só ganchos de evento do Claude.
- **D2** Padrões opcionais no scaffold. Não: nenhum padrão.
- **D3** Etapas: discovery, plano, build, revisão, arquivamento. Não: uma lista maior.

## Nota de numeração
Os números 140 a 148 foram escolhidos de propósito acima do próximo ID (`forge next-id` deu 133 em 2026-12-12), para não colidir com os discoveries da onda 1 do roteiro de maturidade, que estavam sendo criados em outra sessão. Se o dono preferir, renumerar antes do merge.
