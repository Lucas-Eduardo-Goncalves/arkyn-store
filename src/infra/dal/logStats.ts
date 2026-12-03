import type {
  HourlyStatsDelta,
  LogStatsDAL,
  TrafficSourceStatsDelta,
  TrafficSourceStatsRow,
} from "../../domain/dal/logStats";
import { databaseConnection } from "../adapters/dbAdapter";
import { APDEX_T, upsertHourlySql, upsertStatsSql } from "./logStatsSql";

// Keeps every statement well below the 65535 bind parameters limit.
const CHUNK_SIZE = 500;

function chunk<T>(items: T[]) {
  const chunks: T[][] = [];
  for (let i = 0; i < items.length; i += CHUNK_SIZE) {
    chunks.push(items.slice(i, i + CHUNK_SIZE));
  }
  return chunks;
}

class PrismaLogStatsDAL implements LogStatsDAL {
  async applyDeltas(
    stats: TrafficSourceStatsDelta[],
    hourly: HourlyStatsDelta[],
  ): Promise<void> {
    if (!stats.length && !hourly.length) return;

    await databaseConnection.$transaction([
      ...chunk(stats).map((rows) =>
        databaseConnection.$executeRaw(upsertStatsSql(rows)),
      ),
      ...chunk(hourly).map((rows) =>
        databaseConnection.$executeRaw(upsertHourlySql(rows)),
      ),
    ]);
  }

  async findByTrafficSourceId(
    trafficSourceId: string,
  ): Promise<TrafficSourceStatsRow | null> {
    const rows = await databaseConnection.$queryRaw<TrafficSourceStatsRow[]>`
      SELECT
        s."trafficSourceId",
        GREATEST(s."httpTrafficCount", 0)::float8 AS "httpTrafficCount",
        GREATEST(s."httpTrafficInfo", 0)::float8 AS "httpTrafficInfo",
        GREATEST(s."httpTrafficWarning", 0)::float8 AS "httpTrafficWarning",
        GREATEST(s."httpTrafficFatal", 0)::float8 AS "httpTrafficFatal",
        GREATEST(s."httpTrafficElapsedSum", 0)::float8 AS "httpTrafficElapsedSum",
        GREATEST(s."coreLogCount", 0)::float8 AS "coreLogCount",
        GREATEST(s."coreLogInfo", 0)::float8 AS "coreLogInfo",
        GREATEST(s."coreLogWarning", 0)::float8 AS "coreLogWarning",
        GREATEST(s."coreLogFatal", 0)::float8 AS "coreLogFatal",
        (extract(epoch FROM s."lastHttpTrafficAt") * 1000)::float8 AS "lastHttpTrafficMs",
        (extract(epoch FROM s."lastCoreLogAt") * 1000)::float8 AS "lastCoreLogMs",
        (extract(epoch FROM s."updatedAt") * 1000)::float8 AS "updatedMs"
      FROM "TrafficSourceStats" s
      WHERE s."trafficSourceId" = ${trafficSourceId}
    `;

    return rows[0] ?? null;
  }

