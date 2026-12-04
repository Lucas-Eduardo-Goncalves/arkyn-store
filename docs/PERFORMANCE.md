# Desempenho com grande volume de logs

Este documento descreve como o arkyn-store evita que o volume de logs deixe o
sistema lento. Ele traz o que já está implementado, como operar no dia a dia e
os próximos passos.

## O problema

Quase todo o volume do banco está nas tabelas de log: `HttpTraffic`, `CoreLog`,
`Request` e `Response` (estas duas guardam headers e bodies). Elas crescem sem
limite. Com o tempo, cinco operações ficavam caras:

| Operação | Antes |
|---|---|
| Paginar `/http-traffics` e `/http-traffic-records` | `count(*)` sobre todos os logs da fonte, a cada página |
| Listagem de traffic sources (cards) | Agregava as últimas 24h de **todas** as fontes a partir dos logs brutos |
| Dashboard de métricas | Percentis e agregações sobre até 30 dias de logs brutos, refeitos a cada acesso |
| Inserção de logs | Atualizava um índice de 9 colunas que nenhuma consulta usa |
| Exclusão de domínio, pathname ou core pathname | O cascade varria `HttpTraffic` e `CoreLog` sem índice na FK |

## O que foi implementado

### 1. Contadores por traffic source (`TrafficSourceStats`)

Cada fonte tem uma linha com o total de logs **armazenados no momento**,
separado por tipo e nível:

- `httpTrafficCount`, `httpTrafficInfo`, `httpTrafficWarning`, `httpTrafficFatal`
- `httpTrafficElapsedSum`, usado para calcular a latência média
- `coreLogCount`, `coreLogInfo`, `coreLogWarning`, `coreLogFatal`
- `lastHttpTrafficAt`, `lastCoreLogAt` e `updatedAt`

Como os contadores são mantidos:

- **Inserção:** o repositório registra o log num buffer em memória
  (`infra/service/logStatsBuffer.ts`). A cada 2s, o buffer grava um único
  upsert aditivo. A ingestão não espera nem disputa lock na linha de
  contadores. Sem o buffer, uma fonte com muito tráfego serializaria todos os
  inserts nessa linha.
- **Exclusão** (individual, por domínio, pathname ou core pathname): o
  repositório subtrai os logs afetados na **mesma transação** da exclusão, de
  forma exata.
- **Retenção:** cada lote apagado é subtraído no mesmo statement.
- **Várias réplicas:** o upsert é aditivo e as linhas são ordenadas antes de
  gravar. As 3 réplicas do store-api fazem flush em paralelo sem deadlock e
  sem perder incremento.
- **Desligamento:** no `SIGTERM` (por exemplo, `docker compose down`), o buffer
  faz flush antes de o processo sair.

Os contadores substituem os seguintes `count(*)`:

- Listagens sem filtro (só `trafficSourceId`) leem o contador em vez de contar.
- Listagens com filtro param de contar em 10.000 (`COUNT_CAP`). Ninguém
  pagina tão longe, e contar o resto custaria mais que a própria página.
- Novo endpoint `GET /metrics/:trafficSourceId/stats`.
- O resumo da listagem passa a trazer `stored`, com os logs armazenados.

Limitações:

- Os contadores ficam até 2s atrasados.
- Se o processo morrer sem flush (`kill -9`), os incrementos pendentes se
  perdem. Para corrigir, use `bun run stats:rebuild`.

### 2. Agregado por hora (`HttpTrafficHourlyStats`)

É uma linha por fonte e por hora (UTC) com:

- total, 4xx, 5xx e fatal;
- soma e máximo da latência;
- contagens do Apdex.

É alimentado pelo mesmo buffer. Uma fonte com 1 milhão de requisições por dia
gera só 24 linhas por dia aqui.

- **Usado hoje:** no resumo da listagem de traffic sources. As horas completas
  vêm do agregado e só a hora parcial do início da janela vem dos logs brutos.
  O custo passa a ser de poucas linhas por fonte, qualquer que seja o volume.
- **Retenção:** este agregado **não** é apagado pela retenção. O histórico de
  longo prazo sobrevive à limpeza dos logs brutos.
- **Exclusões manuais:** exclusões de domínio e pathname descontam também deste
  agregado, para a listagem continuar batendo com o dashboard.

### 3. Retenção automática (`LOG_RETENTION_DAYS`)

Configure `LOG_RETENTION_DAYS=30` no env do store-api para que logs com mais de
30 dias sejam apagados automaticamente. O valor `0`, que é o padrão, mantém
tudo para sempre.

Como funciona:

- Roda a cada 15 minutos, em lotes de 2.000 linhas por fonte. Assim, nunca
  segura lock longo nem gera transação gigante.
- Cada lote apaga o log, o `Request` e o `Response` dele (os bodies são a parte
  pesada) e subtrai os contadores, tudo num único statement.
- As linhas são reservadas com `FOR UPDATE SKIP LOCKED`. Por isso, as 3
  réplicas podem rodar ao mesmo tempo sem apagar nem descontar a mesma linha
  duas vezes.

