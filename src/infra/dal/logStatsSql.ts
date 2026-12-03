import { Prisma } from "@prisma/client";

import { APDEX_THRESHOLD_MS } from "../../domain/dal/trafficMetrics";
import type {
  HourlyStatsDelta,
  TrafficSourceStatsDelta,
} from "../../domain/dal/logStats";

const APDEX_T = APDEX_THRESHOLD_MS;

// "createdAt"-like columns are timestamps without time zone holding UTC.
function utcTimestamp(date: Date | null) {
  if (!date) return Prisma.sql`NULL::timestamp`;
  return Prisma.sql`(${date.toISOString()}::timestamptz AT TIME ZONE 'UTC')`;
}

// Upserts are additive, so concurrent flushes from several store replicas
// commute. Rows are sorted to always take row locks in the same order
// (avoids deadlocks between replicas), and deltas of traffic sources deleted
// in the meantime are dropped instead of failing the whole batch.
function upsertStatsSql(deltas: TrafficSourceStatsDelta[]) {
  const values = [...deltas]
    .sort((a, b) => a.trafficSourceId.localeCompare(b.trafficSourceId))
    .map(
      (d) => Prisma.sql`(
        ${d.trafficSourceId}::text,
        ${d.httpTrafficCount}::bigint,
        ${d.httpTrafficInfo}::bigint,
        ${d.httpTrafficWarning}::bigint,
        ${d.httpTrafficFatal}::bigint,
        ${d.httpTrafficElapsedSum}::bigint,
        ${d.coreLogCount}::bigint,
        ${d.coreLogInfo}::bigint,
        ${d.coreLogWarning}::bigint,
        ${d.coreLogFatal}::bigint,
        ${utcTimestamp(d.lastHttpTrafficAt)},
        ${utcTimestamp(d.lastCoreLogAt)}
      )`,
    );

  return Prisma.sql`
    INSERT INTO "TrafficSourceStats" AS s (
      "trafficSourceId", "httpTrafficCount", "httpTrafficInfo",
      "httpTrafficWarning", "httpTrafficFatal", "httpTrafficElapsedSum",
      "coreLogCount", "coreLogInfo", "coreLogWarning", "coreLogFatal",
      "lastHttpTrafficAt", "lastCoreLogAt", "updatedAt"
    )
    SELECT v.*, (now() AT TIME ZONE 'UTC')
    FROM (VALUES ${Prisma.join(values)}) AS v(
      "trafficSourceId", "httpTrafficCount", "httpTrafficInfo",
      "httpTrafficWarning", "httpTrafficFatal", "httpTrafficElapsedSum",
      "coreLogCount", "coreLogInfo", "coreLogWarning", "coreLogFatal",
      "lastHttpTrafficAt", "lastCoreLogAt"
    )
    WHERE EXISTS (
      SELECT 1 FROM "TrafficSource" ts WHERE ts."id" = v."trafficSourceId"
    )
    ORDER BY v."trafficSourceId"
    ON CONFLICT ("trafficSourceId") DO UPDATE SET
      "httpTrafficCount" = s."httpTrafficCount" + EXCLUDED."httpTrafficCount",
      "httpTrafficInfo" = s."httpTrafficInfo" + EXCLUDED."httpTrafficInfo",
      "httpTrafficWarning" = s."httpTrafficWarning" + EXCLUDED."httpTrafficWarning",
      "httpTrafficFatal" = s."httpTrafficFatal" + EXCLUDED."httpTrafficFatal",
      "httpTrafficElapsedSum" = s."httpTrafficElapsedSum" + EXCLUDED."httpTrafficElapsedSum",
      "coreLogCount" = s."coreLogCount" + EXCLUDED."coreLogCount",
      "coreLogInfo" = s."coreLogInfo" + EXCLUDED."coreLogInfo",
      "coreLogWarning" = s."coreLogWarning" + EXCLUDED."coreLogWarning",
      "coreLogFatal" = s."coreLogFatal" + EXCLUDED."coreLogFatal",
      "lastHttpTrafficAt" = GREATEST(s."lastHttpTrafficAt", EXCLUDED."lastHttpTrafficAt"),
      "lastCoreLogAt" = GREATEST(s."lastCoreLogAt", EXCLUDED."lastCoreLogAt"),
      "updatedAt" = EXCLUDED."updatedAt"
  `;
}