  async rebuildCounters(): Promise<number> {
    return databaseConnection.$executeRaw`
      WITH h AS (
        SELECT
          "trafficSourceId",
          count(*) AS "total",
          count(*) FILTER (WHERE "level" = 'info') AS "info",
          count(*) FILTER (WHERE "level" = 'warning') AS "warning",
          count(*) FILTER (WHERE "level" = 'fatal') AS "fatal",
          COALESCE(sum("elapsedTime"), 0) AS "elapsed",
          max("createdAt") AS "last"
        FROM "HttpTraffic"
        GROUP BY "trafficSourceId"
      ), c AS (
        SELECT
          "trafficSourceId",
          count(*) AS "total",
          count(*) FILTER (WHERE "level" = 'info') AS "info",
          count(*) FILTER (WHERE "level" = 'warning') AS "warning",
          count(*) FILTER (WHERE "level" = 'fatal') AS "fatal",
          max("createdAt") AS "last"
        FROM "CoreLog"
        GROUP BY "trafficSourceId"
      )
      INSERT INTO "TrafficSourceStats" (
        "trafficSourceId", "httpTrafficCount", "httpTrafficInfo",
        "httpTrafficWarning", "httpTrafficFatal", "httpTrafficElapsedSum",
        "coreLogCount", "coreLogInfo", "coreLogWarning", "coreLogFatal",
        "lastHttpTrafficAt", "lastCoreLogAt", "updatedAt"
      )
      SELECT
        ts."id",
        COALESCE(h."total", 0), COALESCE(h."info", 0),
        COALESCE(h."warning", 0), COALESCE(h."fatal", 0),
        COALESCE(h."elapsed", 0),
        COALESCE(c."total", 0), COALESCE(c."info", 0),
        COALESCE(c."warning", 0), COALESCE(c."fatal", 0),
        h."last", c."last", (now() AT TIME ZONE 'UTC')
      FROM "TrafficSource" ts
      LEFT JOIN h ON h."trafficSourceId" = ts."id"
      LEFT JOIN c ON c."trafficSourceId" = ts."id"
      ORDER BY ts."id"
      ON CONFLICT ("trafficSourceId") DO UPDATE SET
        "httpTrafficCount" = EXCLUDED."httpTrafficCount",
        "httpTrafficInfo" = EXCLUDED."httpTrafficInfo",
        "httpTrafficWarning" = EXCLUDED."httpTrafficWarning",
        "httpTrafficFatal" = EXCLUDED."httpTrafficFatal",
        "httpTrafficElapsedSum" = EXCLUDED."httpTrafficElapsedSum",
        "coreLogCount" = EXCLUDED."coreLogCount",
        "coreLogInfo" = EXCLUDED."coreLogInfo",
        "coreLogWarning" = EXCLUDED."coreLogWarning",
        "coreLogFatal" = EXCLUDED."coreLogFatal",
        "lastHttpTrafficAt" = EXCLUDED."lastHttpTrafficAt",
        "lastCoreLogAt" = EXCLUDED."lastCoreLogAt",
        "updatedAt" = EXCLUDED."updatedAt"
    `;
  }

  async backfillHourly(): Promise<number> {
    return databaseConnection.$executeRaw`
      INSERT INTO "HttpTrafficHourlyStats" (
        "trafficSourceId", "bucket", "totalRequests", "clientErrors",
        "serverErrors", "fatalCount", "elapsedTimeSum", "elapsedTimeMax",
        "apdexSatisfied", "apdexTolerating"
      )
      SELECT
        h."trafficSourceId",
        date_trunc('hour', h."createdAt"),
        count(*),
        count(*) FILTER (WHERE h."status" >= 400 AND h."status" < 500),
        count(*) FILTER (WHERE h."status" >= 500),
        count(*) FILTER (WHERE h."level" = 'fatal'),
        COALESCE(sum(h."elapsedTime"), 0),
        COALESCE(max(h."elapsedTime"), 0),
        count(*) FILTER (WHERE h."elapsedTime" <= ${APDEX_T}),
        count(*) FILTER (
          WHERE h."elapsedTime" > ${APDEX_T} AND h."elapsedTime" <= ${APDEX_T * 4}
        )
      FROM "HttpTraffic" h
      GROUP BY 1, 2
      ORDER BY 1, 2
      ON CONFLICT ("trafficSourceId", "bucket") DO UPDATE SET
        "totalRequests" = EXCLUDED."totalRequests",
        "clientErrors" = EXCLUDED."clientErrors",
        "serverErrors" = EXCLUDED."serverErrors",
        "fatalCount" = EXCLUDED."fatalCount",
        "elapsedTimeSum" = EXCLUDED."elapsedTimeSum",
        "elapsedTimeMax" = EXCLUDED."elapsedTimeMax",
        "apdexSatisfied" = EXCLUDED."apdexSatisfied",
        "apdexTolerating" = EXCLUDED."apdexTolerating"
    `;
  }

  async needsBootstrap() {
    const [row] = await databaseConnection.$queryRaw<
      { counters: boolean; hourly: boolean }[]
    >`
      SELECT
        (
          NOT EXISTS (SELECT 1 FROM "TrafficSourceStats")
          AND (EXISTS (SELECT 1 FROM "HttpTraffic") OR EXISTS (SELECT 1 FROM "CoreLog"))
        ) AS "counters",
        (
          NOT EXISTS (SELECT 1 FROM "HttpTrafficHourlyStats")
          AND EXISTS (SELECT 1 FROM "HttpTraffic")
        ) AS "hourly"
    `;

    return { counters: Boolean(row?.counters), hourly: Boolean(row?.hourly) };
  }
}

export { PrismaLogStatsDAL };
