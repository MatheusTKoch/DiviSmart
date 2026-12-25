# Contrato HTTP da API

A API Go preserva os paths, métodos, status e corpos do Express. Não há prefixo `/api`. A porta é `PORT` (padrão 3001).

Autenticação: header `Authorization: Bearer <token>`. O token é HMAC-SHA256, payload JSON na ordem `userId`, `isDemo`, `canLogout`, `carteiraId`, `exp`, Base64 URL sem padding. `SESSION_SECRET` assina. Validade de 10 horas. Não há cookie nem Redis.

Respostas de texto puro usam `text/html`. Objetos usam `application/json`.

Quirks mantidos de propósito:

- Várias rotas aceitam `cID` sem verificar se a carteira é do usuário. `POST /relatorios_load`, `POST /carteira_delete`, `POST /dividendos_load`, `POST /chart_dividendos` e `POST /dividendos_agenda` verificam `carteiras.userid` e `deletedat IS NULL`. Sem posse, as leituras de dividendos não devolvem dados de outra carteira.
- `POST /dividendos_load` mantém as chaves `DataPagamento`, `ValorPagamento`, `Quantidade`, `Ticker` e `Descricao`, e passa a devolver também `DataCom`, `TipoProvento` e `Status`. A resposta inclui o array `tesouro` além de `acao` e `fii`. O array `tesouro` traz só cupons pagos.
- `POST /dividendos_agenda` devolve uma lista com `tipoAtivo`, `ticker`, `nome`, `dataPagamento`, `dataCom`, `tipoProvento`, `status`, `valorPorCota`, `quantidade` e `valorTotal`. O filtro de período usa a data de pagamento. `POST /chart_dividendos` soma ações, FIIs e cupons pagos do Tesouro.
- `POST /carteira_delete` não altera `ativos_tesouro`.
- `POST /reset-password` compara o token com todos os hashes bcrypt ainda válidos.
- `POST /carteira_load` devolve `CarteiraID` e `Nome` além das colunas em minúsculas.
- Números `numeric` do Postgres seguem o node-pg: string no JSON, exceto onde o handler antigo já convertia com `parseFloat`.
- `POST /carteira_ativos` pode trazer `datapregao` (ações e FIIs), `datacompetencia` e `segmento_atuacao` (FIIs), `taxacompra` e `indexador` (Tesouro). Numérico continua string e data continua ISO UTC; as chaves antigas permanecem.

Rotas públicas: `POST /users_register`, `/users_login`, `/forgot-password`, `/reset-password`, `/users_demo_login`, `/logout`. `GET /verify_session` responde 401 `Sessão expirada` sem token.

Rotas com Bearer: o restante. Escrita de conta demo (token `isDemo` ou coluna `is_demo`) responde 403 `Conta demonstrativa: somente leitura.`