function upsertHourlySql(deltas: HourlyStatsDelta[]) {
  const values = [...deltas]
    .sort(
      (a, b) =>
        a.trafficSourceId.localeCompare(b.trafficSourceId) ||
        a.bucket.getTime() - b.bucket.getTime(),
    )
    .map(
      (d) => Prisma.sql`(
        ${d.trafficSourceId}::text,
        ${utcTimestamp(d.bucket)},
        ${d.totalRequests}::int,
        ${d.clientErrors}::int,
        ${d.serverErrors}::int,
        ${d.fatalCount}::int,
        ${d.elapsedTimeSum}::bigint,
        ${d.elapsedTimeMax}::int,
        ${d.apdexSatisfied}::int,
        ${d.apdexTolerating}::int
      )`,
    );

  return Prisma.sql`
    INSERT INTO "HttpTrafficHourlyStats" AS s (
      "trafficSourceId", "bucket", "totalRequests", "clientErrors",
      "serverErrors", "fatalCount", "elapsedTimeSum", "elapsedTimeMax",
      "apdexSatisfied", "apdexTolerating"
    )
    SELECT v.*
    FROM (VALUES ${Prisma.join(values)}) AS v(
      "trafficSourceId", "bucket", "totalRequests", "clientErrors",
      "serverErrors", "fatalCount", "elapsedTimeSum", "elapsedTimeMax",
      "apdexSatisfied", "apdexTolerating"
    )
    WHERE EXISTS (
      SELECT 1 FROM "TrafficSource" ts WHERE ts."id" = v."trafficSourceId"
    )
    ORDER BY v."trafficSourceId", v."bucket"
    ON CONFLICT ("trafficSourceId", "bucket") DO UPDATE SET
      "totalRequests" = s."totalRequests" + EXCLUDED."totalRequests",
      "clientErrors" = s."clientErrors" + EXCLUDED."clientErrors",
      "serverErrors" = s."serverErrors" + EXCLUDED."serverErrors",
      "fatalCount" = s."fatalCount" + EXCLUDED."fatalCount",
      "elapsedTimeSum" = s."elapsedTimeSum" + EXCLUDED."elapsedTimeSum",
      "elapsedTimeMax" = GREATEST(s."elapsedTimeMax", EXCLUDED."elapsedTimeMax"),
      "apdexSatisfied" = s."apdexSatisfied" + EXCLUDED."apdexSatisfied",
      "apdexTolerating" = s."apdexTolerating" + EXCLUDED."apdexTolerating"
  `;
}

// Subtracts from the counters every HttpTraffic matched by `where` (alias
// "h"). Must run in the same transaction as, and before, the delete.
function subtractHttpTrafficsSql(where: Prisma.Sql) {
  return Prisma.sql`
    UPDATE "TrafficSourceStats" s SET
      "httpTrafficCount" = s."httpTrafficCount" - d."total",
      "httpTrafficInfo" = s."httpTrafficInfo" - d."info",
      "httpTrafficWarning" = s."httpTrafficWarning" - d."warning",
      "httpTrafficFatal" = s."httpTrafficFatal" - d."fatal",
      "httpTrafficElapsedSum" = s."httpTrafficElapsedSum" - d."elapsed",
      "updatedAt" = (now() AT TIME ZONE 'UTC')
    FROM (
      SELECT
        h."trafficSourceId",
        count(*) AS "total",
        count(*) FILTER (WHERE h."level" = 'info') AS "info",
        count(*) FILTER (WHERE h."level" = 'warning') AS "warning",
        count(*) FILTER (WHERE h."level" = 'fatal') AS "fatal",
        COALESCE(sum(h."elapsedTime"), 0) AS "elapsed"
      FROM "HttpTraffic" h
      WHERE ${where}
      GROUP BY h."trafficSourceId"
    ) d
    WHERE s."trafficSourceId" = d."trafficSourceId"
  `;
}

