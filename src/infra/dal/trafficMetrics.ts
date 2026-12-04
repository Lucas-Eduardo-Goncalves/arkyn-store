import { Prisma } from "@prisma/client";

import {
  APDEX_THRESHOLD_MS,
  DomainMetricsRow,
  HeatmapMetricsRow,
  LatencyHistogramRow,
  MethodMetricsRow,
  MetricsRange,
  OverviewMetricsRow,
  PathnameMetricsOrder,
  PathnameMetricsRow,
  PeriodTotalsRow,
  StatusCodeMetricsRow,
  TimelineMetricsRow,
  TrafficMetricsDAL,
  TrafficSourceSummaryRow,
  TrafficUserMetricsRow,
  TrafficUsersTotalsRow,
} from "../../domain/dal/trafficMetrics";
import { databaseConnection } from "../adapters/dbAdapter";

const APDEX_T = APDEX_THRESHOLD_MS;
const HOUR_MS = 60 * 60 * 1000;

// "createdAt" is a timestamp without time zone holding UTC values, so every
// boundary is converted to a UTC wall-clock timestamp before comparing.
function utcTimestamp(date: Date) {
  return Prisma.sql`(${date.toISOString()}::timestamptz AT TIME ZONE 'UTC')`;
}

function rangeWhere(range: MetricsRange) {
  return Prisma.sql`
    h."trafficSourceId" = ${range.trafficSourceId}
    AND h."createdAt" >= ${utcTimestamp(range.startDate)}
    AND h."createdAt" < ${utcTimestamp(range.endDate)}
  `;
}

const pathnameOrderBy: Record<PathnameMetricsOrder, Prisma.Sql> = {
  requests: Prisma.sql`"totalRequests" DESC`,
  errors: Prisma.sql`("clientErrors" + "serverErrors") DESC, "totalRequests" DESC`,
  errorRate: Prisma.sql`(("clientErrors" + "serverErrors")::float8 / NULLIF("totalRequests", 0)) DESC NULLS LAST, "totalRequests" DESC`,
  latency: Prisma.sql`"p95Latency" DESC, "totalRequests" DESC`,
};

class PrismaTrafficMetricsDAL implements TrafficMetricsDAL {
  // The counters row is touched by every flush, delete and retention batch,
  // and it lives in the database, so the version is the same on every
  // replica. One primary-key lookup (or a scan of one row per source).
  async getDataVersion(trafficSourceId: string | null): Promise<string> {
    const where = trafficSourceId
      ? Prisma.sql`WHERE "trafficSourceId" = ${trafficSourceId}`
      : Prisma.empty;

    const [row] = await databaseConnection.$queryRaw<{ version: string | null }[]>`
      SELECT concat(
        max("updatedAt")::text, ':',
        sum("httpTrafficCount" + "coreLogCount")::text
      ) AS "version"
      FROM "TrafficSourceStats"
      ${where}
    `;

    return row?.version || "empty";
  }

  async getOverview(range: MetricsRange): Promise<OverviewMetricsRow> {
    const [row] = await databaseConnection.$queryRaw<OverviewMetricsRow[]>`
      SELECT
        count(*)::int AS "totalRequests",
        (count(*) FILTER (WHERE h."status" < 400))::int AS "successRequests",
        (count(*) FILTER (WHERE h."status" >= 400 AND h."status" < 500))::int AS "clientErrors",
        (count(*) FILTER (WHERE h."status" >= 500))::int AS "serverErrors",
        (count(*) FILTER (WHERE h."level" = 'info'))::int AS "infoCount",
        (count(*) FILTER (WHERE h."level" = 'warning'))::int AS "warningCount",
        (count(*) FILTER (WHERE h."level" = 'fatal'))::int AS "fatalCount",
        COALESCE(avg(h."elapsedTime"), 0)::float8 AS "avgLatency",
        COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY h."elapsedTime"), 0)::float8 AS "p50Latency",
        COALESCE(percentile_cont(0.95) WITHIN GROUP (ORDER BY h."elapsedTime"), 0)::float8 AS "p95Latency",
        COALESCE(percentile_cont(0.99) WITHIN GROUP (ORDER BY h."elapsedTime"), 0)::float8 AS "p99Latency",
        COALESCE(max(h."elapsedTime"), 0)::int AS "maxLatency",
        (count(*) FILTER (WHERE h."elapsedTime" <= ${APDEX_T}))::int AS "apdexSatisfied",
        (count(*) FILTER (WHERE h."elapsedTime" > ${APDEX_T} AND h."elapsedTime" <= ${APDEX_T * 4}))::int AS "apdexTolerating",
        count(DISTINCT h."trafficUserId")::int AS "uniqueTrafficUsers",
        count(DISTINCT h."pathnameId")::int AS "uniquePathnames",
        count(DISTINCT h."domainId")::int AS "uniqueDomains"
      FROM "HttpTraffic" h
      WHERE ${rangeWhere(range)}
    `;

    return row;
  }

