type LogLevel = "info" | "warning" | "fatal";

// Increment (or decrement, with negative numbers) of the running counters of
// one traffic source.
type TrafficSourceStatsDelta = {
  trafficSourceId: string;
  httpTrafficCount: number;
  httpTrafficInfo: number;
  httpTrafficWarning: number;
  httpTrafficFatal: number;
  httpTrafficElapsedSum: number;
  coreLogCount: number;
  coreLogInfo: number;
  coreLogWarning: number;
  coreLogFatal: number;
  lastHttpTrafficAt: Date | null;
  lastCoreLogAt: Date | null;
};

// HttpTraffic received by one traffic source in one hour (UTC).
type HourlyStatsDelta = {
  trafficSourceId: string;
  bucket: Date;
  totalRequests: number;
  clientErrors: number;
  serverErrors: number;
  fatalCount: number;
  elapsedTimeSum: number;
  elapsedTimeMax: number;
  apdexSatisfied: number;
  apdexTolerating: number;
};

type TrafficSourceStatsRow = {
  trafficSourceId: string;
  httpTrafficCount: number;
  httpTrafficInfo: number;
  httpTrafficWarning: number;
  httpTrafficFatal: number;
  httpTrafficElapsedSum: number;
  coreLogCount: number;
  coreLogInfo: number;
  coreLogWarning: number;
  coreLogFatal: number;
  lastHttpTrafficMs: number | null;
  lastCoreLogMs: number | null;
  updatedMs: number | null;
};

type LogStatsDAL = {
  applyDeltas: (
    stats: TrafficSourceStatsDelta[],
    hourly: HourlyStatsDelta[],
  ) => Promise<void>;
  findByTrafficSourceId: (
    trafficSourceId: string,
  ) => Promise<TrafficSourceStatsRow | null>;
  // Recomputes every counter from the raw tables (fixes any drift).
  rebuildCounters: () => Promise<number>;
  // Fills the hourly table from the raw HttpTraffic rows.
  backfillHourly: () => Promise<number>;
  // True when there are logs but the counters were never computed (first
  // deploy of the counters on an existing database).
  needsBootstrap: () => Promise<{ counters: boolean; hourly: boolean }>;
};

export type {
  HourlyStatsDelta,
  LogLevel,
  LogStatsDAL,
  TrafficSourceStatsDelta,
  TrafficSourceStatsRow,
};
