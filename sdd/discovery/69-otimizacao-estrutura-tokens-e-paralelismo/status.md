# Status — Discovery 69

## Status
```
69-01 a 69-07 [x] approved (Camadas A e B)
PR #68 aberto contra feat/68; Camada C (humana) pendente
```

## Proximo passo
Revisao humana (Camada C) e mescla do PR #68. Depois, bump 4.0.0-beta no PR de release.

## A confirmar
Ao mesclar a 68: `internal/config/sddrc_io.go` usa caminhos `sdd/` a mao; trocar por `internal/layout`.
`queue.json` e `progress.md` conflitam com a 68 ate a mescla; a versao da 69 vence.

## Fix 69-01
Skill de estação lida por caminho.
Aprovação da spec: aprovada em 29/11/2026 (fix-69-01, com a ampliação)
Sinal: spec-para-revisao 2026-11-30T00:31:46Z
Construção: `fix/69-01-skill-de-estacao-leitura-por-caminho`, PR em draft.
Fila em `building`: o isolamento do agente recusou `queue complete`.
Pendente: concluir a task, Governança, Camada C e a nota na versão.
