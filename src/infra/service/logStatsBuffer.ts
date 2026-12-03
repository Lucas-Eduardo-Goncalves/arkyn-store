import type {
  HourlyStatsDelta,
  LogLevel,
  LogStatsDAL,
  TrafficSourceStatsDelta,
} from "../../domain/dal/logStats";
import { APDEX_THRESHOLD_MS } from "../../domain/dal/trafficMetrics";
import { PrismaLogStatsDAL } from "../dal/logStats";

type HttpTrafficEntry = {
  trafficSourceId: string;
  status: number;
  level: LogLevel;
  elapsedTime: number;
  createdAt: Date;
};

type CoreLogEntry = {
  trafficSourceId: string;
  level: LogLevel;
  createdAt: Date;
};

const HOUR_MS = 60 * 60 * 1000;
const DEFAULT_FLUSH_INTERVAL_MS = 2_000;

function emptyStats(trafficSourceId: string): TrafficSourceStatsDelta {
  return {
    trafficSourceId,
    httpTrafficCount: 0,
    httpTrafficInfo: 0,
    httpTrafficWarning: 0,
    httpTrafficFatal: 0,
    httpTrafficElapsedSum: 0,
    coreLogCount: 0,
    coreLogInfo: 0,
    coreLogWarning: 0,
    coreLogFatal: 0,
    lastHttpTrafficAt: null,
    lastCoreLogAt: null,
  };
}

function emptyHourly(trafficSourceId: string, bucket: Date): HourlyStatsDelta {
  return {
    trafficSourceId,
    bucket,
    totalRequests: 0,
    clientErrors: 0,
    serverErrors: 0,
    fatalCount: 0,
    elapsedTimeSum: 0,
    elapsedTimeMax: 0,
    apdexSatisfied: 0,
    apdexTolerating: 0,
  };
}

function latest(a: Date | null, b: Date | null) {
  if (!a) return b;
  if (!b) return a;
  return a > b ? a : b;
}

const levelKey = {
  info: { http: "httpTrafficInfo", core: "coreLogInfo" },
  warning: { http: "httpTrafficWarning", core: "coreLogWarning" },
  fatal: { http: "httpTrafficFatal", core: "coreLogFatal" },
} as const;

// Aggregates counter increments in memory and writes them in one batched,
// additive upsert every few seconds. Ingestion never waits on (or contends
// for) the counter rows: a hot traffic source would otherwise serialize
// every insert on the same TrafficSourceStats row.
//
// Trade-off: counters lag up to one flush interval, and a crash loses the
// pending increments (rebuild with `bun run stats:rebuild`).
class LogStatsBuffer {
  private stats = new Map<string, TrafficSourceStatsDelta>();
  private hourly = new Map<string, HourlyStatsDelta>();
  private timer: ReturnType<typeof setInterval> | null = null;
  private flushing: Promise<void> | null = null;

  constructor(private logStatsDAL: LogStatsDAL) {}

  private statsFor(trafficSourceId: string) {
    let entry = this.stats.get(trafficSourceId);
    if (!entry) {
      entry = emptyStats(trafficSourceId);
      this.stats.set(trafficSourceId, entry);
    }
    return entry;
  }

  private hourlyFor(trafficSourceId: string, createdAt: Date) {
    const bucketMs = Math.floor(createdAt.getTime() / HOUR_MS) * HOUR_MS;
    const key = `${trafficSourceId}|${bucketMs}`;

    let entry = this.hourly.get(key);
    if (!entry) {
      entry = emptyHourly(trafficSourceId, new Date(bucketMs));
      this.hourly.set(key, entry);
    }
    return entry;
  }

