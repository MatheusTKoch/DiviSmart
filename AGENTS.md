# DiviSmart

Guia curto para agentes neste repositório.

## Versão (SemVer)

A versão publicada segue `MAJOR.MINOR.PATCH` e vive em [`src/version.ts`](src/version.ts). A sidebar, o [`package.json`](package.json) e o [`CHANGELOG.md`](CHANGELOG.md) usam o mesmo número.

- **PATCH** (`2.1.0` → `2.1.1`): correção compatível, ajuste pequeno, docs ou testes, sem feature nova.
- **MINOR** (`2.1.0` → `2.2.0`): feature ou implementação nova compatível, como um gráfico, uma página ou um CTA. Zera o PATCH.
- **MAJOR** (`2.1.0` → `3.0.0`): mudança incompatível, quebra de contrato da API, ou refatoração grande que altera o comportamento público. Zera MINOR e PATCH.

Não use o esquema invertido em que feature sobe o último número.

## Changelog

Toda mudança que sobe a versão também atualiza:

1. `src/version.ts`
2. `package.json` (e o campo `version` da raiz em `package-lock.json`)
3. [`CHANGELOG.md`](CHANGELOG.md), com a versão mais nova no topo
4. [`src/data/changelog.ts`](src/data/changelog.ts), com o mesmo texto da página `/changelog`

Separe por versão. Dentro de uma versão longa, como a 2.0.0, separe também por data.

A página pública é `/changelog`. O link fica no footer da home e na versão da sidebar.
