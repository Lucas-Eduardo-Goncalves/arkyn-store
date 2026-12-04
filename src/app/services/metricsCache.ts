import type { MetricsPeriodKey } from "./metricsPeriod";

type Entry = {
  createdAt: number;
  expiresAt: number;
  version: string;
  value: Promise<unknown>;
};

// How long a computed metric is reused. Longer periods change slowly in
// relative terms and are the most expensive to aggregate.
const TTL_BY_PERIOD: Record<MetricsPeriodKey, number> = {
  "1h": 15_000,
  "24h": 60_000,
  "7d": 5 * 60_000,
  "30d": 10 * 60_000,
};

// An entry is dropped as soon as the data version changes (new or deleted
// logs), so all replicas agree within the counters flush interval (~2s).
// Long periods are expensive and barely move with a few new logs: they keep
// an entry this long even if the version changed.
const MIN_REUSE_BY_PERIOD: Record<MetricsPeriodKey, number> = {
  "1h": 0,
  "24h": 0,
  "7d": 30_000,
  "30d": 60_000,
};

const MAX_ENTRIES = 1_000;

// Small in-process cache for metric results. Stores the promise, so
// concurrent identical requests (e.g. several panel users on the same
// dashboard) share a single database query. Access control runs before the
// cache is consulted, so cached data is only served to allowed users.
class MetricsCache {
  private entries = new Map<string, Entry>();

  constructor(private maxEntries = MAX_ENTRIES) {}

  remember<T>(
    key: string,
    period: MetricsPeriodKey,
    compute: () => Promise<T>,
    version = "",
  ): Promise<T> {
    const now = Date.now();
    const cached = this.entries.get(key);

    if (cached && cached.expiresAt > now) {
      const sameData = cached.version === version;
      const recent = now - cached.createdAt < MIN_REUSE_BY_PERIOD[period];
      if (sameData || recent) return cached.value as Promise<T>;
    }

    const value = compute();
    // Failures are not cached.
    value.catch(() => {
      if (this.entries.get(key)?.value === value) this.entries.delete(key);
    });

    this.entries.delete(key);
    this.entries.set(key, {
      createdAt: now,
      expiresAt: now + TTL_BY_PERIOD[period],
      version,
      value,
    });
    this.evict(now);

    return value;
  }

  private evict(now: number) {
    if (this.entries.size <= this.maxEntries) return;

    for (const [key, entry] of this.entries) {
      if (entry.expiresAt <= now) this.entries.delete(key);
    }

    // Still full: drop the oldest insertions (Map keeps insertion order).
    for (const key of this.entries.keys()) {
      if (this.entries.size <= this.maxEntries) break;
      this.entries.delete(key);
    }
  }

  clear() {
    this.entries.clear();
  }
}

const metricsCache = new MetricsCache();

export { MetricsCache, metricsCache, MIN_REUSE_BY_PERIOD, TTL_BY_PERIOD };