  async getPeriodTotals(range: MetricsRange): Promise<PeriodTotalsRow> {
    const [row] = await databaseConnection.$queryRaw<PeriodTotalsRow[]>`
      SELECT
        count(*)::int AS "totalRequests",
        (count(*) FILTER (WHERE h."status" >= 400 AND h."status" < 500))::int AS "clientErrors",
        (count(*) FILTER (WHERE h."status" >= 500))::int AS "serverErrors",
        (count(*) FILTER (WHERE h."level" = 'fatal'))::int AS "fatalCount",
        COALESCE(avg(h."elapsedTime"), 0)::float8 AS "avgLatency"
      FROM "HttpTraffic" h
      WHERE ${rangeWhere(range)}
    `;

    return row;
  }

  async getLastTrafficMs(trafficSourceId: string): Promise<number | null> {
    const [row] = await databaseConnection.$queryRaw<
      { lastTrafficMs: number | null }[]
    >`
      SELECT (extract(epoch FROM max(h."createdAt")) * 1000)::float8 AS "lastTrafficMs"
      FROM "HttpTraffic" h
      WHERE h."trafficSourceId" = ${trafficSourceId}
    `;

    return row?.lastTrafficMs ?? null;
  }

  async getTimeline(
    range: MetricsRange,
    bucketMinutes: number,
    utcMinutes: number,
  ): Promise<TimelineMetricsRow[]> {
    // Buckets are aligned to the user's local midnight (epoch shifted by its offset).
    const origin = new Date(-utcMinutes * 60_000).toISOString();
    const interval = `${bucketMinutes} minutes`;

    return databaseConnection.$queryRaw<TimelineMetricsRow[]>`
      SELECT
        (extract(epoch FROM date_bin(${interval}::interval, h."createdAt", ${origin}::timestamp)) * 1000)::float8 AS "bucketMs",
        count(*)::int AS "totalRequests",
        (count(*) FILTER (WHERE h."status" < 400))::int AS "successRequests",
        (count(*) FILTER (WHERE h."status" >= 400 AND h."status" < 500))::int AS "clientErrors",
        (count(*) FILTER (WHERE h."status" >= 500))::int AS "serverErrors",
        (count(*) FILTER (WHERE h."level" = 'info'))::int AS "infoCount",
        (count(*) FILTER (WHERE h."level" = 'warning'))::int AS "warningCount",
        (count(*) FILTER (WHERE h."level" = 'fatal'))::int AS "fatalCount",
        COALESCE(avg(h."elapsedTime"), 0)::float8 AS "avgLatency",
        COALESCE(percentile_cont(0.95) WITHIN GROUP (ORDER BY h."elapsedTime"), 0)::float8 AS "p95Latency"
      FROM "HttpTraffic" h
      WHERE ${rangeWhere(range)}
      GROUP BY 1
      ORDER BY 1
    `;
  }

  async getStatusCodes(range: MetricsRange): Promise<StatusCodeMetricsRow[]> {
    return databaseConnection.$queryRaw<StatusCodeMetricsRow[]>`
      SELECT
        h."status"::int AS "status",
        count(*)::int AS "totalRequests",
        COALESCE(avg(h."elapsedTime"), 0)::float8 AS "avgLatency"
      FROM "HttpTraffic" h
      WHERE ${rangeWhere(range)}
      GROUP BY h."status"
      ORDER BY "totalRequests" DESC
    `;
  }

  async getMethods(range: MetricsRange): Promise<MethodMetricsRow[]> {
    return databaseConnection.$queryRaw<MethodMetricsRow[]>`
      SELECT
        h."method"::text AS "method",
        count(*)::int AS "totalRequests",
        (count(*) FILTER (WHERE h."status" >= 400 AND h."status" < 500))::int AS "clientErrors",
        (count(*) FILTER (WHERE h."status" >= 500))::int AS "serverErrors",
        COALESCE(avg(h."elapsedTime"), 0)::float8 AS "avgLatency",
        COALESCE(percentile_cont(0.95) WITHIN GROUP (ORDER BY h."elapsedTime"), 0)::float8 AS "p95Latency"
      FROM "HttpTraffic" h
      WHERE ${rangeWhere(range)}
      GROUP BY h."method"
      ORDER BY "totalRequests" DESC
    `;
  }

