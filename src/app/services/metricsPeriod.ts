import { FormatDateAdapter } from "../../infra/adapters/formatDateAdapter";

type MetricsPeriodKey = "1h" | "24h" | "7d" | "30d";

type PeriodDefinition = {
  durationMs: number;
  bucketMinutes: number;
};

const MINUTE_MS = 60_000;
const HOUR_MS = 60 * MINUTE_MS;
const DAY_MS = 24 * HOUR_MS;

const METRICS_PERIODS: Record<MetricsPeriodKey, PeriodDefinition> = {
  "1h": { durationMs: HOUR_MS, bucketMinutes: 5 },
  "24h": { durationMs: DAY_MS, bucketMinutes: 60 },
  "7d": { durationMs: 7 * DAY_MS, bucketMinutes: 6 * 60 },
  "30d": { durationMs: 30 * DAY_MS, bucketMinutes: 24 * 60 },
};

const METRICS_PERIOD_KEYS = Object.keys(METRICS_PERIODS) as [
  MetricsPeriodKey,
  ...MetricsPeriodKey[],
];

class MetricsPeriod {
  readonly key: MetricsPeriodKey;
  readonly startDate: Date;
  readonly endDate: Date;
  readonly previousStartDate: Date;
  readonly previousEndDate: Date;
  readonly bucketMinutes: number;
  readonly durationMs: number;
  readonly utcMinutes: number;

  constructor(key: MetricsPeriodKey, userUTC: number, now: Date = new Date()) {
    const definition = METRICS_PERIODS[key];

    this.key = key;
    this.durationMs = definition.durationMs;
    this.bucketMinutes = definition.bucketMinutes;
    this.utcMinutes = Math.round(userUTC * 60);
    this.endDate = now;
    this.startDate = new Date(now.getTime() - definition.durationMs);
    this.previousEndDate = this.startDate;
    this.previousStartDate = new Date(
      this.startDate.getTime() - definition.durationMs,
    );
  }

  get durationMinutes() {
    return this.durationMs / MINUTE_MS;
  }

  // Start of the bucket that contains the given instant, aligned to the
  // user's local midnight (same rule the SQL date_bin uses).
  bucketStart(instantMs: number) {
    const bucketMs = this.bucketMinutes * MINUTE_MS;
    const originMs = -this.utcMinutes * MINUTE_MS;
    return originMs + Math.floor((instantMs - originMs) / bucketMs) * bucketMs;
  }

  listBuckets() {
    const bucketMs = this.bucketMinutes * MINUTE_MS;
    const first = this.bucketStart(this.startDate.getTime());
    const last = this.bucketStart(this.endDate.getTime());

    const buckets: number[] = [];
    for (let bucket = first; bucket <= last; bucket += bucketMs) {
      buckets.push(bucket);
    }

    return buckets;
  }

  bucketLabel(bucketMs: number) {
    const local = new Date(bucketMs + this.utcMinutes * MINUTE_MS);

    const month = String(local.getUTCMonth() + 1).padStart(2, "0");
    const day = String(local.getUTCDate()).padStart(2, "0");
    const hours = String(local.getUTCHours()).padStart(2, "0");
    const minutes = String(local.getUTCMinutes()).padStart(2, "0");

    if (this.key === "1h" || this.key === "24h") return `${hours}:${minutes}`;
    if (this.key === "7d") return `${month}/${day} ${hours}:${minutes}`;
    return `${month}/${day}`;
  }

  // Unambiguous label (always carries the date), meant for tooltips.
  bucketFullLabel(bucketMs: number) {
    const local = new Date(bucketMs + this.utcMinutes * MINUTE_MS);

    const month = String(local.getUTCMonth() + 1).padStart(2, "0");
    const day = String(local.getUTCDate()).padStart(2, "0");
    const hours = String(local.getUTCHours()).padStart(2, "0");
    const minutes = String(local.getUTCMinutes()).padStart(2, "0");

    if (this.key === "30d") return `${month}/${day}`;
    return `${month}/${day} ${hours}:${minutes}`;
  }

  formatInstant(instantMs: number | null) {
    if (instantMs === null || instantMs === undefined) return null;
    return FormatDateAdapter.format(new Date(instantMs), this.utcMinutes / 60);
  }

  toJson() {
    const utc = this.utcMinutes / 60;

    return {
      key: this.key,
      bucketMinutes: this.bucketMinutes,
      startDate: FormatDateAdapter.format(this.startDate, utc),
      endDate: FormatDateAdapter.format(this.endDate, utc),
    };
  }
}

function round(value: number, decimals = 2) {
  if (!Number.isFinite(value)) return 0;
  const factor = 10 ** decimals;
  return Math.round(value * factor) / factor;
}

function percentage(part: number, total: number) {
  if (!total) return 0;
  return round((part / total) * 100);
}

// Relative change (%) between two periods; null when there is no baseline.
function percentageChange(current: number, previous: number) {
  if (!previous) return null;
  return round(((current - previous) / previous) * 100);
}

export {
  METRICS_PERIOD_KEYS,
  MetricsPeriod,
  percentage,
  percentageChange,
  round,
  type MetricsPeriodKey,
};
