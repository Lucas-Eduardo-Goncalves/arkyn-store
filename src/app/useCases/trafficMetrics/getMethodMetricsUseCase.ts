import { percentage, round } from "../../services/metricsPeriod";
import {
  TrafficMetricsContext,
  TrafficMetricsInput,
  TrafficMetricsUseCase,
} from "./trafficMetricsUseCase";

class GetMethodMetricsUseCase extends TrafficMetricsUseCase {
  protected async compute(
    input: TrafficMetricsInput,
    { period, range }: TrafficMetricsContext,
  ) {
    const rows = await this.trafficMetricsDAL.getMethods(range);

    const total = rows.reduce((sum, row) => sum + row.totalRequests, 0);

    const methods = rows.map((row) => {
      const errors = row.clientErrors + row.serverErrors;

      return {
        method: row.method,
        total: row.totalRequests,
        percentage: percentage(row.totalRequests, total),
        clientErrors: row.clientErrors,
        serverErrors: row.serverErrors,
        errorRate: percentage(errors, row.totalRequests),
        avgLatency: round(row.avgLatency),
        p95Latency: round(row.p95Latency),
      };
    });

    return { period: period.toJson(), total, methods };
  }
}

export { GetMethodMetricsUseCase };
