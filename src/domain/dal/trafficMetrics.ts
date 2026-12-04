// Apdex threshold T (ms): satisfied <= T, tolerating <= 4T, frustrated > 4T.
const APDEX_THRESHOLD_MS = 500;

type MetricsRange = {
  trafficSourceId: string;
  startDate: Date;
  endDate: Date;
};

type OverviewMetricsRow = {
  totalRequests: number;
  successRequests: number;
  clientErrors: number;
  serverErrors: number;
  infoCount: number;
  warningCount: number;
  fatalCount: number;
  avgLatency: number;
  p50Latency: number;
  p95Latency: number;
  p99Latency: number;
  maxLatency: number;
  apdexSatisfied: number;
  apdexTolerating: number;
  uniqueTrafficUsers: number;
  uniquePathnames: number;
  uniqueDomains: number;
};

type PeriodTotalsRow = {
  totalRequests: number;
  clientErrors: number;
  serverErrors: number;
  fatalCount: number;
  avgLatency: number;
};

type TimelineMetricsRow = {
  bucketMs: number;
  totalRequests: number;
  successRequests: number;
  clientErrors: number;
  serverErrors: number;
  infoCount: number;
  warningCount: number;
  fatalCount: number;
  avgLatency: number;
  p95Latency: number;
};

type StatusCodeMetricsRow = {
  status: number;
  totalRequests: number;
  avgLatency: number;
};

type MethodMetricsRow = {
  method: "get" | "post" | "put" | "delete" | "patch";
  totalRequests: number;
  clientErrors: number;
  serverErrors: number;
  avgLatency: number;
  p95Latency: number;
};

type PathnameMetricsOrder = "requests" | "errors" | "errorRate" | "latency";

type PathnameMetricsRow = {
  pathnameId: string;
  pathname: string;
  domainId: string;
  domain: string;
  protocol: "http" | "https";
  totalRequests: number;
  clientErrors: number;
  serverErrors: number;
  fatalCount: number;
  avgLatency: number;
  p95Latency: number;
  maxLatency: number;
  lastSeenMs: number;
};

type DomainMetricsRow = {
  domainId: string;
  domain: string;
  protocol: "http" | "https";
  totalRequests: number;
  clientErrors: number;
  serverErrors: number;
  activePathnames: number;
  avgLatency: number;
  p95Latency: number;
  lastSeenMs: number;
};

type LatencyHistogramRow = {
  bucket: number;
  totalRequests: number;
};

type HeatmapMetricsRow = {
  weekday: number;
  hour: number;
  totalRequests: number;
};

type TrafficUserMetricsRow = {
  trafficUserId: string;
  totalRequests: number;
  clientErrors: number;
  serverErrors: number;
  avgLatency: number;
  lastSeenMs: number;
};

type TrafficUsersTotalsRow = {
  uniqueTrafficUsers: number;
  authenticatedRequests: number;
  anonymousRequests: number;
};

type TrafficSourceSummaryRow = {
  trafficSourceId: string;
  totalRequests: number;
  clientErrors: number;
  serverErrors: number;
  fatalCount: number;
  avgLatency: number;
  lastTrafficMs: number | null;
  // Running counters of the logs currently stored (TrafficSourceStats).
  storedHttpTraffics: number;
  storedWarning: number;
  storedFatal: number;
  storedCoreLogs: number;
};

type TrafficMetricsDAL = {
  getOverview: (range: MetricsRange) => Promise<OverviewMetricsRow>;
  getPeriodTotals: (range: MetricsRange) => Promise<PeriodTotalsRow>;
  getLastTrafficMs: (trafficSourceId: string) => Promise<number | null>;
  getTimeline: (
    range: MetricsRange,
    bucketMinutes: number,
    utcMinutes: number,
  ) => Promise<TimelineMetricsRow[]>;
  getStatusCodes: (range: MetricsRange) => Promise<StatusCodeMetricsRow[]>;
  getMethods: (range: MetricsRange) => Promise<MethodMetricsRow[]>;
  getPathnames: (
    range: MetricsRange,
    orderBy: PathnameMetricsOrder,
    limit: number,
  ) => Promise<PathnameMetricsRow[]>;
  getDomains: (range: MetricsRange) => Promise<DomainMetricsRow[]>;
  getLatencyHistogram: (
    range: MetricsRange,
    thresholds: number[],
  ) => Promise<LatencyHistogramRow[]>;
  getHeatmap: (
    range: MetricsRange,
    utcMinutes: number,
  ) => Promise<HeatmapMetricsRow[]>;
  getTrafficUsers: (
    range: MetricsRange,
    limit: number,
  ) => Promise<TrafficUserMetricsRow[]>;
  getTrafficUsersTotals: (
    range: MetricsRange,
  ) => Promise<TrafficUsersTotalsRow>;
  getTrafficSourcesSummary: (
    userId: string,
    startDate: Date,
    endDate: Date,
  ) => Promise<TrafficSourceSummaryRow[]>;
  // Changes whenever logs are added or removed. null = every traffic source.
  getDataVersion: (trafficSourceId: string | null) => Promise<string>;
};

export { APDEX_THRESHOLD_MS };

export type {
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
};