  async getPathnames(
    range: MetricsRange,
    orderBy: PathnameMetricsOrder,
    limit: number,
  ): Promise<PathnameMetricsRow[]> {
    return databaseConnection.$queryRaw<PathnameMetricsRow[]>`
      SELECT * FROM (
        SELECT
          p."id" AS "pathnameId",
          p."value" AS "pathname",
          d."id" AS "domainId",
          d."value" AS "domain",
          d."protocol"::text AS "protocol",
          count(*)::int AS "totalRequests",
          (count(*) FILTER (WHERE h."status" >= 400 AND h."status" < 500))::int AS "clientErrors",
          (count(*) FILTER (WHERE h."status" >= 500))::int AS "serverErrors",
          (count(*) FILTER (WHERE h."level" = 'fatal'))::int AS "fatalCount",
          COALESCE(avg(h."elapsedTime"), 0)::float8 AS "avgLatency",
          COALESCE(percentile_cont(0.95) WITHIN GROUP (ORDER BY h."elapsedTime"), 0)::float8 AS "p95Latency",
          COALESCE(max(h."elapsedTime"), 0)::int AS "maxLatency",
          (extract(epoch FROM max(h."createdAt")) * 1000)::float8 AS "lastSeenMs"
        FROM "HttpTraffic" h
        JOIN "Pathname" p ON p."id" = h."pathnameId"
        JOIN "Domain" d ON d."id" = h."domainId"
        WHERE ${rangeWhere(range)}
        GROUP BY p."id", p."value", d."id", d."value", d."protocol"
      ) AS metrics
      ORDER BY ${pathnameOrderBy[orderBy]}
      LIMIT ${limit}
    `;
  }

  async getDomains(range: MetricsRange): Promise<DomainMetricsRow[]> {
    return databaseConnection.$queryRaw<DomainMetricsRow[]>`
      SELECT
        d."id" AS "domainId",
        d."value" AS "domain",
        d."protocol"::text AS "protocol",
        count(*)::int AS "totalRequests",
        (count(*) FILTER (WHERE h."status" >= 400 AND h."status" < 500))::int AS "clientErrors",
        (count(*) FILTER (WHERE h."status" >= 500))::int AS "serverErrors",
        count(DISTINCT h."pathnameId")::int AS "activePathnames",
        COALESCE(avg(h."elapsedTime"), 0)::float8 AS "avgLatency",
        COALESCE(percentile_cont(0.95) WITHIN GROUP (ORDER BY h."elapsedTime"), 0)::float8 AS "p95Latency",
        (extract(epoch FROM max(h."createdAt")) * 1000)::float8 AS "lastSeenMs"
      FROM "HttpTraffic" h
      JOIN "Domain" d ON d."id" = h."domainId"
      WHERE ${rangeWhere(range)}
      GROUP BY d."id", d."value", d."protocol"
      ORDER BY "totalRequests" DESC
    `;
  }

  async getLatencyHistogram(
    range: MetricsRange,
    thresholds: number[],
  ): Promise<LatencyHistogramRow[]> {
    const thresholdsArray = Prisma.sql`ARRAY[${Prisma.join(
      thresholds.map((value) => Prisma.sql`${value}::int`),
    )}]`;

    return databaseConnection.$queryRaw<LatencyHistogramRow[]>`
      SELECT
        width_bucket(h."elapsedTime", ${thresholdsArray})::int AS "bucket",
        count(*)::int AS "totalRequests"
      FROM "HttpTraffic" h
      WHERE ${rangeWhere(range)}
      GROUP BY 1
      ORDER BY 1
    `;
  }

  async getHeatmap(
    range: MetricsRange,
    utcMinutes: number,
  ): Promise<HeatmapMetricsRow[]> {
    return databaseConnection.$queryRaw<HeatmapMetricsRow[]>`
      SELECT
        extract(dow FROM h."createdAt" + make_interval(mins => ${utcMinutes}::int))::int AS "weekday",
        extract(hour FROM h."createdAt" + make_interval(mins => ${utcMinutes}::int))::int AS "hour",
        count(*)::int AS "totalRequests"
      FROM "HttpTraffic" h
      WHERE ${rangeWhere(range)}
      GROUP BY 1, 2
    `;
  }

  async getTrafficUsers(
    range: MetricsRange,
    limit: number,
  ): Promise<TrafficUserMetricsRow[]> {
    return databaseConnection.$queryRaw<TrafficUserMetricsRow[]>`
      SELECT
        h."trafficUserId" AS "trafficUserId",
        count(*)::int AS "totalRequests",
        (count(*) FILTER (WHERE h."status" >= 400 AND h."status" < 500))::int AS "clientErrors",
        (count(*) FILTER (WHERE h."status" >= 500))::int AS "serverErrors",
        COALESCE(avg(h."elapsedTime"), 0)::float8 AS "avgLatency",
        (extract(epoch FROM max(h."createdAt")) * 1000)::float8 AS "lastSeenMs"
      FROM "HttpTraffic" h
      WHERE ${rangeWhere(range)} AND h."trafficUserId" IS NOT NULL
      GROUP BY h."trafficUserId"
      ORDER BY "totalRequests" DESC
      LIMIT ${limit}
    `;
  }

