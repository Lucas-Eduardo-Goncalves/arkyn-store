import { percentage, round } from "../../services/metricsPeriod";
import {
  TrafficMetricsContext,
  TrafficMetricsInput,
  TrafficMetricsUseCase,
} from "./trafficMetricsUseCase";

const STATUS_CLASSES = ["1xx", "2xx", "3xx", "4xx", "5xx"] as const;
const TOP_STATUS_CODES = 15;

class GetStatusCodeMetricsUseCase extends TrafficMetricsUseCase {
  protected async compute(
    input: TrafficMetricsInput,
    { period, range }: TrafficMetricsContext,
  ) {
    const rows = await this.trafficMetricsDAL.getStatusCodes(range);

    const total = rows.reduce((sum, row) => sum + row.totalRequests, 0);

    const classTotals = new Map<string, number>();
    rows.forEach((row) => {
      const statusClass = `${Math.floor(row.status / 100)}xx`;
      classTotals.set(
        statusClass,
        (classTotals.get(statusClass) ?? 0) + row.totalRequests,
      );
    });

    const classes = STATUS_CLASSES.filter(
      (statusClass) => statusClass !== "1xx" || classTotals.has("1xx"),
    ).map((statusClass) => {
      const classTotal = classTotals.get(statusClass) ?? 0;
      return {
        class: statusClass,
        total: classTotal,
        percentage: percentage(classTotal, total),
      };
    });

    const codes = rows.slice(0, TOP_STATUS_CODES).map((row) => ({
      status: row.status,
      total: row.totalRequests,
      percentage: percentage(row.totalRequests, total),
      avgLatency: round(row.avgLatency),
    }));

    return { period: period.toJson(), total, classes, codes };
  }
}

export { GetStatusCodeMetricsUseCase };
