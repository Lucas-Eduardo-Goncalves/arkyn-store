import { databaseConnection } from "../adapters/dbAdapter";
import { PrismaLogStatsDAL } from "./logStats";

// Filtered listings stop counting after this many rows: the exact total of a
// filter over millions of logs costs more than the page itself, and nobody
// pages that far.
const COUNT_CAP = 10_000;

const logStatsDAL = new PrismaLogStatsDAL();

// The traffic source id when it is the only active filter, null otherwise.
function onlyTrafficSourceFilter(where: Record<string, unknown> | undefined) {
  if (!where) return null;

  const active = Object.entries(where).filter(
    ([, value]) => value !== undefined && value !== null && value !== "",
  );

  const [entry] = active;
  if (active.length !== 1 || entry[0] !== "trafficSourceId") return null;
  return typeof entry[1] === "string" ? entry[1] : null;
}

// Unfiltered listings read the running counter instead of count(*).
async function countHttpTraffics(where: Record<string, any> | undefined) {
  const trafficSourceId = onlyTrafficSourceFilter(where);

  if (trafficSourceId) {
    const stats = await logStatsDAL.findByTrafficSourceId(trafficSourceId);
    if (stats) return stats.httpTrafficCount;
  }

  return databaseConnection.httpTraffic.count({ where, take: COUNT_CAP });
}

async function countCoreLogs(where: Record<string, any> | undefined) {
  const trafficSourceId = onlyTrafficSourceFilter(where);

  if (trafficSourceId) {
    const stats = await logStatsDAL.findByTrafficSourceId(trafficSourceId);
    if (stats) return stats.coreLogCount;
  }

  return databaseConnection.coreLog.count({ where, take: COUNT_CAP });
}

export { COUNT_CAP, countCoreLogs, countHttpTraffics, onlyTrafficSourceFilter };
