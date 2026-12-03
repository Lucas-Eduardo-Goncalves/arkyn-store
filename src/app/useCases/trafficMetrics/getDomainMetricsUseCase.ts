import { percentage, round } from "../../services/metricsPeriod";
import { TrafficMetricsInput, TrafficMetricsUseCase } from "./trafficMetricsUseCase";

class GetDomainMetricsUseCase extends TrafficMetricsUseCase {
  async execute(input: TrafficMetricsInput, token: string) {
    const { period, range } = await this.resolveContext(input, token);
    const rows = await this.trafficMetricsDAL.getDomains(range);

    const total = rows.reduce((sum, row) => sum + row.totalRequests, 0);

    const domains = rows.map((row) => {
      const errors = row.clientErrors + row.serverErrors;

      return {
        domainId: row.domainId,
        domain: row.domain,
        protocol: row.protocol,
        totalRequests: row.totalRequests,
        share: percentage(row.totalRequests, total),
        clientErrors: row.clientErrors,
        serverErrors: row.serverErrors,
        errorRate: percentage(errors, row.totalRequests),
        activePathnames: row.activePathnames,
        avgLatency: round(row.avgLatency),
        p95Latency: round(row.p95Latency),
        lastSeenAt: period.formatInstant(row.lastSeenMs),
      };
    });

    return { period: period.toJson(), total, domains };
  }
}

export { GetDomainMetricsUseCase };
