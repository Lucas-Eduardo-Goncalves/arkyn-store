import { PrismaLogStatsDAL } from "../../infra/dal/logStats";
import { LogRetentionService } from "../../infra/service/logRetentionService";
import { logStatsBuffer } from "../../infra/service/logStatsBuffer";
import { environmentVariables } from "../config/environmentVariables";

const logStatsDAL = new PrismaLogStatsDAL();
const logRetentionService = new LogRetentionService(
  environmentVariables.LOG_RETENTION_DAYS,
);

// First deploy of the counters on a database that already has logs: compute
// them once from the raw tables. Idempotent, so replicas racing is harmless.
async function bootstrapLogStats() {
  const pending = await logStatsDAL.needsBootstrap();

  if (pending.counters) {
    const rows = await logStatsDAL.rebuildCounters();
    console.log(`[logStats] counters bootstrapped for ${rows} traffic sources`);
  }

  if (pending.hourly) {
    const rows = await logStatsDAL.backfillHourly();
    console.log(`[logStats] hourly aggregates backfilled (${rows} rows)`);
  }
}

let stopping = false;

async function shutdown(signal: string) {
  if (stopping) return;
  stopping = true;

  console.log(`[jobs] ${signal} received, flushing log counters`);
  logRetentionService.stop();

  try {
    await logStatsBuffer.stop();
  } finally {
    process.exit(0);
  }
}

function startBackgroundJobs() {
  logStatsBuffer.start();
  logRetentionService.start();

  void bootstrapLogStats().catch((error) =>
    console.error("[logStats] bootstrap failed:", error),
  );

  process.once("SIGTERM", () => void shutdown("SIGTERM"));
  process.once("SIGINT", () => void shutdown("SIGINT"));
}

export { startBackgroundJobs };
