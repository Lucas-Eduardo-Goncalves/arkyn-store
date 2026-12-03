// Recomputes TrafficSourceStats from the raw log tables (and, with --hourly,
// the hourly aggregates too). Run after manual changes to the log tables,
// e.g. a TRUNCATE:  bun run stats:rebuild [--hourly]
import { PrismaLogStatsDAL } from "../../infra/dal/logStats";
import { databaseConnection } from "../../infra/adapters/dbAdapter";

const logStatsDAL = new PrismaLogStatsDAL();

const counters = await logStatsDAL.rebuildCounters();
console.log(`Counters rebuilt for ${counters} traffic sources`);

if (process.argv.includes("--hourly")) {
  const hourly = await logStatsDAL.backfillHourly();
  console.log(`Hourly aggregates rebuilt (${hourly} rows)`);
}

await databaseConnection.$disconnect();
