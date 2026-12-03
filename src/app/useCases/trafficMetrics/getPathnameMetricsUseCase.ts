import { PathnameMetricsOrder } from "../../../domain/dal/trafficMetrics";
import { percentage, round } from "../../services/metricsPeriod";
import {
  TrafficMetricsContext,
  TrafficMetricsInput,
  TrafficMetricsUseCase,
} from "./trafficMetricsUseCase";

type InputProps = TrafficMetricsInput & {
  orderBy: PathnameMetricsOrder;
  limit: number;
};

class GetPathnameMetricsUseCase extends TrafficMetricsUseCase<InputProps> {
  protected async compute(
    input: InputProps,
    { period, range }: TrafficMetricsContext,
  ) {

    const rows = await this.trafficMetricsDAL.getPathnames(
      range,
      input.orderBy,
      input.limit,
    );

    const pathnames = rows.map((row) => {
      const errors = row.clientErrors + row.serverErrors;

      return {
        pathnameId: row.pathnameId,
        pathname: row.pathname,
        domainId: row.domainId,
        domain: row.domain,
        protocol: row.protocol,
        totalRequests: row.totalRequests,
        clientErrors: row.clientErrors,
        serverErrors: row.serverErrors,
        fatal: row.fatalCount,
        errorRate: percentage(errors, row.totalRequests),
        avgLatency: round(row.avgLatency),
        p95Latency: round(row.p95Latency),
        maxLatency: row.maxLatency,
        lastSeenAt: period.formatInstant(row.lastSeenMs),
      };
    });

    return { period: period.toJson(), orderBy: input.orderBy, pathnames };
  }
}

export { GetPathnameMetricsUseCase };
