import { TimelineMetricsRow } from "../../../domain/dal/trafficMetrics";
import { round } from "../../services/metricsPeriod";
import {
  TrafficMetricsContext,
  TrafficMetricsInput,
  TrafficMetricsUseCase,
} from "./trafficMetricsUseCase";

class GetTrafficTimelineUseCase extends TrafficMetricsUseCase {
  protected async compute(
    input: TrafficMetricsInput,
    { period, range }: TrafficMetricsContext,
  ) {

    const rows = await this.trafficMetricsDAL.getTimeline(
      range,
      period.bucketMinutes,
      period.utcMinutes,
    );

    const rowsByBucket = new Map<number, TimelineMetricsRow>(
      rows.map((row) => [Math.round(row.bucketMs), row]),
    );

    // Empty buckets are filled with zeros so the series is continuous.
    const buckets = period.listBuckets().map((bucketMs) => {
      const row = rowsByBucket.get(bucketMs);

      return {
        bucket: bucketMs,
        label: period.bucketLabel(bucketMs),
        fullLabel: period.bucketFullLabel(bucketMs),
        totalRequests: row?.totalRequests ?? 0,
        successRequests: row?.successRequests ?? 0,
        clientErrors: row?.clientErrors ?? 0,
        serverErrors: row?.serverErrors ?? 0,
        info: row?.infoCount ?? 0,
        warning: row?.warningCount ?? 0,
        fatal: row?.fatalCount ?? 0,
        avgLatency: round(row?.avgLatency ?? 0),
        p95Latency: round(row?.p95Latency ?? 0),
      };
    });

    const peak = buckets.reduce<(typeof buckets)[number] | null>(
      (max, bucket) =>
        bucket.totalRequests > (max?.totalRequests ?? 0) ? bucket : max,
      null,
    );

    return {
      period: period.toJson(),
      buckets,
      peak: peak
        ? { label: peak.fullLabel, totalRequests: peak.totalRequests }
        : null,
    };
  }
}

export { GetTrafficTimelineUseCase };