### 4. Cache das métricas

As rotas `/metrics/*` guardam o resultado em memória, no máximo pelo tempo
abaixo:

| Período | Tempo no cache |
|---|---|
| 1h | 15s |
| 24h | 60s |
| 7d | 5 min |
| 30d | 10 min |

- **O cache é descartado quando chegam ou saem logs.** Cada entrada guarda a
  "versão" dos dados da fonte: o `updatedAt` e o total da linha de
  `TrafficSourceStats`. Essa linha fica no banco e é atualizada a cada flush do
  buffer, exclusão ou lote da retenção, então as 3 réplicas enxergam a mesma
  versão. Com isso, o dashboard bate com a lista de logs em até ~2s (o
  intervalo do flush), qualquer que seja a réplica que responder. O custo é
  uma consulta por chave primária a cada requisição.
- **Exceção para 7d e 30d:** são as consultas mais caras e quase não mudam com
  poucos logs novos. Mesmo com versão nova, a entrada é reaproveitada por 30s
  (7d) ou 60s (30d).
- Requisições idênticas e simultâneas compartilham a mesma consulta, porque o
  cache guarda a promise.
- A checagem de acesso roda **antes** do cache, então ninguém recebe dado de
  uma fonte que não pode ver.
- O cache tem no máximo 1.000 entradas por processo.

### 5. Índices revisados

- **Removido:** o índice de 9 colunas de `HttpTraffic`, que começava por
  `status`. Nenhuma consulta o usava e ele pesava em todo insert.
- **Adicionados em `HttpTraffic`:**
  - `(trafficSourceId, level, createdAt)`, para os filtros por nível;
  - `(domainId)` e `(pathnameId, createdAt)`, para os cascades de exclusão e as
    métricas por endpoint.
- **Adicionados em `CoreLog`:** `(trafficSourceId, createdAt)` e
  `(corePathnameId)`. Antes não havia nenhum.
- **Adicionados para buscas da ingestão:** `Domain(value)`,
  `Pathname(domainId, value)` e `CorePathname(value)`.
- **Adicionados em exceções:** `Exception(trafficSourceId, lastSeenAt)` e
  `ExceptionOccurrence(exceptionId, createdAt)`.

> O container aplica o schema com `prisma db push`. Criar um índice numa tabela
> grande bloqueia escrita durante a criação. Por isso, o melhor momento para o
> deploy é logo **depois** da limpeza do banco, com as tabelas vazias e os
> índices criados na hora.

### 6. Painel

O dashboard foi dividido em 5 abas: Overview, Performance, Responses,
Endpoints e Audience. Cada aba busca só as métricas que exibe:

- antes, cada abertura do dashboard disparava 9 consultas;
- agora, cada aba dispara de 2 a 3.

## Operação

**Primeiro deploy num banco que já tem logs:** ao subir, o store-api detecta
que os contadores e o agregado estão vazios e calcula os dois a partir dos
logs brutos. Isso acontece uma única vez.

**Recalcular os contadores** (depois de mexer nas tabelas manualmente):

```bash
sudo docker compose exec store-api bun run stats:rebuild            # contadores
sudo docker compose exec store-api bun run stats:rebuild --hourly   # + agregado por hora
```

**Limpeza total dos logs:** inclua as tabelas novas no mesmo `TRUNCATE`.

```sql
TRUNCATE "HttpTraffic", "CoreLog", "ExceptionOccurrence", "Exception",
         "Request", "Response", "TrafficSourceStats", "HttpTrafficHourlyStats";
```

## Próximos passos (ordem sugerida)

1. **Dashboard de 7d/30d lendo o agregado por hora.** Seria preciso adicionar
   um histograma de latência (por exemplo, ≤100, ≤300, ≤500, ≤1000, ≤3000,
   >3000 ms) ao `HttpTrafficHourlyStats`. Os percentis passariam a ser
   estimados por interpolação, como faz o `histogram_quantile` do Prometheus.
   Isso tira os períodos longos dos logs brutos de vez.
2. **Paginação por cursor (keyset)** nas listagens de logs, por
   `(createdAt, id)`. O `OFFSET` atual fica lento nas páginas profundas.
3. **Particionamento mensal** de `HttpTraffic`, `Request` e `Response` por
   `createdAt`. Com isso, a retenção vira `DROP PARTITION`, que é instantâneo e
   não deixa bloat. Exige sair do `db push` para migrations SQL.
4. **Bodies fora do Postgres** (object storage). O campo `bodyUrl` já existe e
   `bodyPreview` continuaria no banco. É o maior ganho de espaço possível.
5. **Busca em `bodyPreview` com `pg_trgm`** (índice GIN). Hoje o filtro usa
   `contains`, que é uma varredura sequencial.
6. **Limpeza de `Request`/`Response` órfãos**, criados pelo worker quando a
   criação do `HttpTraffic` falha. Precisa de um índice em `createdAt`.
7. **Cache compartilhado (Redis)** entre as réplicas e, se a leitura crescer,
   uma réplica de leitura do Postgres só para o painel.
