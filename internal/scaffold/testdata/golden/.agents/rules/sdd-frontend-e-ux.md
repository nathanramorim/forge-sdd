---
description: Como fazer telas que preservam o contexto na navegação, falam a língua do público, separam o front em módulos e camadas e cumprem a acessibilidade básica.
globs: ["**/*.html", "**/*.css", "**/*.scss", "**/*.jsx", "**/*.tsx", "**/*.vue", "**/*.svelte", "**/*.erb", "**/*.cshtml", "**/*.dart", "**/*.xaml", "**/*.component.ts", "**/components/**/*.ts", "**/components/**/*.js", "**/pages/**/*.ts", "**/pages/**/*.js", "**/views/**/*.ts", "**/views/**/*.js", "**/screens/**/*.ts", "**/screens/**/*.js", "**/ui/**/*.ts", "**/ui/**/*.js", "**/frontend/**/*.ts", "**/frontend/**/*.js", "**/app/javascript/**/*.ts", "**/app/javascript/**/*.js", "web/**/*.ts", "web/**/*.js", "apps/web/**/*.ts", "apps/web/**/*.js", "client/**/*.ts", "client/**/*.js", "**/ui/**/*.kt", "**/MainActivity.kt", "**/*Fragment.kt", "**/*Screen.kt", "**/UI/**/*.swift", "**/Views/**/*.swift", "**/Screens/**/*.swift", "**/*View.swift", "**/*ViewController.swift", "**/*Screen.swift"]
regras: [UXI-01, UXI-02, UXI-03, UXI-04]
---

# Guia Prático — Frontend e UX

Procedimentos práticos para atender aos IDs `UXI-01` a `UXI-04` de `sdd/memory/constitution.md` (`GOV-04`). Valem quando o projeto tem interface (web, desktop ou mobile).

## 1. Voltar Devolve para Onde a Pessoa Estava (`UXI-01`)

- Guarde o estado da tela de origem no endereço (query ou rota) ou num store que sobrevive à troca de tela.
- Quando a tela filha for um detalhe, abra por cima da origem (painel ou modal).
- O rótulo do Voltar diz para onde volta ("Voltar para Fluxos").
- Toda tela com navegação leva o critério de aceite "voltar restaura o estado".

## 2. Texto para o Público do Produto (`UXI-02`)

- Mantenha um glossário curto do produto e use os termos dele nas telas.
- Revise os textos de tela no Portão B.
- Mensagem de erro diz o que houve e o que fazer.

## 3. Módulos e Camadas (`UXI-03`)

- Organize as pastas por módulo de tela.
- Gere o cliente de API a partir do contrato (por exemplo OpenAPI).
- Nenhum import de driver de banco no código que roda no cliente.
- A leitura no lado servidor (por exemplo Next.js, Rails, Django, Laravel) é permitida.

## 4. Acessibilidade Básica (`UXI-04`)

- Nada de `onClick` em `div` ou `span`: use botão ou link.
- Botão só de ícone leva `aria-label`.
- Confira o contraste ao escolher as cores.