// Takes the HttpTraffic matched by `where` (alias "h") out of the hourly
// aggregates. Used by manual deletes only: log retention keeps the hourly
// history on purpose. The hour's max latency can't be undone and is kept.
function subtractHourlySql(where: Prisma.Sql) {
  return Prisma.sql`
    UPDATE "HttpTrafficHourlyStats" s SET
      "totalRequests" = s."totalRequests" - d."total",
      "clientErrors" = s."clientErrors" - d."client",
      "serverErrors" = s."serverErrors" - d."server",
      "fatalCount" = s."fatalCount" - d."fatal",
      "elapsedTimeSum" = s."elapsedTimeSum" - d."elapsed",
      "apdexSatisfied" = s."apdexSatisfied" - d."satisfied",
      "apdexTolerating" = s."apdexTolerating" - d."tolerating"
    FROM (
      SELECT
        h."trafficSourceId",
        date_trunc('hour', h."createdAt") AS "bucket",
        count(*) AS "total",
        count(*) FILTER (WHERE h."status" >= 400 AND h."status" < 500) AS "client",
        count(*) FILTER (WHERE h."status" >= 500) AS "server",
        count(*) FILTER (WHERE h."level" = 'fatal') AS "fatal",
        COALESCE(sum(h."elapsedTime"), 0) AS "elapsed",
        count(*) FILTER (WHERE h."elapsedTime" <= ${APDEX_T}) AS "satisfied",
        count(*) FILTER (
          WHERE h."elapsedTime" > ${APDEX_T} AND h."elapsedTime" <= ${APDEX_T * 4}
        ) AS "tolerating"
      FROM "HttpTraffic" h
      WHERE ${where}
      GROUP BY 1, 2
    ) d
    WHERE s."trafficSourceId" = d."trafficSourceId" AND s."bucket" = d."bucket"
  `;
}

// Both subtractions for a manual delete of HttpTraffic rows.
function subtractHttpTrafficStatements(where: Prisma.Sql) {
  return [subtractHttpTrafficsSql(where), subtractHourlySql(where)];
}

// Same as subtractHttpTrafficsSql for CoreLog (alias "c").
function subtractCoreLogsSql(where: Prisma.Sql) {
  return Prisma.sql`
    UPDATE "TrafficSourceStats" s SET
      "coreLogCount" = s."coreLogCount" - d."total",
      "coreLogInfo" = s."coreLogInfo" - d."info",
      "coreLogWarning" = s."coreLogWarning" - d."warning",
      "coreLogFatal" = s."coreLogFatal" - d."fatal",
      "updatedAt" = (now() AT TIME ZONE 'UTC')
    FROM (
      SELECT
        c."trafficSourceId",
        count(*) AS "total",
        count(*) FILTER (WHERE c."level" = 'info') AS "info",
        count(*) FILTER (WHERE c."level" = 'warning') AS "warning",
        count(*) FILTER (WHERE c."level" = 'fatal') AS "fatal"
      FROM "CoreLog" c
      WHERE ${where}
      GROUP BY c."trafficSourceId"
    ) d
    WHERE s."trafficSourceId" = d."trafficSourceId"
  `;
}

export {
  APDEX_T,
  subtractCoreLogsSql,
  subtractHourlySql,
  subtractHttpTrafficStatements,
  subtractHttpTrafficsSql,
  upsertHourlySql,
  upsertStatsSql,
  utcTimestamp,
};
