# Discovery 141: esclarecer a spec por categoria, uma pergunta por vez

## Pedido do dono
"Eu acho que a gente pode fazer um discovery por comando das coisas que tem que ser feita e o que falta. E a gente fazer as entregas também por comando." (2026-12-12, depois da comparação do harness com o Spec Kit.)

Este é o discovery do comando **/clarify**. Faz parte da série 140 a 148, um por comando do Spec Kit que o Forge ainda não cobre por inteiro.

## Clarify (`sdd/memory/clarify.md`)
O pedido traz o critério (cobrir o que falta em relação ao Spec Kit) e o limite (uma entrega por comando). As escolhas que mudam o resultado estão em `status.md`, seção "A confirmar (dono)".

## O que o Spec Kit faz
O `/clarify` roda sobre uma spec já escrita. Varre por uma lista fixa de categorias (escopo, dados, fluxos, requisitos não funcionais, integrações, casos de borda, termos, critérios de pronto) e marca cada uma como clara, parcial ou faltando. Faz no máximo 5 perguntas, **uma por vez**, cada uma com 2 a 5 opções e uma recomendação. Grava cada resposta na spec na hora, numa seção de esclarecimentos com data.

## O que o Forge já faz (conferido na `main`, `ccfc970`)
- `sdd/memory/clarify.md`: lógica única, usada por `/nova-feature`, `/novo-fix` e `/discovery`.
- Pergunta só com sinal objetivo (critério ausente, escopo com duas leituras, dependência não citada), numa **rodada**, com `AskUserQuestion` de 2 a 4 opções.
- Grava a resposta no artefato criado.

## O que falta
1. Não há **varredura por categoria**: três sinais pegam menos lacunas que a lista do Spec Kit.
2. As perguntas vão **numa rodada**, sem recomendação e sem teto.
3. Não há como **esclarecer uma spec que já existe**: o clarify só roda antes de criar o artefato.
4. A resposta é gravada, mas sem lugar fixo nem data.

## Para quem
O dono do projeto e os agentes que escrevem e revisam a spec.

## Regras de negócio
- **RN-1** A varredura usa uma lista fixa de categorias e marca cada uma: clara, parcial ou faltando.
- **RN-2** No máximo 5 perguntas por sessão, uma por vez, cada uma com recomendação e 2 a 4 opções.
- **RN-3** Cada resposta vai na hora para a seção `## Esclarecimentos` da spec, com data.
- **RN-4** Sem lacuna, não pergunta nada (o filtro de hoje continua valendo).

## Escopo
**Dentro:** lista de categorias e regras de pergunta no `clarify.md`; comando `/esclarecer` para spec existente; seção `## Esclarecimentos`.

## Fora / depois
- Código Go novo: tudo aqui é texto de skill e template.
- Mudar o `AskUserQuestion` das outras CLIs.

## Riscos
| Risco | Mitigação |
|---|---|
| Mais perguntas cansam o dono | teto de 5 e a regra de não perguntar sem lacuna |
| Comando novo duplica texto | o comando só aponta para o `clarify.md` (`DUP-10`) |
