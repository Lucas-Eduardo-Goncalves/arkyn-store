import { databaseConnection } from "../adapters/dbAdapter";
import { utcTimestamp } from "../dal/logStatsSql";

const DAY_MS = 24 * 60 * 60 * 1000;
const DEFAULT_BATCH_SIZE = 2_000;
const DEFAULT_INTERVAL_MS = 15 * 60 * 1000;

type RetentionReport = { httpTraffics: number; coreLogs: number };

// Deletes logs older than the retention window in small batches, so it never
// holds long locks nor bloats a single transaction. Each batch removes the
// log, its Request and Response (bodies are the heavy part), and subtracts
// it from TrafficSourceStats in the same statement. The hourly aggregates are
// kept, so charts of long periods survive the purge.
//
// Every store replica may run it: rows are claimed with SKIP LOCKED, so two
// replicas never delete (nor subtract) the same row twice.
class LogRetentionService {
  private timer: ReturnType<typeof setInterval> | null = null;
  private running = false;

  constructor(
    private retentionDays: number,
    private batchSize = DEFAULT_BATCH_SIZE,
  ) {}

  get enabled() {
    return this.retentionDays > 0;
  }

  private async deleteHttpTrafficBatch(trafficSourceId: string, cutoff: Date) {
    const [row] = await databaseConnection.$queryRaw<{ total: number }[]>`
      WITH doomed AS (
        SELECT h."id", h."requestId", h."responseId", h."level", h."elapsedTime"
        FROM "HttpTraffic" h
        WHERE h."trafficSourceId" = ${trafficSourceId}
          AND h."createdAt" < ${utcTimestamp(cutoff)}
        ORDER BY h."createdAt"
        LIMIT ${this.batchSize}
        FOR UPDATE SKIP LOCKED
      ), removed_requests AS (
        DELETE FROM "Request" r USING doomed d WHERE r."id" = d."requestId"
      ), removed_responses AS (
        DELETE FROM "Response" r USING doomed d WHERE r."id" = d."responseId"
      ), totals AS (
        SELECT
          count(*) AS "total",
          count(*) FILTER (WHERE "level" = 'info') AS "info",
          count(*) FILTER (WHERE "level" = 'warning') AS "warning",
          count(*) FILTER (WHERE "level" = 'fatal') AS "fatal",
          COALESCE(sum("elapsedTime"), 0) AS "elapsed"
        FROM doomed
      ), updated AS (
        UPDATE "TrafficSourceStats" s SET
          "httpTrafficCount" = s."httpTrafficCount" - t."total",
          "httpTrafficInfo" = s."httpTrafficInfo" - t."info",
          "httpTrafficWarning" = s."httpTrafficWarning" - t."warning",
          "httpTrafficFatal" = s."httpTrafficFatal" - t."fatal",
          "httpTrafficElapsedSum" = s."httpTrafficElapsedSum" - t."elapsed",
          "updatedAt" = (now() AT TIME ZONE 'UTC')
        FROM totals t
        WHERE s."trafficSourceId" = ${trafficSourceId} AND t."total" > 0
      )
      SELECT "total"::int AS "total" FROM totals
    `;

    return row?.total ?? 0;
  }

  private async deleteCoreLogBatch(trafficSourceId: string, cutoff: Date) {
    const [row] = await databaseConnection.$queryRaw<{ total: number }[]>`
      WITH doomed AS (
        SELECT c."id", c."requestId", c."responseId", c."level"
        FROM "CoreLog" c
        WHERE c."trafficSourceId" = ${trafficSourceId}
          AND c."createdAt" < ${utcTimestamp(cutoff)}
        ORDER BY c."createdAt"
        LIMIT ${this.batchSize}
        FOR UPDATE SKIP LOCKED
      ), removed_requests AS (
        DELETE FROM "Request" r USING doomed d WHERE r."id" = d."requestId"
      ), removed_responses AS (
        DELETE FROM "Response" r USING doomed d WHERE r."id" = d."responseId"
      ), totals AS (
        SELECT
          count(*) AS "total",
          count(*) FILTER (WHERE "level" = 'info') AS "info",
          count(*) FILTER (WHERE "level" = 'warning') AS "warning",
          count(*) FILTER (WHERE "level" = 'fatal') AS "fatal"
        FROM doomed
      ), updated AS (
        UPDATE "TrafficSourceStats" s SET
          "coreLogCount" = s."coreLogCount" - t."total",
          "coreLogInfo" = s."coreLogInfo" - t."info",
          "coreLogWarning" = s."coreLogWarning" - t."warning",
          "coreLogFatal" = s."coreLogFatal" - t."fatal",
          "updatedAt" = (now() AT TIME ZONE 'UTC')
        FROM totals t
        WHERE s."trafficSourceId" = ${trafficSourceId} AND t."total" > 0
      )
      SELECT "total"::int AS "total" FROM totals
    `;

    return row?.total ?? 0;
  }

  private async drain(
    deleteBatch: (trafficSourceId: string, cutoff: Date) => Promise<number>,
    trafficSourceId: string,
    cutoff: Date,
  ) {
    let removed = 0;
    while (true) {
      const total = await deleteBatch.call(this, trafficSourceId, cutoff);
      removed += total;
      if (total < this.batchSize) return removed;
    }
  }

  async runOnce(now = new Date()): Promise<RetentionReport> {
    const report: RetentionReport = { httpTraffics: 0, coreLogs: 0 };
    if (!this.enabled || this.running) return report;

    this.running = true;
    try {
      const cutoff = new Date(now.getTime() - this.retentionDays * DAY_MS);
      const trafficSources = await databaseConnection.trafficSource.findMany({
        select: { id: true },
      });

      for (const { id } of trafficSources) {
        report.httpTraffics += await this.drain(this.deleteHttpTrafficBatch, id, cutoff);
        report.coreLogs += await this.drain(this.deleteCoreLogBatch, id, cutoff);
      }

      if (report.httpTraffics || report.coreLogs) {
        console.log(
          `[logRetention] removed ${report.httpTraffics} http traffics and ${report.coreLogs} core logs older than ${this.retentionDays} days`,
        );
      }

      return report;
    } finally {
      this.running = false;
    }
  }

  start(intervalMs = DEFAULT_INTERVAL_MS) {
    if (!this.enabled || this.timer) return;

    const run = () =>
      void this.runOnce().catch((error) =>
        console.error("[logRetention] run failed:", error),
      );

    // Random first delay so the replicas don't all start together.
    const firstRun = setTimeout(run, 30_000 + Math.random() * 60_000);
    firstRun.unref?.();

    this.timer = setInterval(run, intervalMs);
    this.timer.unref?.();
  }

  stop() {
    if (this.timer) clearInterval(this.timer);
    this.timer = null;
  }
}

export { LogRetentionService, type RetentionReport };