  async getTrafficUsersTotals(
    range: MetricsRange,
  ): Promise<TrafficUsersTotalsRow> {
    const [row] = await databaseConnection.$queryRaw<TrafficUsersTotalsRow[]>`
      SELECT
        count(DISTINCT h."trafficUserId")::int AS "uniqueTrafficUsers",
        (count(*) FILTER (WHERE h."trafficUserId" IS NOT NULL))::int AS "authenticatedRequests",
        (count(*) FILTER (WHERE h."trafficUserId" IS NULL))::int AS "anonymousRequests"
      FROM "HttpTraffic" h
      WHERE ${rangeWhere(range)}
    `;

    return row;
  }

  // Reads the hourly aggregates for every full hour of the window and the
  // raw table only for the partial hour at its start, so the listing costs
  // a few rows per traffic source no matter how many logs exist.
  async getTrafficSourcesSummary(
    userId: string,
    startDate: Date,
    endDate: Date,
  ): Promise<TrafficSourceSummaryRow[]> {
    const firstFullHour = new Date(
      Math.ceil(startDate.getTime() / HOUR_MS) * HOUR_MS,
    );

    return databaseConnection.$queryRaw<TrafficSourceSummaryRow[]>`
      SELECT
        ts."id" AS "trafficSourceId",
        (COALESCE(r."total", 0) + COALESCE(x."total", 0))::int AS "totalRequests",
        (COALESCE(r."client", 0) + COALESCE(x."client", 0))::int AS "clientErrors",
        (COALESCE(r."server", 0) + COALESCE(x."server", 0))::int AS "serverErrors",
        (COALESCE(r."fatal", 0) + COALESCE(x."fatal", 0))::int AS "fatalCount",
        COALESCE(
          (COALESCE(r."elapsed", 0) + COALESCE(x."elapsed", 0))::float8
            / NULLIF(COALESCE(r."total", 0) + COALESCE(x."total", 0), 0),
          0
        )::float8 AS "avgLatency",
        (extract(epoch FROM COALESCE(
          s."lastHttpTrafficAt",
          (SELECT max(h2."createdAt") FROM "HttpTraffic" h2 WHERE h2."trafficSourceId" = ts."id")
        )) * 1000)::float8 AS "lastTrafficMs",
        GREATEST(COALESCE(s."httpTrafficCount", 0), 0)::float8 AS "storedHttpTraffics",
        GREATEST(COALESCE(s."httpTrafficWarning", 0), 0)::float8 AS "storedWarning",
        GREATEST(COALESCE(s."httpTrafficFatal", 0), 0)::float8 AS "storedFatal",
        GREATEST(COALESCE(s."coreLogCount", 0), 0)::float8 AS "storedCoreLogs"
      FROM "TrafficSource" ts
      LEFT JOIN "TrafficSourceStats" s ON s."trafficSourceId" = ts."id"
      LEFT JOIN LATERAL (
        SELECT
          sum(hs."totalRequests") AS "total",
          sum(hs."clientErrors") AS "client",
          sum(hs."serverErrors") AS "server",
          sum(hs."fatalCount") AS "fatal",
          sum(hs."elapsedTimeSum") AS "elapsed"
        FROM "HttpTrafficHourlyStats" hs
        WHERE hs."trafficSourceId" = ts."id"
          AND hs."bucket" >= ${utcTimestamp(firstFullHour)}
          AND hs."bucket" < ${utcTimestamp(endDate)}
      ) r ON true
      LEFT JOIN LATERAL (
        SELECT
          count(*) AS "total",
          count(*) FILTER (WHERE h."status" >= 400 AND h."status" < 500) AS "client",
          count(*) FILTER (WHERE h."status" >= 500) AS "server",
          count(*) FILTER (WHERE h."level" = 'fatal') AS "fatal",
          sum(h."elapsedTime") AS "elapsed"
        FROM "HttpTraffic" h
        WHERE h."trafficSourceId" = ts."id"
          AND h."createdAt" >= ${utcTimestamp(startDate)}
          AND h."createdAt" < ${utcTimestamp(firstFullHour)}
      ) x ON true
      WHERE ts."userId" = ${userId}
        OR EXISTS (
          SELECT 1 FROM "SharedTrafficSource" sh
          WHERE sh."trafficSourceId" = ts."id"
            AND sh."sharedWithId" = ${userId}
            AND sh."status" = 'accepted'
        )
    `;
  }
}

export { PrismaTrafficMetricsDAL };
