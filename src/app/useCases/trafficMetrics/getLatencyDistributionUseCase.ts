import { percentage } from "../../services/metricsPeriod";
import {
  TrafficMetricsContext,
  TrafficMetricsInput,
  TrafficMetricsUseCase,
} from "./trafficMetricsUseCase";

// Upper bounds (exclusive, in ms) of each latency bucket; the last bucket is open.
const LATENCY_THRESHOLDS = [100, 300, 500, 1000, 3000];

function formatMs(ms: number) {
  return ms >= 1000 ? `${ms / 1000}s` : `${ms}ms`;
}

function bucketLabel(index: number) {
  const min = LATENCY_THRESHOLDS[index - 1];
  const max = LATENCY_THRESHOLDS[index];

  if (min === undefined) return `< ${formatMs(max)}`;
  if (max === undefined) return `≥ ${formatMs(min)}`;
  return `${formatMs(min)} – ${formatMs(max)}`;
}

class GetLatencyDistributionUseCase extends TrafficMetricsUseCase {
  protected async compute(
    input: TrafficMetricsInput,
    { period, range }: TrafficMetricsContext,
  ) {

    const rows = await this.trafficMetricsDAL.getLatencyHistogram(
      range,
      LATENCY_THRESHOLDS,
    );

    const totalsByBucket = new Map(
      rows.map((row) => [row.bucket, row.totalRequests]),
    );
    const total = rows.reduce((sum, row) => sum + row.totalRequests, 0);

    let cumulative = 0;

    const buckets = Array.from(
      { length: LATENCY_THRESHOLDS.length + 1 },
      (_, index) => {
        const bucketTotal = totalsByBucket.get(index) ?? 0;
        cumulative += bucketTotal;

        return {
          label: bucketLabel(index),
          minMs: LATENCY_THRESHOLDS[index - 1] ?? 0,
          maxMs: LATENCY_THRESHOLDS[index] ?? null,
          total: bucketTotal,
          percentage: percentage(bucketTotal, total),
          cumulativePercentage: percentage(cumulative, total),
        };
      },
    );

    return { period: period.toJson(), total, buckets };
  }
}

export { GetLatencyDistributionUseCase };