  trackHttpTraffic(entry: HttpTrafficEntry) {
    const stats = this.statsFor(entry.trafficSourceId);
    stats.httpTrafficCount += 1;
    stats[levelKey[entry.level].http] += 1;
    stats.httpTrafficElapsedSum += entry.elapsedTime;
    stats.lastHttpTrafficAt = latest(stats.lastHttpTrafficAt, entry.createdAt);

    const hour = this.hourlyFor(entry.trafficSourceId, entry.createdAt);
    hour.totalRequests += 1;
    if (entry.status >= 400 && entry.status < 500) hour.clientErrors += 1;
    if (entry.status >= 500) hour.serverErrors += 1;
    if (entry.level === "fatal") hour.fatalCount += 1;
    hour.elapsedTimeSum += entry.elapsedTime;
    hour.elapsedTimeMax = Math.max(hour.elapsedTimeMax, entry.elapsedTime);
    if (entry.elapsedTime <= APDEX_THRESHOLD_MS) hour.apdexSatisfied += 1;
    else if (entry.elapsedTime <= APDEX_THRESHOLD_MS * 4) hour.apdexTolerating += 1;
  }

  trackCoreLog(entry: CoreLogEntry) {
    const stats = this.statsFor(entry.trafficSourceId);
    stats.coreLogCount += 1;
    stats[levelKey[entry.level].core] += 1;
    stats.lastCoreLogAt = latest(stats.lastCoreLogAt, entry.createdAt);
  }

  get pendingSize() {
    return this.stats.size + this.hourly.size;
  }

  async flush(): Promise<void> {
    // One flush at a time; callers arriving meanwhile wait for it and then
    // flush whatever accumulated after it started.
    while (this.flushing) await this.flushing;
    if (!this.pendingSize) return;

    const stats = this.stats;
    const hourly = this.hourly;
    this.stats = new Map();
    this.hourly = new Map();

    this.flushing = this.logStatsDAL
      .applyDeltas([...stats.values()], [...hourly.values()])
      .catch((error) => {
        // Put the increments back so the next flush retries them.
        stats.forEach((delta) => this.merge(delta));
        hourly.forEach((delta) => this.mergeHourly(delta));
        console.error("[logStats] flush failed, will retry:", error);
      })
      .finally(() => {
        this.flushing = null;
      });

    await this.flushing;
  }

  private merge(delta: TrafficSourceStatsDelta) {
    const target = this.statsFor(delta.trafficSourceId);
    target.httpTrafficCount += delta.httpTrafficCount;
    target.httpTrafficInfo += delta.httpTrafficInfo;
    target.httpTrafficWarning += delta.httpTrafficWarning;
    target.httpTrafficFatal += delta.httpTrafficFatal;
    target.httpTrafficElapsedSum += delta.httpTrafficElapsedSum;
    target.coreLogCount += delta.coreLogCount;
    target.coreLogInfo += delta.coreLogInfo;
    target.coreLogWarning += delta.coreLogWarning;
    target.coreLogFatal += delta.coreLogFatal;
    target.lastHttpTrafficAt = latest(target.lastHttpTrafficAt, delta.lastHttpTrafficAt);
    target.lastCoreLogAt = latest(target.lastCoreLogAt, delta.lastCoreLogAt);
  }

  private mergeHourly(delta: HourlyStatsDelta) {
    const target = this.hourlyFor(delta.trafficSourceId, delta.bucket);
    target.totalRequests += delta.totalRequests;
    target.clientErrors += delta.clientErrors;
    target.serverErrors += delta.serverErrors;
    target.fatalCount += delta.fatalCount;
    target.elapsedTimeSum += delta.elapsedTimeSum;
    target.elapsedTimeMax = Math.max(target.elapsedTimeMax, delta.elapsedTimeMax);
    target.apdexSatisfied += delta.apdexSatisfied;
    target.apdexTolerating += delta.apdexTolerating;
  }

  start(intervalMs = DEFAULT_FLUSH_INTERVAL_MS) {
    if (this.timer) return;
    this.timer = setInterval(() => void this.flush(), intervalMs);
    // Never keeps the process alive on its own.
    this.timer.unref?.();
  }

  async stop() {
    if (this.timer) clearInterval(this.timer);
    this.timer = null;
    await this.flush();
  }
}

// One buffer per process, shared by every repository that writes logs.
const logStatsBuffer = new LogStatsBuffer(new PrismaLogStatsDAL());

export {
  LogStatsBuffer,
  logStatsBuffer,
  type CoreLogEntry,
  type HttpTrafficEntry,
};
